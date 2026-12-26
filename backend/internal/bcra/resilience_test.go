package bcra

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// recordingSleep no duerme: anota cuánto se habría esperado.
type recordingSleep struct {
	mu    sync.Mutex
	waits []time.Duration
}

func (s *recordingSleep) sleep(ctx context.Context, d time.Duration) error {
	s.mu.Lock()
	s.waits = append(s.waits, d)
	s.mu.Unlock()
	return ctx.Err()
}

// maxJitter hace el backoff determinista: siempre el techo.
func maxJitter(n int64) int64 { return n - 1 }

func newRetrying(f *fakeBCRA, timeout time.Duration, s *recordingSleep) *Retrying {
	return NewRetrying(f.client(timeout), RetryConfig{}, WithSleep(s.sleep), WithRand(maxJitter))
}

func TestRetry(t *testing.T) {
	tests := []struct {
		name     string
		script   func(w http.ResponseWriter, hit int)
		wantErr  error // nil = éxito
		wantHits int
		wantWait []time.Duration
	}{
		{
			name:     "500 dos veces y después OK",
			script:   failThenOK(2, func(w http.ResponseWriter) { writeStatus(w, 500, body500) }),
			wantHits: 3,
			wantWait: []time.Duration{200 * time.Millisecond, 400 * time.Millisecond},
		},
		{
			name:     "500 siempre: se rinde al tercer intento",
			script:   func(w http.ResponseWriter, _ int) { writeStatus(w, 500, body500) },
			wantErr:  ErrUnavailable,
			wantHits: 3,
			wantWait: []time.Duration{200 * time.Millisecond, 400 * time.Millisecond},
		},
		{
			name:     "400 nunca se reintenta",
			script:   func(w http.ResponseWriter, _ int) { writeFixture(t, w, "errors/400_parametro_erroneo.json") },
			wantErr:  ErrBadRequest,
			wantHits: 1,
		},
		{
			name:     "404 es éxito vacío, sin reintento",
			script:   func(w http.ResponseWriter, _ int) { writeFixture(t, w, "errors/404_sin_datos.json") },
			wantHits: 1,
		},
		{
			name: "429 respeta Retry-After",
			script: failThenOK(1, func(w http.ResponseWriter) {
				w.Header().Set("Retry-After", "2")
				writeStatus(w, http.StatusTooManyRequests, "")
			}),
			wantHits: 2,
			wantWait: []time.Duration{2 * time.Second},
		},
		{
			name: "Retry-After demasiado largo: no espera",
			script: func(w http.ResponseWriter, _ int) {
				w.Header().Set("Retry-After", "120")
				writeStatus(w, http.StatusServiceUnavailable, "")
			},
			wantErr:  ErrUnavailable,
			wantHits: 1,
		},
		{
			name:     "HTML de Cloudflare se reintenta",
			script:   failThenOK(1, func(w http.ResponseWriter) { writeStatus(w, 200, "<html>Just a moment...</html>") }),
			wantHits: 2,
			wantWait: []time.Duration{200 * time.Millisecond},
		},
		{
			name:     "JSON inválido de contrato no se reintenta",
			script:   func(w http.ResponseWriter, _ int) { writeStatus(w, 200, `{"status":200,"results":{"periodos":"x"}}`) },
			wantErr:  ErrInvalidResponse,
			wantHits: 1,
		},
		{
			name:     "403 (bloqueo) no se reintenta",
			script:   func(w http.ResponseWriter, _ int) { writeStatus(w, http.StatusForbidden, "denied") },
			wantErr:  ErrUnavailable,
			wantHits: 1,
		},
		{
			name: "lento una vez (timeout) y después OK",
			script: failThenOK(1, func(w http.ResponseWriter) {
				time.Sleep(300 * time.Millisecond)
				writeStatus(w, 200, `{}`)
			}),
			wantHits: 2,
			wantWait: []time.Duration{200 * time.Millisecond},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake(t, func(w http.ResponseWriter, _ *http.Request, _ string, hit int) { tt.script(w, hit) })
			s := &recordingSleep{}
			_, err := newRetrying(f, 100*time.Millisecond, s).Deudas(context.Background(), mustCUIT(t, cuitPersona))

			if tt.wantErr == nil && err != nil {
				t.Fatalf("err = %v, want éxito", err)
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got := f.Hits(opDeudas); got != tt.wantHits {
				t.Errorf("requests = %d, want %d", got, tt.wantHits)
			}
			if !equalDurations(s.waits, tt.wantWait) {
				t.Errorf("esperas = %v, want %v", s.waits, tt.wantWait)
			}
		})
	}
}

