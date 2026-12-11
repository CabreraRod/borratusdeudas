package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// turnstileHeader es donde el frontend manda el token del widget.
const turnstileHeader = "X-Turnstile-Token"

// CaptchaVerifier valida el token del captcha. nil = captcha desactivado
// (desarrollo local).
type CaptchaVerifier interface {
	Verify(ctx context.Context, token, remoteIP string) (bool, error)
}

// Turnstile verifica contra Cloudflare Turnstile.
type Turnstile struct {
	Secret   string
	Endpoint string // default: el de Cloudflare
	Client   *http.Client
}

const turnstileEndpoint = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

func (t *Turnstile) Verify(ctx context.Context, token, remoteIP string) (bool, error) {
	endpoint := t.Endpoint
	if endpoint == "" {
		endpoint = turnstileEndpoint
	}
	client := t.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	form := url.Values{"secret": {t.Secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode())) //nolint:gosec // endpoint fijo de configuración, no viene del usuario
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req) //nolint:gosec // ídem: URL de Cloudflare o de un test
	if err != nil {
		return false, fmt.Errorf("turnstile: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("turnstile: HTTP %d", resp.StatusCode)
	}
	var out struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, fmt.Errorf("turnstile: %w", err)
	}
	return out.Success, nil
}

// captcha exige un token válido. Si Cloudflare no responde, deja pasar
// (fail-open) y lo registra: el rate limit por IP sigue protegiendo al BCRA,
// y preferimos no dejar sin respuesta a una persona por una falla ajena.
func (s *server) captcha(next http.Handler) http.Handler {
	if s.captchaVerifier == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get(turnstileHeader)
		if token == "" {
			writeError(w, http.StatusForbidden, "captcha_requerido", "Falta completar la verificación anti-robots.")
			return
		}
		ok, err := s.captchaVerifier.Verify(r.Context(), token, s.clientIP(r))
		if err != nil {
			s.log.Warn("captcha no verificable, se deja pasar", "error", err)
			next.ServeHTTP(w, r)
			return
		}
		if !ok {
			writeError(w, http.StatusForbidden, "captcha_invalido", "La verificación anti-robots falló o venció. Recargá la página y probá de nuevo.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
