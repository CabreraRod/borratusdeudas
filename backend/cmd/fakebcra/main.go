// Comando fakebcra: imita la API de la Central de Deudores para load tests y
// pruebas de caos, sin cargar a la API real del BCRA.
//
//	go run ./cmd/fakebcra -latency 400ms -jitter 300ms -error-rate 0.05
//
// Responde a cualquier CUIT con los fixtures de -dir (por defecto la persona
// sintética en mora), con la latencia y la tasa de errores indicadas.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	addr := flag.String("addr", ":9090", "dirección donde escuchar")
	dir := flag.String("dir", "testdata/sintetico/persona_mora", "carpeta con Deudas.json, Historicas.json y ChequesRechazados.json")
	latency := flag.Duration("latency", 400*time.Millisecond, "latencia base por respuesta")
	jitter := flag.Duration("jitter", 300*time.Millisecond, "variación aleatoria que se suma a la latencia")
	errorRate := flag.Float64("error-rate", 0, "fracción de respuestas 503 (0 a 1)")
	flag.Parse()

	if err := run(*addr, *dir, *latency, *jitter, *errorRate); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(addr, dir string, latency, jitter time.Duration, errorRate float64) error {
	files := map[string][]byte{}
	for _, name := range []string{"Deudas", "Historicas", "ChequesRechazados"} {
		b, err := os.ReadFile(filepath.Join(dir, name+".json"))
		if err != nil {
			return err
		}
		files[name] = b
	}

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// /centraldedeudores/v1.0/Deudas/{cuit}, /Deudas/Historicas/{cuit}, /Deudas/ChequesRechazados/{cuit}
		_, rest, ok := strings.Cut(r.URL.Path, "/Deudas/")
		if !ok {
			http.NotFound(w, r)
			return
		}
		kind := "Deudas"
		if k, _, found := strings.Cut(rest, "/"); found {
			kind = k
		}
		body, ok := files[kind]
		if !ok {
			http.NotFound(w, r)
			return
		}

		d := latency
		if jitter > 0 {
			d += rand.N(jitter)
		}
		select {
		case <-time.After(d):
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if errorRate > 0 && rand.Float64() < errorRate {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":503,"errorMessages":["Servicio no disponible (simulado)."]}`))
			return
		}
		_, _ = w.Write(body)
	})

	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	slog.Info("BCRA falso escuchando", "addr", addr, "latency", latency, "jitter", jitter, "error_rate", errorRate)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