// failThenOK falla n veces con fail y después responde un 200 vacío válido.
func failThenOK(n int, fail func(http.ResponseWriter)) func(http.ResponseWriter, int) {
	return func(w http.ResponseWriter, hit int) {
		if hit <= n {
			fail(w)
			return
		}
		writeStatus(w, 200, `{"status":200,"results":{"periodos":[]}}`)
	}
}

func equalDurations(a, b []time.Duration) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestBackoffIsCappedAndJittered(t *testing.T) {
	r := NewRetrying(nil, RetryConfig{BaseDelay: 100 * time.Millisecond, MaxDelay: time.Second, MaxAttempts: 50},
		WithRand(maxJitter))
	want := []time.Duration{100, 200, 400, 800, 1000, 1000}
	for i, w := range want {
		if got := r.backoff(i); got != w*time.Millisecond {
			t.Errorf("backoff(%d) = %v, want %v", i, got, w*time.Millisecond)
		}
	}
	if got := r.backoff(70); got != time.Second {
		t.Errorf("backoff(70) = %v: overflow del shift", got)
	}
	// Con azar real, siempre dentro de [0, techo].
	real := NewRetrying(nil, RetryConfig{})
	for range 1000 {
		if d := real.backoff(3); d < 0 || d > 1600*time.Millisecond {
			t.Fatalf("backoff fuera de rango: %v", d)
		}
	}
}

func TestCallerCancellation(t *testing.T) {
	t.Run("cancelar no se reintenta ni se disfraza", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		f := newFake(t, func(w http.ResponseWriter, _ *http.Request, _ string, _ int) {
			cancel()
			time.Sleep(50 * time.Millisecond)
			writeStatus(w, 500, body500)
		})
		_, err := newRetrying(f, time.Second, &recordingSleep{}).Deudas(ctx, mustCUIT(t, cuitPersona))
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
		if f.Hits(opDeudas) != 1 {
			t.Errorf("requests = %d, want 1", f.Hits(opDeudas))
		}
	})

	t.Run("deadline corto: devuelve el error real sin esperar", func(t *testing.T) {
		f := newFake(t, func(w http.ResponseWriter, _ *http.Request, _ string, _ int) { writeStatus(w, 500, body500) })
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		s := &recordingSleep{}
		r := NewRetrying(f.client(time.Second), RetryConfig{BaseDelay: time.Second}, WithSleep(s.sleep), WithRand(maxJitter))
		_, err := r.Deudas(ctx, mustCUIT(t, cuitPersona))
		if !errors.Is(err, ErrUnavailable) || len(s.waits) != 0 {
			t.Fatalf("err = %v, esperas = %v; want ErrUnavailable sin esperar", err, s.waits)
		}
	})
}

// Ningún error, en ningún camino, puede llevar el CUIT (iría a los logs).
func TestErrorsNeverContainCUIT(t *testing.T) {
	id := mustCUIT(t, cuitPersona)
	scripts := map[string]func(http.ResponseWriter, *http.Request, string, int){
		"500": func(w http.ResponseWriter, _ *http.Request, _ string, _ int) { writeStatus(w, 500, body500) },
		"400": func(w http.ResponseWriter, _ *http.Request, _ string, _ int) {
			writeStatus(w, 400, `{"status":400,"errorMessages":["x"]}`)
		},
		"timeout": func(w http.ResponseWriter, _ *http.Request, _ string, _ int) { time.Sleep(200 * time.Millisecond) },
		"html":    func(w http.ResponseWriter, _ *http.Request, _ string, _ int) { writeStatus(w, 200, "<html>") },
		"invalid": func(w http.ResponseWriter, _ *http.Request, _ string, _ int) {
			writeStatus(w, 200, `{"status":200,"results":{"periodos":"x"}}`)
		},
	}
	for name, script := range scripts {
		t.Run(name, func(t *testing.T) {
			_, err := newFake(t, script).client(50*time.Millisecond).Deudas(context.Background(), id)
			if err == nil {
				t.Fatal("esperaba error")
			}
			if strings.Contains(err.Error(), id.Digits()) {
				t.Fatalf("el error filtra el CUIT: %v", err)
			}
		})
	}
	t.Run("conexión rechazada", func(t *testing.T) {
		c := NewClient(Config{BaseURL: "http://127.0.0.1:1", Timeout: time.Second})
		_, err := c.Deudas(context.Background(), id)
		if err == nil || strings.Contains(err.Error(), id.Digits()) {
			t.Fatalf("err = %v", err)
		}
		if !errors.Is(err, ErrUnavailable) {
			t.Fatalf("err = %v, want ErrUnavailable", err)
		}
	})
}

