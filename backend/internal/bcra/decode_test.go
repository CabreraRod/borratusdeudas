package bcra

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

// Todas las carpetas de testdata se decodifican sin error y cumplen los
// invariantes del dominio.
func TestDecodeAllFixtures(t *testing.T) {
	dirs := []struct {
		dir         string
		entidades   int  // entidades en Deudas
		cheques     int  // cheques rechazados (0 si el BCRA dio 404)
		historiales bool // se espera historial de 24 meses
	}{
		{"orgs/ypf", 30, 0, true},
		{"orgs/metalfor", 19, 1208, true},
		{"orgs/garbarino", 5, 10, true},
		{"orgs/vicentin", 6, 0, true},
		{"orgs/aerolineas", 5, 0, true},
		{"orgs/mercadolibre", 18, 0, true},
		{"orgs/telecom", 15, 1, true},
		{"orgs/correo", 4, 0, true},
		{"sintetico/persona_mora", 5, 2, true},
		{"personas/al_dia", 1, 0, true},
	}
	ctx := context.Background()
	for _, d := range dirs {
		t.Run(d.dir, func(t *testing.T) {
			c := newFake(t, serveFixtureDir(t, d.dir)).client(time.Second)
			id := mustCUIT(t, cuitYPF) // el fake ignora el id

			inf, err := c.Deudas(ctx, id)
			if err != nil {
				t.Fatalf("Deudas: %v", err)
			}
			if got := len(inf.Deudas); got != d.entidades {
				t.Errorf("entidades = %d, want %d", got, d.entidades)
			}
			if inf.Periodo.IsZero() {
				t.Error("periodo vacío")
			}
			for _, e := range inf.Deudas {
				if e.Monto < 0 || !e.Situacion.Known() || e.Situacion == SinInformacion || e.Entidad == "" {
					t.Errorf("deuda inválida: %+v", e)
				}
				if e.EnSituacion1Desde != nil && e.Situacion != Normal {
					t.Errorf("%s: fechaSit1 con situación %d", e.Entidad, e.Situacion)
				}
			}

			h, err := c.Historicas(ctx, id)
			if err != nil {
				t.Fatalf("Historicas: %v", err)
			}
			if d.historiales && len(h.Periodos) != 24 {
				t.Errorf("historial: %d períodos, want 24", len(h.Periodos))
			}
			for i := 1; i < len(h.Periodos); i++ {
				if !h.Periodos[i-1].Periodo.Before(h.Periodos[i].Periodo) {
					t.Fatalf("historial no ordenado: %s antes de %s", h.Periodos[i-1].Periodo, h.Periodos[i].Periodo)
				}
			}
			for _, p := range h.Periodos {
				for _, e := range p.Entidades {
					if e.Situacion == SinInformacion {
						t.Errorf("%s: no se filtró situación 0 de %s", p.Periodo, e.Entidad)
					}
				}
			}

			ch, err := c.Cheques(ctx, id)
			if err != nil {
				t.Fatalf("Cheques: %v", err)
			}
			if got := len(ch.Rechazados); got != d.cheques {
				t.Errorf("cheques = %d, want %d", got, d.cheques)
			}
			for _, x := range ch.Rechazados {
				if x.Monto <= 0 || x.FechaRechazo.IsZero() || x.Causal == "" {
					t.Errorf("cheque inválido: %+v", x)
				}
			}
		})
	}
}

