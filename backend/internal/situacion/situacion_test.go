package situacion

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/bcra"
	"github.com/CabreraRod/borratusdeudas/backend/internal/cache"
	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
	"github.com/CabreraRod/borratusdeudas/backend/internal/privacy"
)

// fakeFetcher responde lo que se le programe y cuenta las llamadas.
type fakeFetcher struct {
	calls      atomic.Int32
	err        atomic.Pointer[error]
	chequesErr atomic.Pointer[error]
	gate       chan struct{} // si no es nil, Deudas espera a que se cierre
}

func (f *fakeFetcher) setErr(err error)        { f.err.Store(&err) }
func (f *fakeFetcher) setChequesErr(err error) { f.chequesErr.Store(&err) }

func (f *fakeFetcher) loadErr(p *atomic.Pointer[error]) error {
	if e := p.Load(); e != nil {
		return *e
	}
	return nil
}

func (f *fakeFetcher) Deudas(ctx context.Context, _ cuit.CUIT) (bcra.Informe, error) {
	f.calls.Add(1)
	if f.gate != nil {
		select {
		case <-f.gate:
		case <-ctx.Done():
			return bcra.Informe{}, ctx.Err()
		}
	}
	if err := f.loadErr(&f.err); err != nil {
		return bcra.Informe{}, err
	}
	return bcra.Informe{Deudas: []bcra.Deuda{{Entidad: "BANCO", Situacion: bcra.Normal, Monto: 100}}}, nil
}

func (f *fakeFetcher) Historicas(context.Context, cuit.CUIT) (bcra.Historial, error) {
	if err := f.loadErr(&f.err); err != nil {
		return bcra.Historial{}, err
	}
	return bcra.Historial{}, nil
}

func (f *fakeFetcher) Cheques(context.Context, cuit.CUIT) (bcra.Cheques, error) {
	if err := f.loadErr(&f.chequesErr); err != nil {
		return bcra.Cheques{}, err
	}
	return bcra.Cheques{}, nil
}

type recObserver struct {
	mu      sync.Mutex
	results []string
	errs    int
}

func (r *recObserver) CacheResult(s string) {
	r.mu.Lock()
	r.results = append(r.results, s)
	r.mu.Unlock()
}
func (r *recObserver) BCRAError(error) { r.mu.Lock(); r.errs++; r.mu.Unlock() }
func (r *recObserver) last() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.results[len(r.results)-1]
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type fixture struct {
	svc   *Service
	f     *fakeFetcher
	obs   *recObserver
	clk   *clock
	cache *cache.Memory
	id    cuit.CUIT
}

func setup(t *testing.T) *fixture {
	t.Helper()
	h, err := privacy.NewHasher(bytes.Repeat([]byte("s"), 32))
	if err != nil {
		t.Fatal(err)
	}
	fx := &fixture{f: &fakeFetcher{}, obs: &recObserver{}, clk: &clock{t: time.Unix(1_800_000_000, 0)}}
	fx.cache = cache.NewMemory(100, fx.clk.now)
	fx.svc = New(fx.f, fx.cache, h, Config{}, WithObserver(fx.obs), WithClock(fx.clk.now))
	fx.id, _ = cuit.Parse("20123456786")
	return fx
}

var errDown = &bcra.Error{Op: "Deudas", Kind: bcra.KindUnavailable, Retryable: true}

func TestCacheLifecycle(t *testing.T) {
	fx := setup(t)
	ctx := context.Background()

	// 1. Primera consulta: miss, va al BCRA.
	r, err := fx.svc.Get(ctx, fx.id)
	if err != nil || r.Stale || fx.f.calls.Load() != 1 || fx.obs.last() != "miss" {
		t.Fatalf("miss: %+v %v calls=%d", r, err, fx.f.calls.Load())
	}
	// 2. Dentro de las 24 h: hit, no va al BCRA.
	fx.clk.add(23 * time.Hour)
	if _, err := fx.svc.Get(ctx, fx.id); err != nil || fx.f.calls.Load() != 1 || fx.obs.last() != "hit" {
		t.Fatalf("hit: err=%v calls=%d", err, fx.f.calls.Load())
	}
	// 3. Vencida y el BCRA caído: se sirve la vieja marcada stale.
	fx.clk.add(2 * time.Hour)
	fx.f.setErr(errDown)
	r, err = fx.svc.Get(ctx, fx.id)
	if err != nil || !r.Stale || fx.obs.last() != "stale" || len(r.Informe.Deudas) != 1 {
		t.Fatalf("stale: %+v %v", r, err)
	}
	if !r.FetchedAt.Equal(time.Unix(1_800_000_000, 0)) {
		t.Errorf("FetchedAt = %v, debe ser el de la consulta original", r.FetchedAt)
	}
	// 4. El BCRA vuelve: miss y dato nuevo.
	fx.f.setErr(nil)
	r, err = fx.svc.Get(ctx, fx.id)
	if err != nil || r.Stale || fx.obs.last() != "miss" || !r.FetchedAt.Equal(fx.clk.now()) {
		t.Fatalf("recuperación: %+v %v", r, err)
	}
	// 5. Pasada la retención (72 h) sin BCRA: ya no hay nada para servir.
	fx.clk.add(73 * time.Hour)
	fx.f.setErr(errDown)
	if _, err := fx.svc.Get(ctx, fx.id); !errors.Is(err, bcra.ErrUnavailable) {
		t.Fatalf("sin cache: err = %v, want ErrUnavailable", err)
	}
}

