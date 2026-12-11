package bcra

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
)

// State del circuit breaker.
type State uint8

const (
	StateClosed   State = iota // normal: las llamadas pasan
	StateOpen                  // el BCRA viene fallando: cortamos sin llamar
	StateHalfOpen              // pasó el enfriamiento: dejamos pasar una prueba
)

func (s State) String() string {
	switch s {
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half_open"
	default:
		return "closed"
	}
}

type BreakerConfig struct {
	// FailureThreshold: fallas consecutivas que abren el circuito. Default 5.
	FailureThreshold int
	// OpenTimeout: cuánto queda abierto antes de probar de nuevo. Default 30s.
	OpenTimeout time.Duration
	// OnStateChange se llama (con el lock tomado: debe ser rápida) en cada
	// transición. Pensado para métricas y logs.
	OnStateChange func(from, to State)
	// Now permite inyectar un reloj en tests.
	Now func() time.Time
}

// Breaker es un circuit breaker de tres estados por fallas consecutivas.
//
// Cuenta como falla solo lo que indica que el BCRA está mal (ErrUnavailable).
// Un 400 o un 404 prueban que el BCRA responde, así que cuentan como éxito.
// Una cancelación de quien llama no dice nada del BCRA y no cuenta.
// En half-open pasa una sola llamada de prueba; las demás fallan rápido
// hasta que la prueba termine.
type Breaker struct {
	cfg BreakerConfig

	mu       sync.Mutex
	state    State
	failures int
	openedAt time.Time
	probing  bool
}

func NewBreaker(cfg BreakerConfig) *Breaker {
	if cfg.FailureThreshold <= 0 {
		cfg.FailureThreshold = 5
	}
	if cfg.OpenTimeout <= 0 {
		cfg.OpenTimeout = 30 * time.Second
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Breaker{cfg: cfg}
}

// State devuelve el estado actual (para métricas y /readyz).
func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state
}

type outcome uint8

const (
	outcomeSuccess outcome = iota
	outcomeFailure
	outcomeIgnored
)

func classify(err error) outcome {
	switch {
	case err == nil, errors.Is(err, ErrBadRequest):
		return outcomeSuccess
	case errors.Is(err, ErrUnavailable):
		return outcomeFailure
	default:
		// context.Canceled/DeadlineExceeded de quien llama, o respuesta
		// inválida (contrato roto: el BCRA respondió, abrir no ayuda).
		return outcomeIgnored
	}
}

// allow decide si la llamada pasa. Si pasa en half-open, es la prueba.
func (b *Breaker) allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case StateClosed:
		return true
	case StateOpen:
		if b.cfg.Now().Sub(b.openedAt) < b.cfg.OpenTimeout {
			return false
		}
		b.setState(StateHalfOpen)
		b.probing = true
		return true
	default: // half-open
		if b.probing {
			return false
		}
		b.probing = true
		return true
	}
}

func (b *Breaker) record(o outcome) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == StateHalfOpen {
		b.probing = false
		switch o {
		case outcomeSuccess:
			b.failures = 0
			b.setState(StateClosed)
		case outcomeFailure:
			b.trip()
		}
		// ignored: seguimos en half-open; la próxima llamada vuelve a probar.
		return
	}
	switch o {
	case outcomeSuccess:
		b.failures = 0
	case outcomeFailure:
		b.failures++
		if b.state == StateClosed && b.failures >= b.cfg.FailureThreshold {
			b.trip()
		}
	}
}

func (b *Breaker) trip() {
	b.openedAt = b.cfg.Now()
	b.failures = 0
	b.setState(StateOpen)
}

func (b *Breaker) setState(s State) {
	if s == b.state {
		return
	}
	from := b.state
	b.state = s
	if b.cfg.OnStateChange != nil {
		b.cfg.OnStateChange(from, s)
	}
}

// Guarded aplica un Breaker a un Fetcher. Va por fuera de Retrying: una
// consulta con todos sus reintentos cuenta como una sola falla, y con el
// circuito abierto no se reintenta nada.
type Guarded struct {
	next Fetcher
	b    *Breaker
}

var _ Fetcher = (*Guarded)(nil)

func NewGuarded(next Fetcher, b *Breaker) *Guarded { return &Guarded{next: next, b: b} }

func (g *Guarded) Deudas(ctx context.Context, id cuit.CUIT) (Informe, error) {
	return guard(ctx, g.b, opDeudas, func(ctx context.Context) (Informe, error) { return g.next.Deudas(ctx, id) })
}

func (g *Guarded) Historicas(ctx context.Context, id cuit.CUIT) (Historial, error) {
	return guard(ctx, g.b, opHistoricas, func(ctx context.Context) (Historial, error) { return g.next.Historicas(ctx, id) })
}

func (g *Guarded) Cheques(ctx context.Context, id cuit.CUIT) (Cheques, error) {
	return guard(ctx, g.b, opCheques, func(ctx context.Context) (Cheques, error) { return g.next.Cheques(ctx, id) })
}

func guard[T any](ctx context.Context, b *Breaker, op string, call func(context.Context) (T, error)) (T, error) {
	if !b.allow() {
		var zero T
		return zero, &Error{Op: op, Kind: KindCircuitOpen}
	}
	v, err := call(ctx)
	b.record(classify(err))
	return v, err
}
