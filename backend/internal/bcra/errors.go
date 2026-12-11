package bcra

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

// Sentinelas para usar con errors.Is. Ningún error de este paquete incluye
// el CUIT consultado: la URL del request se descarta antes de envolver.
var (
	// ErrBadRequest: el BCRA rechazó el identificador (400). Nunca se reintenta.
	ErrBadRequest = errors.New("bcra: identificador rechazado")
	// ErrUnavailable: el BCRA no respondió bien (5xx, 429, timeout, red, cuerpo
	// ilegible). Es la señal para servir datos de cache aunque estén vencidos.
	ErrUnavailable = errors.New("bcra: servicio no disponible")
	// ErrCircuitOpen: el circuit breaker está abierto y no se llamó al BCRA.
	// También cumple errors.Is(err, ErrUnavailable).
	ErrCircuitOpen = errors.New("bcra: circuit breaker abierto")
	// ErrInvalidResponse: respuesta 200 con datos que no sabemos interpretar
	// (contrato roto). No se reintenta: el resultado sería el mismo.
	ErrInvalidResponse = errors.New("bcra: respuesta inválida")
)

// Kind clasifica los errores del BCRA.
type Kind uint8

const (
	KindUnavailable Kind = iota + 1
	KindBadRequest
	KindCircuitOpen
	KindInvalidResponse
)

// Error es el único tipo de error que devuelve el cliente (además de los de
// context cuando quien llama cancela).
type Error struct {
	Op         string // "Deudas" | "Historicas" | "ChequesRechazados"
	Kind       Kind
	StatusCode int           // 0 si no hubo respuesta HTTP
	RetryAfter time.Duration // pedido por el BCRA en un 429/503, si vino
	Retryable  bool
	Err        error
}

func (e *Error) Error() string {
	msg := "bcra " + e.Op + ": " + e.kindText()
	if e.StatusCode != 0 {
		msg += fmt.Sprintf(" (HTTP %d)", e.StatusCode)
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *Error) kindText() string {
	switch e.Kind {
	case KindBadRequest:
		return "identificador rechazado"
	case KindCircuitOpen:
		return "circuit breaker abierto"
	case KindInvalidResponse:
		return "respuesta inválida"
	default:
		return "servicio no disponible"
	}
}

func (e *Error) Unwrap() error { return e.Err }

// Is conecta Kind con las sentinelas.
func (e *Error) Is(target error) bool {
	switch target {
	case ErrBadRequest:
		return e.Kind == KindBadRequest
	case ErrUnavailable:
		return e.Kind == KindUnavailable || e.Kind == KindCircuitOpen
	case ErrCircuitOpen:
		return e.Kind == KindCircuitOpen
	case ErrInvalidResponse:
		return e.Kind == KindInvalidResponse
	}
	return false
}

// scrubURL saca la URL (que contiene el CUIT) de los errores de net/http.
func scrubURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