func TestNoCacheBCRADown(t *testing.T) {
	fx := setup(t)
	fx.f.setErr(errDown)
	if _, err := fx.svc.Get(context.Background(), fx.id); !errors.Is(err, bcra.ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if fx.cache.Len() != 0 {
		t.Error("no debe cachear errores")
	}
}

func TestBadRequestIsNotServedStale(t *testing.T) {
	fx := setup(t)
	ctx := context.Background()
	_, _ = fx.svc.Get(ctx, fx.id)
	fx.clk.add(25 * time.Hour)
	fx.f.setErr(&bcra.Error{Kind: bcra.KindBadRequest})
	if _, err := fx.svc.Get(ctx, fx.id); !errors.Is(err, bcra.ErrBadRequest) {
		t.Fatalf("err = %v, want ErrBadRequest", err)
	}
}

func TestPartialResultExpiresSooner(t *testing.T) {
	fx := setup(t)
	ctx := context.Background()
	fx.f.setChequesErr(errDown)
	r, err := fx.svc.Get(ctx, fx.id)
	if err != nil || r.ChequesDisponibles {
		t.Fatalf("parcial: %+v %v", r, err)
	}
	fx.clk.add(10 * time.Minute)
	_, _ = fx.svc.Get(ctx, fx.id)
	if fx.f.calls.Load() != 1 {
		t.Fatal("a los 10 min todavía debería ser hit")
	}
	fx.clk.add(6 * time.Minute)
	fx.f.setChequesErr(nil)
	r, _ = fx.svc.Get(ctx, fx.id)
	if fx.f.calls.Load() != 2 || !r.ChequesDisponibles {
		t.Fatalf("a los 16 min debería reintentar: calls=%d cheques=%v", fx.f.calls.Load(), r.ChequesDisponibles)
	}
}

func TestSingleflightCoalesces(t *testing.T) {
	fx := setup(t)
	fx.f.gate = make(chan struct{})
	const n = 50
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for range n {
		wg.Go(func() {
			_, err := fx.svc.Get(context.Background(), fx.id)
			errs <- err
		})
	}
	// Esperar a que la primera llamada esté adentro del fetcher.
	for fx.f.calls.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond) // dar tiempo a que lleguen los demás
	close(fx.f.gate)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := fx.f.calls.Load(); got != 1 {
		t.Fatalf("%d requests concurrentes generaron %d consultas al BCRA, want 1", n, got)
	}
}

// Si el primer usuario cancela, los que esperan la misma consulta no fallan.
func TestFirstCallerCancelDoesNotBreakOthers(t *testing.T) {
	fx := setup(t)
	fx.f.gate = make(chan struct{})

	ctx1, cancel1 := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() {
		_, err := fx.svc.Get(ctx1, fx.id)
		first <- err
	}()
	for fx.f.calls.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	second := make(chan error, 1)
	go func() {
		_, err := fx.svc.Get(context.Background(), fx.id)
		second <- err
	}()
	time.Sleep(10 * time.Millisecond)
	cancel1()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatalf("primero: err = %v, want Canceled", err)
	}
	close(fx.f.gate)
	if err := <-second; err != nil {
		t.Fatalf("segundo: err = %v, want éxito", err)
	}
}

func TestCacheKeyHasNoCUIT(t *testing.T) {
	fx := setup(t)
	spy := &spyCache{Cache: fx.cache}
	fx.svc.cache = spy
	_, _ = fx.svc.Get(context.Background(), fx.id)
	if len(spy.keys) == 0 {
		t.Fatal("no se usó la cache")
	}
	for _, k := range spy.keys {
		if bytes.Contains([]byte(k), []byte(fx.id.Digits())) {
			t.Fatalf("la clave de cache contiene el CUIT: %s", k)
		}
	}
}

type spyCache struct {
	cache.Cache
	mu   sync.Mutex
	keys []string
}

func (s *spyCache) Get(ctx context.Context, k string) (cache.Entry, bool, error) {
	s.mu.Lock()
	s.keys = append(s.keys, k)
	s.mu.Unlock()
	return s.Cache.Get(ctx, k)
}

// Una cache rota no rompe la consulta.
func TestBrokenCacheIsIgnored(t *testing.T) {
	fx := setup(t)
	fx.svc.cache = brokenCache{}
	if _, err := fx.svc.Get(context.Background(), fx.id); err != nil {
		t.Fatalf("err = %v", err)
	}
}

type brokenCache struct{}

func (brokenCache) Get(context.Context, string) (cache.Entry, bool, error) {
	return cache.Entry{}, false, errors.New("redis caído")
}
func (brokenCache) Set(context.Context, string, []byte, time.Duration) error {
	return errors.New("redis caído")
}
