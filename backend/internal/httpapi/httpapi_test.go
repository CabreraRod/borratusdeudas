package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/bcra"
	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
	"github.com/CabreraRod/borratusdeudas/backend/internal/metrics"
	"github.com/CabreraRod/borratusdeudas/backend/internal/situacion"
)

const (
	testCUIT       = "20123456786"
	testCUITDashes = "20-12345678-6"
)

// fakeSituacion devuelve lo programado; también puede entrar en pánico.
type fakeSituacion struct {
	mu    sync.Mutex
	res   situacion.Result
	err   error
	panic bool
	calls int
}

func (f *fakeSituacion) Get(_ context.Context, _ cuit.CUIT) (situacion.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.panic {
		panic("boom " + testCUIT) // aun un panic con el CUIT no debe filtrarlo
	}
	return f.res, f.err
}

type env struct {
	srv  *Server
	sit  *fakeSituacion
	logs *bytes.Buffer
	m    *metrics.Metrics
	now  time.Time
}

func newEnv(t *testing.T, mutate func(*Deps)) *env {
	t.Helper()
	e := &env{sit: &fakeSituacion{res: sampleResult()}, logs: &bytes.Buffer{}, m: metrics.New(), now: time.Unix(1_800_000_000, 0)}
	d := Deps{
		Situacion:      e.sit,
		Metrics:        e.m,
		Logger:         slog.New(slog.NewJSONHandler(&lockedWriter{w: e.logs}, &slog.HandlerOptions{Level: slog.LevelDebug})),
		BreakerState:   func() bcra.State { return bcra.StateClosed },
		SituacionLimit: PerMinute(600, 100),
		PlanLimit:      PerMinute(600, 100),
		AllowedOrigins: []string{"https://misituacion.example"},
		Now:            func() time.Time { return e.now },
	}
	if mutate != nil {
		mutate(&d)
	}
	e.srv = NewServer(d)
	return e
}

type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

func (e *env) do(t *testing.T, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	req.RemoteAddr = "203.0.113.7:5555"
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("respuesta no es JSON (%d): %s", rec.Code, rec.Body)
	}
	return v
}

func sampleResult() situacion.Result {
	d := func(s string) *time.Time { t, _ := time.Parse(time.DateOnly, s); return &t }
	return situacion.Result{
		Informe: bcra.Informe{
			Periodo: bcra.Periodo{Year: 2026, Month: time.October},
			Deudas: []bcra.Deuda{
				{Entidad: "BANCO UNO", Situacion: bcra.Normal, Monto: 148_300_000, EnSituacion1Desde: d("2023-04-30")},
				{Entidad: "BANCO DOS", Situacion: bcra.RiesgoAlto, Monto: 231_000_000, DiasAtraso: 210,
					Indicadores: bcra.Indicadores{Refinanciaciones: true, ProcesoJudicial: true}},
			},
		},
		Historial: bcra.Historial{Periodos: []bcra.PeriodoHistorico{
			{Periodo: bcra.Periodo{Year: 2026, Month: time.September}},
			{Periodo: bcra.Periodo{Year: 2026, Month: time.October}, Entidades: []bcra.DeudaHistorica{
				{Entidad: "BANCO DOS", Situacion: bcra.RiesgoAlto, Monto: 100},
				{Entidad: "BANCO UNO", Situacion: bcra.Normal, Monto: 50},
			}},
		}},
		Cheques: bcra.Cheques{Rechazados: []bcra.ChequeRechazado{
			{Numero: 40021, Causal: "SIN FONDOS", FechaRechazo: *d("2026-03-14"), Monto: 25_000_000, EstadoMulta: "IMPAGA"},
		}},
		ChequesDisponibles: true,
		FetchedAt:          time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC),
	}
}