// --- Circuit breaker ---

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

var (
	errDown = &Error{Op: "x", Kind: KindUnavailable, Retryable: true}
	errBad  = &Error{Op: "x", Kind: KindBadRequest}
)

func TestBreakerStateMachine(t *testing.T) {
	clock := &fakeClock{t: time.Unix(0, 0)}
	var transitions []string
	b := NewBreaker(BreakerConfig{
		FailureThreshold: 3,
		OpenTimeout:      10 * time.Second,
		Now:              clock.Now,
		OnStateChange:    func(from, to State) { transitions = append(transitions, from.String()+"->"+to.String()) },
	})
	call := func(err error) bool {
		if !b.allow() {
			return false
		}
		b.record(classify(err))
		return true
	}

	// Un éxito en el medio reinicia el conteo: no son consecutivas.
	call(errDown)
	call(errDown)
	call(nil)
	call(errDown)
	call(errDown)
	if b.State() != StateClosed {
		t.Fatalf("estado = %v, want closed (fallas no consecutivas)", b.State())
	}
	// 400 y cancelaciones no cuentan como falla.
	call(errBad)
	call(context.Canceled)
	call(errDown)
	call(errDown)
	call(errDown)
	if b.State() != StateOpen {
		t.Fatalf("estado = %v, want open", b.State())
	}
	if call(nil) {
		t.Fatal("con el circuito abierto no debe pasar ninguna llamada")
	}

	// Pasado el timeout: half-open, pasa una sola prueba.
	clock.Advance(10 * time.Second)
	if !b.allow() {
		t.Fatal("después del timeout debe pasar la prueba")
	}
	if b.allow() {
		t.Fatal("en half-open pasa una sola prueba a la vez")
	}
	b.record(outcomeFailure)
	if b.State() != StateOpen {
		t.Fatalf("prueba fallida: estado = %v, want open", b.State())
	}

	// Nueva prueba exitosa: cierra.
	clock.Advance(10 * time.Second)
	if !call(nil) || b.State() != StateClosed {
		t.Fatalf("prueba exitosa: estado = %v, want closed", b.State())
	}

	want := []string{"closed->open", "open->half_open", "half_open->open", "open->half_open", "half_open->closed"}
	if strings.Join(transitions, ",") != strings.Join(want, ",") {
		t.Errorf("transiciones = %v, want %v", transitions, want)
	}
}

func TestBreakerHalfOpenIgnoredReleasesProbe(t *testing.T) {
	clock := &fakeClock{t: time.Unix(0, 0)}
	b := NewBreaker(BreakerConfig{FailureThreshold: 1, OpenTimeout: time.Second, Now: clock.Now})
	b.allow()
	b.record(outcomeFailure)
	clock.Advance(time.Second)
	b.allow()
	b.record(classify(context.Canceled)) // quien probaba se fue
	if b.State() != StateHalfOpen || !b.allow() {
		t.Fatal("una prueba cancelada debe liberar el lugar para otra")
	}
}

