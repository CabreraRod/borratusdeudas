// Package httpapi expone la API HTTP:
//
//	GET  /api/v1/situacion/{cuit}  situación en la Central de Deudores
//	POST /api/v1/plan              plan de pagos (avalancha vs bola de nieve)
//	POST /api/v1/oferta            costo real de una oferta de refinanciación
//	GET  /healthz /readyz /metrics
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/CabreraRod/borratusdeudas/backend/internal/bcra"
	"github.com/CabreraRod/borratusdeudas/backend/internal/metrics"
)

type Deps struct {
	Situacion SituacionGetter
	Metrics   *metrics.Metrics
	Logger    *slog.Logger
	// BreakerState se informa en /readyz (puede ser nil).
	BreakerState func() bcra.State
	// Límites por IP. Situación es caro (pega al BCRA); plan es solo CPU.
	SituacionLimit Limit
	PlanLimit      Limit
	Captcha        CaptchaVerifier // nil = sin captcha
	ClientIP       func(*http.Request) string
	AllowedOrigins []string
	Now            func() time.Time // para los tests del rate limit
	// MetricsToken: si no está vacío, /metrics exige "Authorization: Bearer <token>".
	MetricsToken string
	// HideMetrics: no exponer /metrics (404). Las métricas se siguen juntando.
	HideMetrics bool
}

type server struct {
	situacion       SituacionGetter
	metrics         *metrics.Metrics
	log             *slog.Logger
	breakerState    func() bcra.State
	captchaVerifier CaptchaVerifier
	clientIP        func(*http.Request) string
	ready           atomic.Bool
}

// Server es el handler HTTP con un switch de "listo" para el apagado prolijo.
type Server struct {
	http.Handler
	s *server
}

// SetReady controla /readyz. Al apagar se pone en false primero, para que el
// balanceador deje de mandar tráfico antes de cortar.
func (s *Server) SetReady(v bool) { s.s.ready.Store(v) }

func NewServer(d Deps) *Server {
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	if d.ClientIP == nil {
		d.ClientIP = ClientIP("")
	}
	if d.SituacionLimit.Burst == 0 {
		d.SituacionLimit = PerMinute(10, 5)
	}
	if d.PlanLimit.Burst == 0 {
		d.PlanLimit = PerMinute(60, 20)
	}
	s := &server{
		situacion:       d.Situacion,
		metrics:         d.Metrics,
		log:             d.Logger,
		breakerState:    d.BreakerState,
		captchaVerifier: d.Captcha,
		clientIP:        d.ClientIP,
	}
	s.ready.Store(true)

	r := chi.NewRouter()
	r.Use(s.observe, s.recoverer, securityHeaders, cors(d.AllowedOrigins))
	r.Get("/healthz", s.healthz)
	r.Get("/readyz", s.readyz)
	if !d.HideMetrics {
		r.Method(http.MethodGet, "/metrics", requireBearer(d.MetricsToken, d.Metrics.Handler()))
	}

	sitLimiter := newIPLimiter(d.SituacionLimit, d.Now)
	planLimiter := newIPLimiter(d.PlanLimit, d.Now)
	r.Route("/api/v1", func(r chi.Router) {
		r.With(s.rateLimit(sitLimiter), s.captcha).Get("/situacion/{cuit}", s.getSituacion)
		r.With(s.rateLimit(planLimiter)).Post("/plan", s.postPlan)
		r.With(s.rateLimit(planLimiter)).Post("/oferta", s.postOferta)
	})
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "no_encontrado", "Esa ruta no existe.")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusMethodNotAllowed, "metodo_no_permitido", "Método no permitido.")
	})
	return &Server{Handler: r, s: s}
}

// healthz: el proceso está vivo.
func (s *server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// readyz: listo para recibir tráfico. Que el BCRA esté caído NO lo hace
// "no listo": seguimos sirviendo cache y planes. Se informa para observar.
func (s *server) readyz(w http.ResponseWriter, _ *http.Request) {
	body := map[string]string{"status": "ready"}
	if s.breakerState != nil {
		body["bcraCircuit"] = s.breakerState().String()
	}
	if !s.ready.Load() {
		body["status"] = "shutting_down"
		writeJSON(w, http.StatusServiceUnavailable, body)
		return
	}
	writeJSON(w, http.StatusOK, body)
}

// --- Respuestas ---

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Solo en presupuesto_insuficiente.
	PresupuestoMinimoCentavos *int64 `json:"presupuestoMinimoCentavos,omitempty"`
}

type errorBody struct {
	Error apiError `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, errorBody{Error: apiError{Code: code, Message: msg}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