// Valores puntuales contra los JSON reales, para fijar las unidades.
func TestDecodeKnownValues(t *testing.T) {
	ctx := context.Background()
	id := mustCUIT(t, cuitMetalfor)

	t.Run("deudas en miles de pesos", func(t *testing.T) {
		c := newFake(t, serveFixtureDir(t, "orgs/ypf")).client(time.Second)
		inf, err := c.Deudas(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		// "BANCO DE LA PROVINCIA DE BUENOS AIRES", "monto":30764696.0 (miles)
		first := inf.Deudas[0]
		if first.Entidad != "BANCO DE LA PROVINCIA DE BUENOS AIRES" {
			t.Fatalf("primera entidad = %q", first.Entidad)
		}
		if want := money.Cents(30_764_696 * 1000 * 100); first.Monto != want {
			t.Errorf("monto = %d, want %d", first.Monto, want)
		}
		if inf.Periodo != (Periodo{2026, time.October}) {
			t.Errorf("periodo = %v", inf.Periodo)
		}
	})

	t.Run("cheques en pesos con centavos", func(t *testing.T) {
		c := newFake(t, serveFixtureDir(t, "orgs/garbarino")).client(time.Second)
		ch, err := c.Cheques(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		// nroCheque 131360, "monto":716647.5 (pesos)
		var found bool
		for _, x := range ch.Rechazados {
			if x.Numero == 131360 {
				found = true
				if x.Monto != 71_664_750 {
					t.Errorf("monto = %d, want 71664750", x.Monto)
				}
				if x.FechaPagoMulta == nil || x.EstadoMulta != "" || x.FechaPago != nil {
					t.Errorf("multa paga mal mapeada: %+v", x)
				}
			}
		}
		if !found {
			t.Fatal("no está el cheque 131360")
		}
	})

	t.Run("concurso: indicadores y atraso", func(t *testing.T) {
		c := newFake(t, serveFixtureDir(t, "orgs/metalfor")).client(time.Second)
		inf, err := c.Deudas(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		var maxDias int
		var juridica bool
		for _, e := range inf.Deudas {
			maxDias = max(maxDias, e.DiasAtraso)
			juridica = juridica || e.Indicadores.SituacionJuridica
		}
		if maxDias != 369 || !juridica {
			t.Errorf("maxDias=%d juridica=%v, want 369 true", maxDias, juridica)
		}
	})

	t.Run("persona real: meses sin información en el medio", func(t *testing.T) {
		c := newFake(t, serveFixtureDir(t, "personas/al_dia")).client(time.Second)
		inf, err := c.Deudas(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		d := inf.Deudas[0]
		if d.Monto != 148_300_000 || d.Situacion != Normal || d.EnSituacion1Desde == nil ||
			d.EnSituacion1Desde.Format("2006-01-02") != "2023-04-30" {
			t.Errorf("deuda = %+v", d)
		}
		h, err := c.Historicas(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		var huecos []string
		for _, p := range h.Periodos {
			if p.PeorSituacion() == SinInformacion {
				huecos = append(huecos, p.Periodo.String())
			}
		}
		if got := strings.Join(huecos, ","); got != "2026-03,2026-04,2026-06" {
			t.Errorf("meses sin información = %s, want 2026-03,2026-04,2026-06", got)
		}
	})

	t.Run("persona: peor situación por mes", func(t *testing.T) {
		c := newFake(t, serveFixtureDir(t, "sintetico/persona_mora")).client(time.Second)
		h, err := c.Historicas(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		last := h.Periodos[len(h.Periodos)-1]
		if last.Periodo != (Periodo{2026, time.October}) || last.PeorSituacion() != RiesgoAlto {
			t.Errorf("último mes %s peor=%d, want 2026-10 4", last.Periodo, last.PeorSituacion())
		}
		if first := h.Periodos[0]; first.PeorSituacion() != Normal {
			t.Errorf("primer mes peor=%d, want 1", first.PeorSituacion())
		}
	})
}

func TestNotFoundIsEmptyResult(t *testing.T) {
	f := newFake(t, func(w http.ResponseWriter, _ *http.Request, _ string, _ int) {
		writeFixture(t, w, "errors/404_sin_datos.json")
	})
	c := f.client(time.Second)
	id := mustCUIT(t, cuitPersona)
	inf, err := c.Deudas(context.Background(), id)
	if err != nil || len(inf.Deudas) != 0 {
		t.Fatalf("Deudas = %+v, %v; want vacío sin error", inf, err)
	}
	ch, err := c.Cheques(context.Background(), id)
	if err != nil || len(ch.Rechazados) != 0 {
		t.Fatalf("Cheques = %+v, %v; want vacío sin error", ch, err)
	}
}

func TestInvalidPayloads(t *testing.T) {
	tests := []struct {
		name string
		body string
		want error
	}{
		{"monto con decimales sub-centavo", `{"status":200,"results":{"periodos":[{"periodo":"202610","entidades":[{"entidad":"X","situacion":1,"monto":1.000001}]}]}}`, ErrInvalidResponse},
		{"monto negativo", `{"status":200,"results":{"periodos":[{"periodo":"202610","entidades":[{"entidad":"X","situacion":1,"monto":-5.0}]}]}}`, ErrInvalidResponse},
		{"periodo roto", `{"status":200,"results":{"periodos":[{"periodo":"2026-10","entidades":[]}]}}`, ErrInvalidResponse},
		{"fecha rota", `{"status":200,"results":{"periodos":[{"periodo":"202610","entidades":[{"entidad":"X","situacion":1,"monto":1.0,"fechaSit1":"30/05/2024"}]}]}}`, ErrInvalidResponse},
		{"tipo distinto", `{"status":200,"results":{"periodos":"nope"}}`, ErrInvalidResponse},
		{"results null", `{"status":200,"results":null}`, ErrInvalidResponse},
		{"status del body distinto", `{"status":500,"results":{}}`, ErrInvalidResponse},
		{"HTML de Cloudflare", `<html><body>Just a moment...</body></html>`, ErrUnavailable},
		{"JSON cortado", `{"status":200,"results":{"perio`, ErrUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFake(t, func(w http.ResponseWriter, _ *http.Request, _ string, _ int) {
				writeStatus(w, http.StatusOK, tt.body)
			}).client(time.Second)
			_, err := c.Deudas(context.Background(), mustCUIT(t, cuitPersona))
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestUnknownSituacionIsKept(t *testing.T) {
	c := newFake(t, func(w http.ResponseWriter, _ *http.Request, _ string, _ int) {
		writeStatus(w, http.StatusOK, `{"status":200,"results":{"periodos":[{"periodo":"202610","entidades":[{"entidad":"X","situacion":9,"monto":1.0}]}]}}`)
	}).client(time.Second)
	inf, err := c.Deudas(context.Background(), mustCUIT(t, cuitPersona))
	if err != nil {
		t.Fatal(err)
	}
	if s := inf.Deudas[0].Situacion; s.Known() || s.Label() != "Situación desconocida" {
		t.Errorf("situación 9: Known=%v Label=%q", s.Known(), s.Label())
	}
}