// Integración: BCRA caído -> el breaker abre y deja de pegarle.
func TestStackOpensCircuitAndFailsFast(t *testing.T) {
	f := newFake(t, func(w http.ResponseWriter, _ *http.Request, _ string, _ int) { writeStatus(w, 503, "") })
	s := &recordingSleep{}
	b := NewBreaker(BreakerConfig{FailureThreshold: 2, OpenTimeout: time.Minute})
	stack := NewGuarded(NewRetrying(f.client(time.Second), RetryConfig{}, WithSleep(s.sleep), WithRand(maxJitter)), b)
	id := mustCUIT(t, cuitPersona)

	for range 2 {
		if _, err := stack.Deudas(context.Background(), id); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("err = %v", err)
		}
	}
	hitsBefore := f.Hits(opDeudas)
	if hitsBefore != 6 { // 2 consultas × 3 intentos
		t.Errorf("requests = %d, want 6", hitsBefore)
	}

	start := time.Now()
	_, err := stack.Historicas(context.Background(), id)
	if !errors.Is(err, ErrCircuitOpen) || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrCircuitOpen (y ErrUnavailable)", err)
	}
	if f.Hits(opHistoricas) != 0 {
		t.Error("con el circuito abierto no debe llegar ningún request")
	}
	if el := time.Since(start); el > 10*time.Millisecond {
		t.Errorf("fail-fast tardó %v", el)
	}
}

// --- Consultar ---

func TestConsultar(t *testing.T) {
	id := mustCUIT(t, cuitPersona)

	t.Run("todo OK en paralelo", func(t *testing.T) {
		var mu sync.Mutex
		inFlight, peak := 0, 0
		f := newFake(t, func(w http.ResponseWriter, r *http.Request, op string, hit int) {
			mu.Lock()
			inFlight++
			peak = max(peak, inFlight)
			mu.Unlock()
			time.Sleep(50 * time.Millisecond)
			mu.Lock()
			inFlight--
			mu.Unlock()
			serveFixtureDir(t, "sintetico/persona_mora")(w, r, op, hit)
		})
		rep, err := Consultar(context.Background(), f.client(time.Second), id)
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Informe.Deudas) != 5 || len(rep.Historial.Periodos) != 24 || len(rep.Cheques.Rechazados) != 2 || rep.ChequesErr != nil {
			t.Errorf("reporte incompleto: %d deudas, %d meses, %d cheques, err %v",
				len(rep.Informe.Deudas), len(rep.Historial.Periodos), len(rep.Cheques.Rechazados), rep.ChequesErr)
		}
		if peak != 3 {
			t.Errorf("concurrencia máxima = %d, want 3", peak)
		}
	})

	// Regresión: errgroup cancela su contexto cuando Wait termina, también si
	// todo salió bien. Cheques no puede quedar afuera del grupo usándolo.
	t.Run("Cheques es el más lento: igual llega", func(t *testing.T) {
		f := newFake(t, func(w http.ResponseWriter, r *http.Request, op string, hit int) {
			if op == opCheques {
				time.Sleep(200 * time.Millisecond)
			}
			serveFixtureDir(t, "sintetico/persona_mora")(w, r, op, hit)
		})
		rep, err := Consultar(context.Background(), f.client(5*time.Second), id)
		if err != nil {
			t.Fatal(err)
		}
		if rep.ChequesErr != nil || len(rep.Cheques.Rechazados) != 2 {
			t.Errorf("ChequesErr = %v, cheques = %d; want nil y 2", rep.ChequesErr, len(rep.Cheques.Rechazados))
		}
	})

	t.Run("falla Cheques: el reporte sigue", func(t *testing.T) {
		f := newFake(t, func(w http.ResponseWriter, r *http.Request, op string, hit int) {
			if op == opCheques {
				writeStatus(w, 500, body500)
				return
			}
			serveFixtureDir(t, "sintetico/persona_mora")(w, r, op, hit)
		})
		rep, err := Consultar(context.Background(), f.client(time.Second), id)
		if err != nil {
			t.Fatal(err)
		}
		if !errors.Is(rep.ChequesErr, ErrUnavailable) || len(rep.Informe.Deudas) != 5 {
			t.Errorf("ChequesErr = %v, deudas = %d", rep.ChequesErr, len(rep.Informe.Deudas))
		}
	})

	t.Run("falla Deudas: error", func(t *testing.T) {
		f := newFake(t, func(w http.ResponseWriter, r *http.Request, op string, hit int) {
			if op == opDeudas {
				writeStatus(w, 500, body500)
				return
			}
			serveFixtureDir(t, "sintetico/persona_mora")(w, r, op, hit)
		})
		if _, err := Consultar(context.Background(), f.client(time.Second), id); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("err = %v, want ErrUnavailable", err)
		}
	})
}
