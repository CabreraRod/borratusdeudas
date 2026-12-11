package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Arranca el servidor completo contra un BCRA falso, hace una consulta y
// verifica el apagado prolijo.
func TestRunEndToEnd(t *testing.T) {
	fakeBCRA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":200,"results":{"identificacion":20123456786,"denominacion":"X","periodos":[{"periodo":"202610","entidades":[{"entidad":"BANCO","situacion":1,"fechaSit1":null,"monto":10.0,"diasAtrasoPago":0,"refinanciaciones":false,"recategorizacionOblig":false,"situacionJuridica":false,"irrecDisposicionTecnica":false,"enRevision":false,"procesoJud":false}]}],"causales":[]}}`))
	}))
	defer fakeBCRA.Close()

	env := map[string]string{"PORT": "0", "BCRA_BASE_URL": fakeBCRA.URL, "LOG_LEVEL": "error"}
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan string, 1)
	done := make(chan error, 1)
	go func() { done <- run(ctx, func(k string) string { return env[k] }, ready) }()

	var addr string
	select {
	case addr = <-ready:
	case err := <-done:
		t.Fatalf("run terminó antes de arrancar: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("el servidor no arrancó")
	}

	resp, err := http.Get("http://" + addr + "/api/v1/situacion/20-12345678-6")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("apagado: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("el apagado no terminó")
	}
}

func TestRunRejectsBadConfig(t *testing.T) {
	err := run(context.Background(), func(k string) string {
		return map[string]string{"APP_ENV": "production"}[k]
	}, nil)
	if err == nil {
		t.Fatal("producción sin CUIT_HMAC_KEY debería fallar al arrancar")
	}
}
