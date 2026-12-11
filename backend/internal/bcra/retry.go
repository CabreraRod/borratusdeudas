package bcra

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
)

// RetryConfig controla los reintentos. Solo se reintentan errores con
// Retryable=true (5xx, 429, timeout, red, cuerpo ilegible); nunca un 400.
type RetryConfig struct {
	MaxAttempts int           // intentos totales, incluido el primero. Default 3.
	BaseDelay   time.Duration // default 200ms
	MaxDelay    time.Duration // tope del backoff. Default 2s.
	// MaxRetryAfter: si el BCRA pide esperar más que esto, no esperamos y
	// devolvemos el error (mejor servir cache vieja que colgar al usuario).
	MaxRetryAfter time.Duration // default 3s
}

func (c *RetryConfig) defaults() {
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 3
	}
	if c.BaseDelay <= 0 {
		c.BaseDelay = 200 * time.Millisecond
	}
	if c.MaxDelay <= 0 {
		c.MaxDelay = 2 * time.Second
	}
	if c.MaxRetryAfter <= 0 {
		c.MaxRetryAfter = 3 * time.Second
	}
}

// Retrying envuelve un Fetcher con backoff exponencial y "full jitter":
// espera = random[0, min(MaxDelay, BaseDelay·2^intento)]. El jitter evita
// que muchos requests que fallaron juntos vuelvan a pegarle al BCRA juntos.
type Retrying struct {
	next  Fetcher
	cfg   RetryConfig
	sleep func(context.Context, time.Duration) error
	randN func(n int64) int64
}

var _ Fetcher = (*Retrying)(nil)

type RetryOption func(*Retrying)

// WithSleep reemplaza la espera (en tests, para no dormir de verdad).
func WithSleep(f func(context.Context, time.Duration) error) RetryOption {
	return func(r *Retrying) { r.sleep = f }
}

// WithRand reemplaza la fuente de azar del jitter (en tests, determinista).
func WithRand(f func(n int64) int64) RetryOption {
	return func(r *Retrying) { r.randN = f }
}

func NewRetrying(next Fetcher, cfg RetryConfig, opts ...RetryOption) *Retrying {
	cfg.defaults()
	r := &Retrying{next: next, cfg: cfg, sleep: sleepCtx, randN: rand.Int64N}
	for _, o := range opts {
		o(r)
	}
	return r
}

func (r *Retrying) Deudas(ctx context.Context, id cuit.CUIT) (Informe, error) {
	return retry(ctx, r, func(ctx context.Context) (Informe, error) { return r.next.Deudas(ctx, id) })
}

func (r *Retrying) Historicas(ctx context.Context, id cuit.CUIT) (Historial, error) {
	return retry(ctx, r, func(ctx context.Context) (Historial, error) { return r.next.Historicas(ctx, id) })
}

func (r *Retrying) Cheques(ctx context.Context, id cuit.CUIT) (Cheques, error) {
	return retry(ctx, r, func(ctx context.Context) (Cheques, error) { return r.next.Cheques(ctx, id) })
}

func retry[T any](ctx context.Context, r *Retrying, call func(context.Context) (T, error)) (T, error) {
	var zero T
	for attempt := 0; ; attempt++ {
		v, err := call(ctx)
		if err == nil {
			return v, nil
		}
		var be *Error
		if !errors.As(err, &be) || !be.Retryable || attempt+1 >= r.cfg.MaxAttempts {
			return zero, err
		}
		wait := r.backoff(attempt)
		if be.RetryAfter > 0 {
			if be.RetryAfter > r.cfg.MaxRetryAfter {
				return zero, err
			}
			wait = max(wait, be.RetryAfter)
		}
		// Si el deadline de quien llama no alcanza para esperar y reintentar,
		// devolvemos ya el error real en vez de un DeadlineExceeded.
		if dl, ok := ctx.Deadline(); ok && time.Until(dl) <= wait {
			return zero, err
		}
		if err := r.sleep(ctx, wait); err != nil {
			return zero, err
		}
	}
}

func (r *Retrying) backoff(attempt int) time.Duration {
	ceiling := r.cfg.MaxDelay
	if attempt < 30 { // evita overflow del shift
		ceiling = min(ceiling, r.cfg.BaseDelay<<attempt)
	}
	return time.Duration(r.randN(int64(ceiling) + 1))
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