func TestSituacionOK(t *testing.T) {
	e := newEnv(t, nil)
	rec := e.do(t, http.MethodGet, "/api/v1/situacion/"+testCUITDashes, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	got := decode[situacionJSON](t, rec)

	if got.Resumen.TotalCentavos != 379_300_000 || got.Resumen.CantidadEntidades != 2 {
		t.Errorf("resumen = %+v", got.Resumen)
	}
	if got.Resumen.PeorSituacion.Codigo != 4 || got.Resumen.PeorSituacion.Etiqueta != "Riesgo alto" || got.Resumen.PeorSituacion.Severidad != "alto" {
		t.Errorf("peor situación = %+v", got.Resumen.PeorSituacion)
	}
	uno, dos := got.Entidades[0], got.Entidades[1]
	if uno.DiasAtraso != nil || uno.EnSituacion1Desde == nil || *uno.EnSituacion1Desde != "2023-04-30" || len(uno.Indicadores) != 0 {
		t.Errorf("entidad uno = %+v", uno)
	}
	if dos.DiasAtraso == nil || *dos.DiasAtraso != 210 || len(dos.Indicadores) != 2 || dos.Indicadores[0].Codigo != "refinanciada" {
		t.Errorf("entidad dos = %+v", dos)
	}
	if len(got.Historial) != 2 || got.Historial[0].PeorSituacion.Severidad != "sin_info" || got.Historial[1].TotalCentavos != 150 {
		t.Errorf("historial = %+v", got.Historial)
	}
	if len(got.Cheques) != 1 || got.Cheques[0].Pagado || got.Cheques[0].FechaRechazo != "2026-03-14" {
		t.Errorf("cheques = %+v", got.Cheques)
	}
	if got.Periodo != "2026-10" || got.Stale || !got.ChequesDisponibles || got.Fuente == "" {
		t.Errorf("cabecera = periodo %q stale %v", got.Periodo, got.Stale)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q", cc)
	}
}

func TestSituacionErrors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		err        error
		stale      bool
		wantStatus int
		wantCode   string
	}{
		{"dígito verificador", "/api/v1/situacion/20123456785", nil, false, 400, "cuit_invalido"},
		{"corto", "/api/v1/situacion/2012345678", nil, false, 400, "cuit_invalido"},
		{"letras", "/api/v1/situacion/2012345678A", nil, false, 400, "cuit_invalido"},
		{"BCRA rechaza", "/api/v1/situacion/" + testCUIT, &bcra.Error{Kind: bcra.KindBadRequest}, false, 400, "cuit_invalido"},
		{"BCRA caído sin cache", "/api/v1/situacion/" + testCUIT, &bcra.Error{Kind: bcra.KindUnavailable}, false, 503, "bcra_no_disponible"},
		{"circuito abierto", "/api/v1/situacion/" + testCUIT, &bcra.Error{Kind: bcra.KindCircuitOpen}, false, 503, "bcra_no_disponible"},
		{"BCRA caído con cache", "/api/v1/situacion/" + testCUIT, nil, true, 200, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t, nil)
			e.sit.err = tt.err
			e.sit.res.Stale = tt.stale
			rec := e.do(t, http.MethodGet, tt.path, "")
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.wantCode != "" {
				if got := decode[errorBody](t, rec); got.Error.Code != tt.wantCode || got.Error.Message == "" {
					t.Errorf("error = %+v", got.Error)
				}
			}
			if tt.wantStatus == 503 && rec.Header().Get("Retry-After") == "" {
				t.Error("503 sin Retry-After")
			}
			if tt.stale && !decode[situacionJSON](t, rec).Stale {
				t.Error("stale no llegó al JSON")
			}
		})
	}
}

const planBody = `{"presupuesto":"60000","deudas":[
 {"id":"tarjeta","saldo":"300000","pagoMinimo":"15000","tasa":"96","tipoTasa":"TNA"},
 {"id":"prestamo","saldo":"100000,00","pagoMinimo":"10000","tasa":"4","tipoTasa":"TEM"}]}`

