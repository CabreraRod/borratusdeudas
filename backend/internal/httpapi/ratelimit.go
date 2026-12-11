package httpapi

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Limit configura un token bucket: Rate tokens por segundo, ráfaga Burst.
type Limit struct {
	Rate  rate.Limit
	Burst int
}

// PerMinute arma un Limit de n requests por minuto con ráfaga burst.
func PerMinute(n float64, burst int) Limit {
	return Limit{Rate: rate.Limit(n / 60), Burst: burst}
}

// ipLimiter es un token bucket por IP. Las IPs viven solo en memoria y se
// olvidan tras idleTTL sin actividad; no se loguean ni se exportan.
type ipLimiter struct {
	limit   Limit
	idleTTL time.Duration
	now     func() time.Time

	mu        sync.Mutex
	visitors  map[string]*visitor
	lastSweep time.Time
}

type visitor struct {
	lim  *rate.Limiter
	seen time.Time
}

func newIPLimiter(l Limit, now func() time.Time) *ipLimiter {
	if now == nil {
		now = time.Now
	}
	return &ipLimiter{limit: l, idleTTL: 10 * time.Minute, now: now, visitors: map[string]*visitor{}}
}

// allow consume un token. Si no hay, devuelve cuánto esperar.
func (l *ipLimiter) allow(ip string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	v, ok := l.visitors[ip]
	if !ok {
		v = &visitor{lim: rate.NewLimiter(l.limit.Rate, l.limit.Burst)}
		l.visitors[ip] = v
	}
	v.seen = now
	res := v.lim.ReserveN(now, 1)
	if !res.OK() {
		return false, time.Minute
	}
	if d := res.DelayFrom(now); d > 0 {
		res.CancelAt(now) // no consumimos el token: lo rechazamos
		return false, d
	}
	return true, 0
}

// sweep barre visitantes inactivos como mucho una vez por minuto (en vez de
// una goroutine de fondo, que complica el apagado y los tests).
func (l *ipLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < time.Minute {
		return
	}
	l.lastSweep = now
	for ip, v := range l.visitors {
		if now.Sub(v.seen) > l.idleTTL {
			delete(l.visitors, ip)
		}
	}
}

func (s *server) rateLimit(l *ipLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ok, wait := l.allow(s.clientIP(r))
			if !ok {
				s.metrics.RateLimitRejected.WithLabelValues(routePattern(r)).Inc()
				w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
				writeError(w, http.StatusTooManyRequests, "demasiadas_consultas",
					"Hiciste muchas consultas seguidas. Esperá un momento y probá de nuevo.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
