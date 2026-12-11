// Comando api: el servidor HTTP de Mi Situación.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/bcra"
	"github.com/CabreraRod/borratusdeudas/backend/internal/cache"
	"github.com/CabreraRod/borratusdeudas/backend/internal/config"
	"github.com/CabreraRod/borratusdeudas/backend/internal/httpapi"
	"github.com/CabreraRod/borratusdeudas/backend/internal/metrics"
	"github.com/CabreraRod/borratusdeudas/backend/internal/privacy"
	"github.com/CabreraRod/borratusdeudas/backend/internal/situacion"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Getenv, nil); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run arma todo y sirve hasta que ctx se cancela. Si ready no es nil, recibe
// la dirección en la que quedó escuchando (para tests).
func run(ctx context.Context, getenv func(string) string, ready chan<- string) error {
	cfg, err := config.Load(getenv)
	if err != nil {
		return fmt.Errorf("configuración: %w", err)
	}
	logger := newLogger(cfg.LogLevel)
	if cfg.HMACKeyGenerated {
		logger.Warn("CUIT_HMAC_KEY no configurada: se generó una al azar (solo desarrollo)")
	}

	m := metrics.New()
	hasher, err := privacy.NewHasher(cfg.HMACKey)
	if err != nil {
		return err
	}
	fetcher, breaker := bcra.New(
		bcra.Config{BaseURL: cfg.BCRABaseURL, Timeout: cfg.BCRATimeout},
		bcra.RetryConfig{},
		bcra.BreakerConfig{
			FailureThreshold: cfg.BreakerFailures,
			OpenTimeout:      cfg.BreakerOpenDuration,
			OnStateChange: func(from, to bcra.State) {
				m.OnBreakerChange(from, to)
				logger.Warn("circuit breaker del BCRA", "from", from.String(), "to", to.String())
			},
		},
	)
	svc := situacion.New(fetcher, cache.NewMemory(cfg.CacheMaxEntries, nil), hasher,
		situacion.Config{FreshTTL: cfg.CacheFreshTTL, Retention: cfg.CacheRetention},
		situacion.WithObserver(m), situacion.WithLogger(logger))

	var captcha httpapi.CaptchaVerifier
	if cfg.TurnstileSecret != "" {
		captcha = &httpapi.Turnstile{Secret: cfg.TurnstileSecret}
	} else {
		logger.Warn("TURNSTILE_SECRET no configurado: captcha desactivado")
	}

	api := httpapi.NewServer(httpapi.Deps{
		Situacion:      svc,
		Metrics:        m,
		Logger:         logger,
		BreakerState:   breaker.State,
		SituacionLimit: httpapi.PerMinute(cfg.SituacionPerMin, cfg.SituacionBurst),
		PlanLimit:      httpapi.PerMinute(cfg.PlanPerMin, cfg.PlanBurst),
		Captcha:        captcha,
		ClientIP:       httpapi.ClientIP(cfg.ClientIPHeader),
		AllowedOrigins: cfg.AllowedOrigins,
		MetricsToken:   cfg.MetricsToken,
		HideMetrics:    cfg.HideMetrics(),
	})

	srv := &http.Server{
		Handler:           api,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// La consulta en frío puede tardar hasta FetchTimeout (10 s).
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  60 * time.Second,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", cfg.Addr())
	if err != nil {
		return err
	}
	logger.Info("escuchando", "addr", ln.Addr().String(), "env", cfg.Env)
	if ready != nil {
		ready <- ln.Addr().String()
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	// Apagado prolijo: primero /readyz pasa a 503 para que el balanceador
	// deje de mandar tráfico, después se terminan los requests en curso.
	logger.Info("apagando")
	api.SetReady(false)
	time.Sleep(cfg.ShutdownDrain)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("apagado completo")
	return nil
}

func newLogger(level string) *slog.Logger {
	var l slog.Level
	if err := l.UnmarshalText([]byte(level)); err != nil {
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}