func TestPlanOK(t *testing.T) {
	e := newEnv(t, nil)
	rec := e.do(t, http.MethodPost, "/api/v1/plan", planBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	got := decode[planResponse](t, rec)
	if got.BolaDeNieve == nil || got.AhorroInteresesCentavos == nil || *got.AhorroInteresesCentavos <= 0 {
		t.Fatalf("respuesta = %+v", got)
	}
	m1 := got.Avalancha.Cronograma[0].Pagos
	// TNA 96 % = 8 % mensual: interés del mes 1 sobre $300.000 = $24.000.
	if m1[0].ID != "tarjeta" || m1[0].InteresCentavos != 2_400_000 || m1[0].PagoCentavos != 5_000_000 {
		t.Errorf("mes 1 = %+v", m1[0])
	}
	if got.Avalancha.Meses != len(got.Avalancha.Cronograma) || got.Avalancha.Deudas[0].MesSaldada == 0 {
		t.Errorf("plan = meses %d", got.Avalancha.Meses)
	}
}

// La deuda que conviene atacar es la más cara, aunque otra se termine antes.
func TestPlanPriorityIsNotPayoffOrder(t *testing.T) {
	body := `{"presupuesto":"100000","deudas":[
	 {"id":"chica barata","saldo":"50000","pagoMinimo":"25000","tasa":"30","tipoTasa":"TNA"},
	 {"id":"grande cara","saldo":"900000","pagoMinimo":"30000","tasa":"110","tipoTasa":"TNA"}]}`
	got := decode[planResponse](t, newEnv(t, nil).do(t, http.MethodPost, "/api/v1/plan", body))
	d := got.Avalancha.Deudas
	if d[0].MesSaldada >= d[1].MesSaldada {
		t.Fatalf("el caso perdió sentido: %+v", d)
	}
	if p := got.Avalancha.Prioridad; len(p) != 2 || p[0] != "grande cara" {
		t.Errorf("prioridad avalancha = %v", p)
	}
	if p := got.BolaDeNieve.Prioridad; len(p) != 2 || p[0] != "chica barata" {
		t.Errorf("prioridad bola de nieve = %v", p)
	}
}

func TestOfertaOK(t *testing.T) {
	// 5 % mensual en 12 cuotas, y una quita en un pago más anticipo.
	body := `{"deuda":"100000","ofertas":[
	 {"cuotas":12,"valorCuota":"11282,54"},
	 {"anticipo":"10000","cuotas":1,"valorCuota":"50000"}]}`
	e := newEnv(t, nil)
	rec := e.do(t, http.MethodPost, "/api/v1/oferta", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	got := decode[ofertaResponse](t, rec)
	want := []ofertaJSON{
		{TotalCentavos: 13_539_048, DiferenciaCentavos: 3_539_048, CuotasCubrenDeuda: 9, TNA: 60, TEA: 79.59},
		{TotalCentavos: 6_000_000, DiferenciaCentavos: -4_000_000},
	}
	if len(got.Ofertas) != 2 || got.Ofertas[0] != want[0] || got.Ofertas[1] != want[1] {
		t.Errorf("ofertas = %+v, want %+v", got.Ofertas, want)
	}
	if m := e.do(t, http.MethodGet, "/metrics", "").Body.String(); !strings.Contains(m, `ofertas_total{result="ok"} 1`) {
		t.Error("falta ofertas_total en /metrics")
	}
}

func TestOfertaErrors(t *testing.T) {
	tests := []struct{ name, body, wantCode, wantMsg string }{
		{"JSON roto", `{"deuda":`, "pedido_invalido", ""},
		{"campo desconocido", `{"deuda":"1","x":1}`, "pedido_invalido", ""},
		{"dos objetos", `{"deuda":"1"}{}`, "pedido_invalido", ""},
		{"sin ofertas", `{"deuda":"1","ofertas":[]}`, "dato_invalido", "entre 1 y 3"},
		{"deuda mal escrita", `{"deuda":"150.000","ofertas":[{"cuotas":1,"valorCuota":"1"}]}`, "dato_invalido", "separador de miles"},
		{"cuota mal escrita", `{"deuda":"150","ofertas":[{"cuotas":1,"valorCuota":"x"}]}`, "dato_invalido", "Oferta 1: valor de la cuota"},
		{"sin cuotas", `{"deuda":"150","ofertas":[{"cuotas":0,"valorCuota":"10"}]}`, "dato_invalido", "Oferta 1: las cuotas"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newEnv(t, nil).do(t, http.MethodPost, "/api/v1/oferta", tt.body)
			got := decode[errorBody](t, rec)
			if rec.Code != http.StatusBadRequest || got.Error.Code != tt.wantCode || !strings.Contains(got.Error.Message, tt.wantMsg) {
				t.Errorf("%d %+v", rec.Code, got.Error)
			}
			if strings.Contains(got.Error.Message, "planner") {
				t.Errorf("mensaje interno a la vista: %q", got.Error.Message)
			}
		})
	}
}

func TestPlanErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
		wantMin    bool
	}{
		{"JSON roto", `{"presupuesto":`, 400, "pedido_invalido", false},
		{"campo desconocido", `{"presupuesto":"1","deudas":[],"x":1}`, 400, "pedido_invalido", false},
		{"dos objetos", `{"presupuesto":"1"}{}`, 400, "pedido_invalido", false},
		{"separador de miles", `{"presupuesto":"150.000","deudas":[{"id":"a","saldo":"1","tasa":"1","tipoTasa":"TNA"}]}`, 400, "dato_invalido", false},
		{"tipo de tasa", `{"presupuesto":"100","deudas":[{"id":"a","saldo":"1","tasa":"1","tipoTasa":"XYZ"}]}`, 400, "dato_invalido", false},
		{"tasa no numérica", `{"presupuesto":"100","deudas":[{"id":"a","saldo":"1","tasa":"mucha","tipoTasa":"TNA"}]}`, 400, "dato_invalido", false},
		{"sin deudas", `{"presupuesto":"100","deudas":[]}`, 400, "dato_invalido", false},
		{"no alcanza para mínimos", `{"presupuesto":"100","deudas":[{"id":"a","saldo":"1000","pagoMinimo":"200","tasa":"0","tipoTasa":"TNA"}]}`, 422, "presupuesto_insuficiente", true},
		{"el interés se come todo", `{"presupuesto":"100","deudas":[{"id":"a","saldo":"100000","tasa":"10","tipoTasa":"TEM"}]}`, 422, "presupuesto_insuficiente", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t, nil)
			rec := e.do(t, http.MethodPost, "/api/v1/plan", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body)
			}
			got := decode[errorBody](t, rec)
			if got.Error.Code != tt.wantCode {
				t.Errorf("code = %q, want %q (%s)", got.Error.Code, tt.wantCode, got.Error.Message)
			}
			if tt.wantMin && (got.Error.PresupuestoMinimoCentavos == nil || !strings.Contains(got.Error.Message, "al menos $")) {
				t.Errorf("falta el presupuesto mínimo: %+v", got.Error)
			}
		})
	}
}

