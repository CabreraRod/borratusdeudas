// Package situacion resuelve "¿cómo estoy?" para un CUIT: consulta al BCRA a
// través de la cache, con modo degradado y coalescing de requests.
//
// Flujo de Get:
//
//	cache fresca            -> se devuelve (hit)
//	si no, una sola consulta al BCRA por CUIT a la vez (singleflight)
//	  OK                    -> se guarda y se devuelve (miss)
//	  falla + había cache   -> se devuelve la vieja con Stale=true (stale)
//	  falla sin cache       -> error
package situacion

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/CabreraRod/borratusdeudas/backend/internal/bcra"
	"github.com/CabreraRod/borratusdeudas/backend/internal/cache"
	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
	"github.com/CabreraRod/borratusdeudas/backend/internal/privacy"
)

// Result es lo que se cachea y lo que recibe la capa HTTP.
type Result struct {
	Informe   bcra.Informe   `json:"informe"`
	Historial bcra.Historial `json:"historial"`
	Cheques   bcra.Cheques   `json:"cheques"`
	// ChequesDisponibles es false si falló solo la consulta de cheques.
	ChequesDisponibles bool      `json:"chequesDisponibles"`
	FetchedAt          time.Time `json:"fetchedAt"`
	// Stale: el BCRA no respondió y este dato es de una consulta anterior.
	Stale bool `json:"-"`
}

// Observer recibe los eventos que alimentan las métricas.
type Observer interface {
	CacheResult(result string) // "hit" | "miss" | "stale"
	BCRAError(err error)
}

type Config struct {
	// FreshTTL: cuánto se considera fresco un resultado. El BCRA actualiza
	// la central una vez por mes, así que 24 h es conservador. Default 24h.
	FreshTTL time.Duration
	// PartialTTL: frescura de un resultado al que le faltaron los cheques:
	// se reintenta antes. Default 15m.
	PartialTTL time.Duration
	// Retention: cuánto se guarda para el modo degradado. Default 72h.
	Retention time.Duration
	// FetchTimeout: tope de la consulta completa al BCRA. Default 10s.
	FetchTimeout time.Duration
}

func (c *Config) defaults() {
	if c.FreshTTL <= 0 {
		c.FreshTTL = 24 * time.Hour
	}
	if c.PartialTTL <= 0 {
		c.PartialTTL = 15 * time.Minute
	}
	if c.Retention < c.FreshTTL {
		c.Retention = max(72*time.Hour, c.FreshTTL)
	}
	if c.FetchTimeout <= 0 {
		c.FetchTimeout = 10 * time.Second
	}
}

type Service struct {
	fetcher bcra.Fetcher
	cache   cache.Cache
	hasher  *privacy.Hasher
	cfg     Config
	obs     Observer
	log     *slog.Logger
	now     func() time.Time
	sf      singleflight.Group
}

type Option func(*Service)

func WithObserver(o Observer) Option        { return func(s *Service) { s.obs = o } }
func WithLogger(l *slog.Logger) Option      { return func(s *Service) { s.log = l } }
func WithClock(now func() time.Time) Option { return func(s *Service) { s.now = now } }

func New(f bcra.Fetcher, c cache.Cache, h *privacy.Hasher, cfg Config, opts ...Option) *Service {
	cfg.defaults()
	s := &Service{fetcher: f, cache: c, hasher: h, cfg: cfg, obs: nopObserver{}, log: slog.New(slog.DiscardHandler), now: time.Now}
	for _, o := range opts {
		o(s)
	}
	return s
}

const keyPrefix = "situacion:v1:"

// Get devuelve la situación del CUIT. Los errores son los de bcra
// (ErrBadRequest, ErrUnavailable, ErrInvalidResponse) o los del context.
func (s *Service) Get(ctx context.Context, id cuit.CUIT) (Result, error) {
	key := keyPrefix + s.hasher.Key(id)
	cached, haveCached := s.load(ctx, key)
	if haveCached && s.isFresh(cached) {
		s.obs.CacheResult("hit")
		return cached, nil
	}

	// Una sola consulta al BCRA por clave, aunque lleguen N requests a la vez.
	// La consulta no depende del context de quien llegó primero: si ese
	// usuario cierra la pestaña, los demás que esperan no deben fallar.
	ch := s.sf.DoChan(key, func() (any, error) {
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.cfg.FetchTimeout)
		defer cancel()
		rep, err := bcra.Consultar(fctx, s.fetcher, id)
		if err != nil {
			return nil, err
		}
		res := Result{
			Informe:            rep.Informe,
			Historial:          rep.Historial,
			Cheques:            rep.Cheques,
			ChequesDisponibles: rep.ChequesErr == nil,
			FetchedAt:          s.now(),
		}
		if rep.ChequesErr != nil {
			s.obs.BCRAError(rep.ChequesErr)
		}
		s.store(fctx, key, res)
		return res, nil
	})

	var r singleflight.Result
	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	case r = <-ch:
	}
	if r.Err == nil {
		s.obs.CacheResult("miss")
		return r.Val.(Result), nil
	}

	err := r.Err
	s.obs.BCRAError(err)
	if haveCached && !errors.Is(err, bcra.ErrBadRequest) {
		s.obs.CacheResult("stale")
		s.log.WarnContext(ctx, "sirviendo dato vencido", "error", err, "edad", s.now().Sub(cached.FetchedAt).Round(time.Minute))
		cached.Stale = true
		return cached, nil
	}
	return Result{}, err
}

func (s *Service) isFresh(r Result) bool {
	ttl := s.cfg.FreshTTL
	if !r.ChequesDisponibles {
		ttl = s.cfg.PartialTTL
	}
	return s.now().Sub(r.FetchedAt) < ttl
}

// load trata cualquier problema de la cache como un miss: la cache es una
// optimización, nunca la razón de un error.
func (s *Service) load(ctx context.Context, key string) (Result, bool) {
	e, ok, err := s.cache.Get(ctx, key)
	if err != nil {
		s.log.WarnContext(ctx, "cache get falló", "error", err)
		return Result{}, false
	}
	if !ok {
		return Result{}, false
	}
	var r Result
	if err := json.Unmarshal(e.Value, &r); err != nil {
		s.log.WarnContext(ctx, "cache con contenido ilegible", "error", err)
		return Result{}, false
	}
	return r, true
}

func (s *Service) store(ctx context.Context, key string, r Result) {
	b, err := json.Marshal(r)
	if err == nil {
		err = s.cache.Set(ctx, key, b, s.cfg.Retention)
	}
	if err != nil {
		s.log.WarnContext(ctx, "cache set falló", "error", err)
	}
}

type nopObserver struct{}

func (nopObserver) CacheResult(string) {}
func (nopObserver) BCRAError(error)    {}
