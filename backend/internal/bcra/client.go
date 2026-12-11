package bcra

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
)

const (
	DefaultBaseURL = "https://api.bcra.gob.ar/centraldedeudores/v1.0"
	DefaultTimeout = 3 * time.Second
	// maxBodyBytes acota la lectura. Lo más grande visto: ~300 KB (1208
	// cheques). 5 MB deja margen sin permitir que una respuesta rara nos
	// llene la memoria.
	maxBodyBytes = 5 << 20
)

const (
	opDeudas     = "Deudas"
	opHistoricas = "Historicas"
	opCheques    = "ChequesRechazados"
)

// Config del cliente HTTP. Todos los campos son opcionales.
type Config struct {
	BaseURL   string        // default DefaultBaseURL (los tests apuntan a un fake)
	Timeout   time.Duration // por intento; default DefaultTimeout
	Transport http.RoundTripper
	UserAgent string
}

// Client habla con la API real. No reintenta ni corta circuitos: eso lo
// hacen Retrying y Breaker, que lo envuelven.
type Client struct {
	baseURL string
	timeout time.Duration
	hc      *http.Client
	ua      string
}

var _ Fetcher = (*Client)(nil)

func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	if cfg.Transport == nil {
		cfg.Transport = defaultTransport()
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = "mi-situacion/1.0"
	}
	return &Client{
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		timeout: cfg.Timeout,
		// Sin Timeout en http.Client: el límite lo pone el context de cada
		// request, que además respeta la cancelación de quien llama.
		hc: &http.Client{Transport: cfg.Transport},
		ua: cfg.UserAgent,
	}
}

func defaultTransport() *http.Transport {
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 2 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   2 * time.Second,
		ResponseHeaderTimeout: DefaultTimeout,
		MaxIdleConns:          20,
		MaxIdleConnsPerHost:   20, // todo va al mismo host
		IdleConnTimeout:       90 * time.Second,
		ForceAttemptHTTP2:     true,
	}
}

func (c *Client) Deudas(ctx context.Context, id cuit.CUIT) (Informe, error) {
	var dto deudasDTO
	found, err := c.get(ctx, opDeudas, "/Deudas/", id, &dto)
	if err != nil || !found {
		return Informe{}, err
	}
	out, err := dto.toDomain()
	if err != nil {
		return Informe{}, invalid(opDeudas, err)
	}
	return out, nil
}

func (c *Client) Historicas(ctx context.Context, id cuit.CUIT) (Historial, error) {
	var dto historicasDTO
	found, err := c.get(ctx, opHistoricas, "/Deudas/Historicas/", id, &dto)
	if err != nil || !found {
		return Historial{}, err
	}
	out, err := dto.toDomain()
	if err != nil {
		return Historial{}, invalid(opHistoricas, err)
	}
	return out, nil
}

func (c *Client) Cheques(ctx context.Context, id cuit.CUIT) (Cheques, error) {
	var dto chequesDTO
	found, err := c.get(ctx, opCheques, "/Deudas/ChequesRechazados/", id, &dto)
	if err != nil || !found {
		return Cheques{}, err
	}
	out, err := dto.toDomain()
	if err != nil {
		return Cheques{}, invalid(opCheques, err)
	}
	return out, nil
}

// get hace un intento. Devuelve found=false (sin error) en un 404, que para
// el BCRA significa "no hay datos para ese identificador".
func (c *Client) get(ctx context.Context, op, path string, id cuit.CUIT, out any) (found bool, err error) {
	if !id.Valid() {
		return false, &Error{Op: op, Kind: KindBadRequest, Err: errors.New("CUIT sin validar")}
	}
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, c.baseURL+path+id.Digits(), nil)
	if err != nil {
		return false, &Error{Op: op, Kind: KindUnavailable, Err: scrubURL(err)}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.ua)

	resp, err := c.hc.Do(req)
	if err != nil {
		return false, c.transportError(ctx, op, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		return false, c.transportError(ctx, op, err)
	}
	if len(body) > maxBodyBytes {
		return false, &Error{Op: op, Kind: KindInvalidResponse, StatusCode: resp.StatusCode,
			Err: fmt.Errorf("respuesta de más de %d bytes", maxBodyBytes)}
	}

	switch code := resp.StatusCode; {
	case code == http.StatusOK:
		// sigue abajo
	case code == http.StatusNotFound:
		return false, nil
	case code == http.StatusBadRequest:
		return false, &Error{Op: op, Kind: KindBadRequest, StatusCode: code, Err: apiMessage(body)}
	case code == http.StatusTooManyRequests, code >= 500:
		return false, &Error{Op: op, Kind: KindUnavailable, StatusCode: code, Retryable: true,
			RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"), time.Now()), Err: apiMessage(body)}
	default:
		// 401/403/otros: típicamente un bloqueo de Cloudflare. El BCRA no
		// está disponible para nosotros, pero reintentar ya no ayuda.
		return false, &Error{Op: op, Kind: KindUnavailable, StatusCode: code, Err: apiMessage(body)}
	}

	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		// Cuerpo ilegible con 200: puede ser una página intermedia (HTML de
		// Cloudflare) o una respuesta cortada. Es transitorio.
		return false, &Error{Op: op, Kind: KindUnavailable, StatusCode: resp.StatusCode, Retryable: true,
			Err: fmt.Errorf("cuerpo no es JSON: %w", err)}
	}
	if env.Status != http.StatusOK || len(env.Results) == 0 || string(env.Results) == "null" {
		return false, invalid(op, fmt.Errorf("envelope inesperado (status %d)", env.Status))
	}
	if err := json.Unmarshal(env.Results, out); err != nil {
		// JSON válido pero con otra forma: cambió el contrato. Reintentar
		// daría lo mismo.
		return false, invalid(op, err)
	}
	return true, nil
}

// transportError distingue "quien llama se fue" (devolvemos su error de
// context tal cual: no es culpa del BCRA) de "el BCRA no respondió a tiempo
// o la red falló" (transitorio, se reintenta).
func (c *Client) transportError(ctx context.Context, op string, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	return &Error{Op: op, Kind: KindUnavailable, Retryable: true, Err: scrubURL(err)}
}

func invalid(op string, err error) error {
	return &Error{Op: op, Kind: KindInvalidResponse, Err: err}
}

// apiMessage extrae errorMessages del cuerpo de error del BCRA. Esos
// mensajes son textos fijos ("Ingresar 11 dígitos...") sin el CUIT.
func apiMessage(body []byte) error {
	var env envelope
	if json.Unmarshal(body, &env) == nil && len(env.ErrorMessages) > 0 {
		return errors.New(strings.Join(env.ErrorMessages, "; "))
	}
	return nil
}

// parseRetryAfter acepta segundos o fecha HTTP. Devuelve 0 si no viene o no
// se entiende.
func parseRetryAfter(v string, now time.Time) time.Duration {
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil && secs >= 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil && t.After(now) {
		return t.Sub(now)
	}
	return 0
}