func TestPlanSnowballFailsAvalancheWorks(t *testing.T) {
	// Avalancha ataca la deuda cara; bola de nieve paga primero la chica
	// sin interés y deja crecer la cara hasta que el interés se come todo.
	body := `{"presupuesto":"10400","deudas":[
	 {"id":"cara","saldo":"100000","tasa":"10","tipoTasa":"TEM"},
	 {"id":"chica","saldo":"5000","tasa":"0","tipoTasa":"TEM"}]}`
	e := newEnv(t, nil)
	rec := e.do(t, http.MethodPost, "/api/v1/plan", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	got := decode[planResponse](t, rec)
	if got.BolaDeNieve != nil || got.BolaDeNieveError == "" || got.AhorroInteresesCentavos != nil {
		t.Fatalf("esperaba bola de nieve nula con explicación: %+v", got)
	}
}

func TestRateLimit(t *testing.T) {
	e := newEnv(t, func(d *Deps) {
		d.SituacionLimit = PerMinute(6, 2) // 1 cada 10 s, ráfaga 2
		d.ClientIP = ClientIP("Fly-Client-IP")
	})
	get := func(ip string) *httptest.ResponseRecorder {
		return e.do(t, http.MethodGet, "/api/v1/situacion/"+testCUIT, "", "Fly-Client-IP", ip)
	}
	for i := range 2 {
		if rec := get("1.1.1.1"); rec.Code != 200 {
			t.Fatalf("request %d de la ráfaga: %d", i+1, rec.Code)
		}
	}
	rec := get("1.1.1.1")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "10" {
		t.Fatalf("tercera: status %d Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	if get("2.2.2.2").Code != 200 {
		t.Fatal("otra IP no debería estar limitada")
	}
	e.now = e.now.Add(10 * time.Second)
	if get("1.1.1.1").Code != 200 {
		t.Fatal("pasados 10 s debería haber un token nuevo")
	}
	if e.sit.calls != 4 {
		t.Errorf("el servicio recibió %d llamadas, want 4 (los rechazados no llegan)", e.sit.calls)
	}
	// El plan tiene su propio límite.
	if rec := e.do(t, http.MethodPost, "/api/v1/plan", planBody, "Fly-Client-IP", "1.1.1.1"); rec.Code != 200 {
		t.Fatalf("plan limitado por el límite de situación: %d", rec.Code)
	}
}

type fakeCaptcha struct {
	ok  bool
	err error
}

func (f fakeCaptcha) Verify(context.Context, string, string) (bool, error) { return f.ok, f.err }

func TestCaptcha(t *testing.T) {
	tests := []struct {
		name       string
		verifier   fakeCaptcha
		token      string
		wantStatus int
	}{
		{"sin token", fakeCaptcha{ok: true}, "", 403},
		{"token inválido", fakeCaptcha{ok: false}, "x", 403},
		{"token válido", fakeCaptcha{ok: true}, "x", 200},
		{"Cloudflare caído: deja pasar", fakeCaptcha{err: errors.New("timeout")}, "x", 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t, func(d *Deps) { d.Captcha = tt.verifier })
			rec := e.do(t, http.MethodGet, "/api/v1/situacion/"+testCUIT, "", turnstileHeader, tt.token)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
	// El plan no usa captcha.
	e := newEnv(t, func(d *Deps) { d.Captcha = fakeCaptcha{} })
	if rec := e.do(t, http.MethodPost, "/api/v1/plan", planBody); rec.Code != 200 {
		t.Errorf("plan con captcha: %d", rec.Code)
	}
}

func TestTurnstileClient(t *testing.T) {
	var gotForm string
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotForm = r.Form.Encode()
		_, _ = w.Write([]byte(`{"success":` + map[bool]string{true: "true", false: "false"}[r.Form.Get("response") == "bueno"] + `}`))
	}))
	defer cf.Close()
	ts := &Turnstile{Secret: "s3cr3t", Endpoint: cf.URL}
	if ok, err := ts.Verify(context.Background(), "bueno", "1.2.3.4"); !ok || err != nil {
		t.Fatalf("bueno: %v %v", ok, err)
	}
	if !strings.Contains(gotForm, "secret=s3cr3t") || !strings.Contains(gotForm, "remoteip=1.2.3.4") {
		t.Errorf("form = %s", gotForm)
	}
	if ok, _ := ts.Verify(context.Background(), "malo", ""); ok {
		t.Fatal("malo debería fallar")
	}
	cf.Close()
	if _, err := ts.Verify(context.Background(), "bueno", ""); err == nil {
		t.Fatal("con Cloudflare caído debería devolver error")
	}
}

