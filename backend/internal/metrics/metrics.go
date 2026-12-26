// Package metrics define las métricas Prometheus del servicio. Usa un
// registry propio (no el global) para que los tests creen uno por caso.
//
// Ninguna etiqueta lleva datos de usuario: la ruta se registra como patrón
// ("/api/v1/situacion/{cuit}"), nunca como path real.
package metrics

import (
	"errors"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/CabreraRod/borratusdeudas/backend/internal/bcra"
)

type Metrics struct {
	Registry *prometheus.Registry

	HTTPDuration      *prometheus.HistogramVec
	CacheResults      *prometheus.CounterVec
	BCRAErrors        *prometheus.CounterVec
	CircuitState      prometheus.Gauge
	RateLimitRejected *prometheus.CounterVec
	Consultas         *prometheus.CounterVec
	Planes            *prometheus.CounterVec
	Ofertas           *prometheus.CounterVec
}

func New() *Metrics {
	reg := prometheus.NewRegistry()
	m := &Metrics{
		Registry: reg,
		HTTPDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "http_request_duration_seconds",
			Help: "Latencia de los requests HTTP por ruta.",
			// De 5 ms (cache caliente) a 10 s (BCRA lento con reintentos).
			Buckets: []float64{.005, .01, .025, .05, .1, .2, .5, 1, 2, 3, 5, 10},
		}, []string{"route", "method", "status"}),
		CacheResults: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "situacion_cache_results_total",
			Help: "Resultados de cache de la consulta de situación: hit, miss o stale.",
		}, []string{"result"}),
		BCRAErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "bcra_errors_total",
			Help: "Errores al consultar al BCRA por tipo.",
		}, []string{"kind"}),
		CircuitState: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "bcra_circuit_state",
			Help: "Estado del circuit breaker del BCRA: 0 closed, 1 open, 2 half_open.",
		}),
		RateLimitRejected: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ratelimit_rejections_total",
			Help: "Requests rechazados por rate limit.",
		}, []string{"route"}),
		Consultas: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "consultas_total",
			Help: "Consultas de situación respondidas, por resultado (anónimo).",
		}, []string{"result"}),
		Planes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "planes_total",
			Help: "Planes de pago calculados, por resultado (anónimo).",
		}, []string{"result"}),
		Ofertas: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ofertas_total",
			Help: "Ofertas de refinanciación evaluadas, por resultado (anónimo).",
		}, []string{"result"}),
	}
	reg.MustRegister(m.HTTPDuration, m.CacheResults, m.BCRAErrors, m.CircuitState,
		m.RateLimitRejected, m.Consultas, m.Planes, m.Ofertas,
		collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	return m
}

// Handler expone /metrics.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{Registry: m.Registry})
}

// CacheResult implementa situacion.Observer.
func (m *Metrics) CacheResult(result string) { m.CacheResults.WithLabelValues(result).Inc() }

// BCRAError implementa situacion.Observer.
func (m *Metrics) BCRAError(err error) { m.BCRAErrors.WithLabelValues(errorKind(err)).Inc() }

// OnBreakerChange se engancha en bcra.BreakerConfig.OnStateChange.
func (m *Metrics) OnBreakerChange(_, to bcra.State) { m.CircuitState.Set(float64(to)) }

func errorKind(err error) string {
	var be *bcra.Error
	switch {
	case errors.Is(err, bcra.ErrCircuitOpen):
		return "circuit_open"
	case errors.As(err, &be) && be.StatusCode == http.StatusTooManyRequests:
		return "rate_limited"
	case errors.As(err, &be) && be.StatusCode >= 500:
		return "server_error"
	case errors.Is(err, bcra.ErrBadRequest):
		return "bad_request"
	case errors.Is(err, bcra.ErrInvalidResponse):
		return "invalid_response"
	case errors.Is(err, bcra.ErrUnavailable):
		return "unavailable"
	default:
		return "other"
	}
}
