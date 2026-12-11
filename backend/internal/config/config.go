// Package config lee toda la configuración de variables de entorno.
package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env  string // "development" | "production"
	Port int

	BCRABaseURL         string
	BCRATimeout         time.Duration
	BreakerFailures     int
	BreakerOpenDuration time.Duration

	// HMACKey: secreto para hashear CUITs. Obligatorio en producción.
	HMACKey []byte
	// HMACKeyGenerated: true si se generó uno al azar (solo en desarrollo).
	HMACKeyGenerated bool

	CacheFreshTTL   time.Duration
	CacheRetention  time.Duration
	CacheMaxEntries int

	SituacionPerMin float64
	SituacionBurst  int
	PlanPerMin      float64
	PlanBurst       int

	TurnstileSecret string   // vacío = captcha desactivado
	ClientIPHeader  string   // ej. "Fly-Client-IP"; vacío = RemoteAddr
	AllowedOrigins  []string // CORS
	// MetricsToken protege /metrics (Bearer). En producción, sin token, /metrics no se expone.
	MetricsToken string

	LogLevel        string
	ShutdownDrain   time.Duration // tiempo con /readyz en 503 antes de cerrar
	ShutdownTimeout time.Duration
}

// Load lee la configuración. getenv suele ser os.Getenv; en tests, un map.
func Load(getenv func(string) string) (Config, error) {
	p := parser{getenv: getenv}
	c := Config{
		Env:  p.str("APP_ENV", "development"),
		Port: p.int("PORT", 8080),

		BCRABaseURL:         p.str("BCRA_BASE_URL", "https://api.bcra.gob.ar/centraldedeudores/v1.0"),
		BCRATimeout:         p.dur("BCRA_TIMEOUT", 3*time.Second),
		BreakerFailures:     p.int("BREAKER_FAILURES", 5),
		BreakerOpenDuration: p.dur("BREAKER_OPEN_DURATION", 30*time.Second),

		CacheFreshTTL:   p.dur("CACHE_FRESH_TTL", 24*time.Hour),
		CacheRetention:  p.dur("CACHE_RETENTION", 72*time.Hour),
		CacheMaxEntries: p.int("CACHE_MAX_ENTRIES", 10_000),

		SituacionPerMin: p.float("RATE_SITUACION_PER_MIN", 10),
		SituacionBurst:  p.int("RATE_SITUACION_BURST", 5),
		PlanPerMin:      p.float("RATE_PLAN_PER_MIN", 60),
		PlanBurst:       p.int("RATE_PLAN_BURST", 20),

		TurnstileSecret: p.str("TURNSTILE_SECRET", ""),
		ClientIPHeader:  p.str("CLIENT_IP_HEADER", ""),
		AllowedOrigins:  p.list("ALLOWED_ORIGINS", []string{"http://localhost:3000"}),
		MetricsToken:    p.str("METRICS_TOKEN", ""),

		LogLevel:        p.str("LOG_LEVEL", "info"),
		ShutdownDrain:   p.dur("SHUTDOWN_DRAIN", 0),
		ShutdownTimeout: p.dur("SHUTDOWN_TIMEOUT", 15*time.Second),
	}
	if c.Env != "development" && c.Env != "production" {
		p.errs = append(p.errs, fmt.Errorf("APP_ENV: %q no es development ni production", c.Env))
	}

	switch raw := getenv("CUIT_HMAC_KEY"); {
	case raw != "":
		key, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			p.errs = append(p.errs, errors.New("CUIT_HMAC_KEY: tiene que estar en base64 (openssl rand -base64 32)"))
		} else if len(key) < 32 {
			p.errs = append(p.errs, errors.New("CUIT_HMAC_KEY: tiene que tener al menos 32 bytes"))
		}
		c.HMACKey = key
	case c.Env == "production":
		p.errs = append(p.errs, errors.New("CUIT_HMAC_KEY: obligatoria en producción"))
	default:
		// En desarrollo alcanza con una clave por proceso: la cache vive en
		// memoria y se pierde al reiniciar igual.
		c.HMACKey = make([]byte, 32)
		_, _ = rand.Read(c.HMACKey)
		c.HMACKeyGenerated = true
	}
	if c.Env == "production" && slicesContains(c.AllowedOrigins, "*") {
		p.errs = append(p.errs, errors.New("ALLOWED_ORIGINS: no se permite * en producción"))
	}
	if c.MetricsToken != "" && len(c.MetricsToken) < 24 {
		p.errs = append(p.errs, errors.New("METRICS_TOKEN: tiene que tener al menos 24 caracteres (openssl rand -base64 32)"))
	}
	return c, errors.Join(p.errs...)
}

func (c Config) Addr() string { return ":" + strconv.Itoa(c.Port) }

// HideMetrics: en producción /metrics solo se expone si hay token. Así un
// deploy al que le falte la variable queda cerrado, no abierto.
func (c Config) HideMetrics() bool { return c.Env == "production" && c.MetricsToken == "" }

type parser struct {
	getenv func(string) string
	errs   []error
}

func (p *parser) str(k, def string) string {
	if v := strings.TrimSpace(p.getenv(k)); v != "" {
		return v
	}
	return def
}

func (p *parser) int(k string, def int) int {
	v := p.getenv(k)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		p.errs = append(p.errs, fmt.Errorf("%s: %q no es un entero válido", k, v))
		return def
	}
	return n
}

func (p *parser) float(k string, def float64) float64 {
	v := p.getenv(k)
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || f <= 0 {
		p.errs = append(p.errs, fmt.Errorf("%s: %q no es un número positivo", k, v))
		return def
	}
	return f
}

func (p *parser) dur(k string, def time.Duration) time.Duration {
	v := p.getenv(k)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		p.errs = append(p.errs, fmt.Errorf("%s: %q no es una duración válida (ej. 30s, 24h)", k, v))
		return def
	}
	return d
}

func (p *parser) list(k string, def []string) []string {
	v := p.getenv(k)
	if v == "" {
		return def
	}
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func slicesContains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