func TestCORS(t *testing.T) {
	e := newEnv(t, nil)
	rec := e.do(t, http.MethodOptions, "/api/v1/plan", "",
		"Origin", "https://misituacion.example", "Access-Control-Request-Method", "POST")
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "https://misituacion.example" {
		t.Fatalf("preflight: %d %v", rec.Code, rec.Header())
	}
	rec = e.do(t, http.MethodGet, "/api/v1/situacion/"+testCUIT, "", "Origin", "https://malicioso.example")
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("origen no permitido recibió CORS")
	}
}

func TestHealthAndReady(t *testing.T) {
	e := newEnv(t, nil)
	if rec := e.do(t, http.MethodGet, "/healthz", ""); rec.Code != 200 {
		t.Fatalf("healthz %d", rec.Code)
	}
	rec := e.do(t, http.MethodGet, "/readyz", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"bcraCircuit":"closed"`) {
		t.Fatalf("readyz %d %s", rec.Code, rec.Body)
	}
	e.srv.SetReady(false)
	if rec := e.do(t, http.MethodGet, "/readyz", ""); rec.Code != 503 {
		t.Fatalf("readyz apagando: %d", rec.Code)
	}
	if rec := e.do(t, http.MethodGet, "/nada", ""); rec.Code != 404 || decode[errorBody](t, rec).Error.Code != "no_encontrado" {
		t.Fatalf("404: %d %s", rec.Code, rec.Body)
	}
}

func TestPanicIsRecovered(t *testing.T) {
	e := newEnv(t, nil)
	e.sit.panic = true
	rec := e.do(t, http.MethodGet, "/api/v1/situacion/"+testCUIT, "")
	if rec.Code != 500 || decode[errorBody](t, rec).Error.Code != "error_interno" {
		t.Fatalf("panic: %d %s", rec.Code, rec.Body)
	}
}

func TestMetricsExposed(t *testing.T) {
	e := newEnv(t, nil)
	e.do(t, http.MethodGet, "/api/v1/situacion/"+testCUIT, "")
	e.do(t, http.MethodPost, "/api/v1/plan", planBody)
	body := e.do(t, http.MethodGet, "/metrics", "").Body.String()
	for _, want := range []string{
		`http_request_duration_seconds_count{method="GET",route="/api/v1/situacion/{cuit}",status="200"} 1`,
		`consultas_total{result="ok"} 1`,
		`planes_total{result="ok"} 1`,
		`bcra_circuit_state 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics no tiene %q", want)
		}
	}
}

func TestMetricsToken(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.MetricsToken = "s3creto-largo" })
	cases := []struct {
		name   string
		header []string
		want   int
	}{
		{"sin token", nil, http.StatusUnauthorized},
		{"token incorrecto", []string{"Authorization", "Bearer otro"}, http.StatusUnauthorized},
		{"esquema incorrecto", []string{"Authorization", "Basic s3creto-largo"}, http.StatusUnauthorized},
		{"token correcto", []string{"Authorization", "Bearer s3creto-largo"}, http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := e.do(t, http.MethodGet, "/metrics", "", c.header...)
			if rec.Code != c.want {
				t.Fatalf("got %d, want %d", rec.Code, c.want)
			}
			if c.want == http.StatusUnauthorized {
				if strings.Contains(rec.Body.String(), "consultas_total") {
					t.Fatal("filtró métricas sin autorización")
				}
				if rec.Header().Get("WWW-Authenticate") == "" {
					t.Fatal("falta WWW-Authenticate")
				}
			}
		})
	}
}

func TestMetricsHidden(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.HideMetrics = true })
	if rec := e.do(t, http.MethodGet, "/metrics", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", rec.Code)
	}
}

// Requisito del SPEC: ningún CUIL en claro en los logs (ni en /metrics).
// Recorre todos los caminos que loguean: OK, inválido, BCRA caído, stale,
// rate limit, captcha, panic.
func TestNoCUITInLogsOrMetrics(t *testing.T) {
	e := newEnv(t, func(d *Deps) {
		d.SituacionLimit = PerMinute(6, 4)
		d.Captcha = fakeCaptcha{err: errors.New("cf caído")}
	})
	paths := []string{"/api/v1/situacion/" + testCUIT, "/api/v1/situacion/" + testCUITDashes, "/api/v1/situacion/20123456785"}
	h := []string{turnstileHeader, "tok"}

	for _, p := range paths {
		e.do(t, http.MethodGet, p, "", h...)
	}
	e.sit.err = &bcra.Error{Op: "Deudas", Kind: bcra.KindUnavailable, Err: errors.New("dial tcp: timeout")}
	if rec := e.do(t, http.MethodGet, paths[0], "", h...); rec.Code != 503 {
		t.Fatalf("esperaba 503, dio %d", rec.Code)
	}
	if rec := e.do(t, http.MethodGet, paths[0], "", h...); rec.Code != 429 {
		t.Fatalf("esperaba 429, dio %d", rec.Code)
	}
	e.now = e.now.Add(time.Hour)
	e.sit.err, e.sit.panic = nil, true
	e.do(t, http.MethodGet, paths[0], "", h...) // panic
	e.sit.panic = false

	logs := e.logs.String()
	metricsOut := e.do(t, http.MethodGet, "/metrics", "").Body.String()
	for _, want := range []string{`"route":"/api/v1/situacion/{cuit}"`, `"status":503`, `"status":429`, `"panic_type":"string"`, "consulta sin respuesta del BCRA"} {
		if !strings.Contains(logs, want) {
			t.Fatalf("los logs no cubren %s:\n%s", want, logs)
		}
	}
	if !strings.Contains(logs, `"route":"/api/v1/situacion/{cuit}"`) {
		t.Fatalf("los logs no registraron requests:\n%s", logs)
	}
	for _, leak := range []string{testCUIT, testCUITDashes, "12345678", "20123456785"} {
		if strings.Contains(logs, leak) {
			t.Errorf("los logs contienen %q:\n%s", leak, logs)
		}
		if strings.Contains(metricsOut, leak) {
			t.Errorf("/metrics contiene %q", leak)
		}
	}
	if strings.Contains(logs, "203.0.113.7") {
		t.Error("los logs contienen la IP del cliente")
	}
}
