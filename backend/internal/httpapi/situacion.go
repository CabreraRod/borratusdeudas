package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/CabreraRod/borratusdeudas/backend/internal/bcra"
	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
	"github.com/CabreraRod/borratusdeudas/backend/internal/situacion"
)

// SituacionGetter es lo que el handler necesita del servicio.
type SituacionGetter interface {
	Get(ctx context.Context, id cuit.CUIT) (situacion.Result, error)
}

// --- Forma del JSON de respuesta ---
// Los montos van en centavos (enteros). El frontend los formatea.

type situacionJSON struct {
	Resumen            resumenJSON   `json:"resumen"`
	Periodo            string        `json:"periodo,omitempty"` // "2026-10"
	Entidades          []entidadJSON `json:"entidades"`
	Historial          []mesJSON     `json:"historial"`
	Cheques            []chequeJSON  `json:"cheques"`
	ChequesDisponibles bool          `json:"chequesDisponibles"`
	Stale              bool          `json:"stale"`
	FetchedAt          time.Time     `json:"fetchedAt"`
	Fuente             string        `json:"fuente"`
}

type resumenJSON struct {
	TotalCentavos     money.Cents   `json:"totalCentavos"`
	CantidadEntidades int           `json:"cantidadEntidades"`
	PeorSituacion     situacionInfo `json:"peorSituacion"`
}

type situacionInfo struct {
	Codigo    int    `json:"codigo"`
	Etiqueta  string `json:"etiqueta"`  // "Al día", "Atraso leve"...
	Severidad string `json:"severidad"` // el frontend lo mapea a un color
}

type entidadJSON struct {
	Nombre            string          `json:"nombre"`
	Situacion         situacionInfo   `json:"situacion"`
	MontoCentavos     money.Cents     `json:"montoCentavos"`
	DiasAtraso        *int            `json:"diasAtraso"` // null = el BCRA informa "no aplica"
	EnSituacion1Desde *string         `json:"enSituacion1Desde"`
	Indicadores       []indicadorJSON `json:"indicadores"`
}

type indicadorJSON struct {
	Codigo      string `json:"codigo"`
	Explicacion string `json:"explicacion"`
}

type mesJSON struct {
	Periodo       string        `json:"periodo"`
	PeorSituacion situacionInfo `json:"peorSituacion"`
	TotalCentavos money.Cents   `json:"totalCentavos"`
}

type chequeJSON struct {
	Numero        int64       `json:"numero"`
	Causal        string      `json:"causal"`
	FechaRechazo  string      `json:"fechaRechazo"`
	MontoCentavos money.Cents `json:"montoCentavos"`
	Pagado        bool        `json:"pagado"`
	FechaPago     *string     `json:"fechaPago"`
	MultaPagada   bool        `json:"multaPagada"`
	EstadoMulta   string      `json:"estadoMulta,omitempty"`
}

const fuenteBCRA = "Central de Deudores del BCRA. Datos públicos; no es asesoramiento legal ni financiero."

func info(s bcra.Situacion) situacionInfo {
	sev := map[bcra.Situacion]string{
		bcra.SinInformacion:                     "sin_info",
		bcra.Normal:                             "ok",
		bcra.RiesgoBajo:                         "leve",
		bcra.RiesgoMedio:                        "problemas",
		bcra.RiesgoAlto:                         "alto",
		bcra.Irrecuperable:                      "irrecuperable",
		bcra.IrrecuperablePorDisposicionTecnica: "irrecuperable",
	}[s]
	if sev == "" {
		sev = "desconocida"
	}
	return situacionInfo{Codigo: int(s), Etiqueta: s.Label(), Severidad: sev}
}

// Explicaciones de una línea de cada indicador.
//
// PENDIENTE (SPEC): validar estos textos contra las fuentes oficiales del
// BCRA antes de publicar. Están escritos a partir del manual de la API y del
// TO "Régimen Informativo Contable Mensual - Deudores del Sistema Financiero".
func indicadores(i bcra.Indicadores) []indicadorJSON {
	out := []indicadorJSON{}
	add := func(on bool, code, text string) {
		if on {
			out = append(out, indicadorJSON{Codigo: code, Explicacion: text})
		}
	}
	add(i.Refinanciaciones, "refinanciada",
		"Esta deuda fue refinanciada: se cambiaron sus condiciones de pago.")
	add(i.RecategorizacionObligatoria, "recategorizacion_obligatoria",
		"La entidad tuvo que ajustar tu clasificación a la que te dan otras entidades.")
	add(i.SituacionJuridica, "situacion_juridica",
		"Hay un trámite judicial, concurso o quiebra relacionado con esta deuda.")
	add(i.IrrecuperablePorDisposicionTecnica, "irrecuperable_disposicion_tecnica",
		"Se clasificó como irrecuperable por una disposición técnica del BCRA.")
	add(i.EnRevision, "en_revision",
		"Este dato está en revisión (Ley de Protección de Datos Personales).")
	add(i.ProcesoJudicial, "proceso_judicial",
		"Este dato está siendo discutido en la Justicia (Ley de Protección de Datos Personales).")
	return out
}

func dateString(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.DateOnly)
	return &s
}

func buildSituacion(res situacion.Result) situacionJSON {
	out := situacionJSON{
		Entidades:          make([]entidadJSON, 0, len(res.Informe.Deudas)),
		Historial:          make([]mesJSON, 0, len(res.Historial.Periodos)),
		Cheques:            make([]chequeJSON, 0, len(res.Cheques.Rechazados)),
		ChequesDisponibles: res.ChequesDisponibles,
		Stale:              res.Stale,
		FetchedAt:          res.FetchedAt.UTC(),
		Fuente:             fuenteBCRA,
	}
	if !res.Informe.Periodo.IsZero() {
		out.Periodo = res.Informe.Periodo.String()
	}
	worst := bcra.SinInformacion
	for _, d := range res.Informe.Deudas {
		var dias *int
		if d.DiasAtraso > 0 {
			dias = &d.DiasAtraso
		}
		out.Entidades = append(out.Entidades, entidadJSON{
			Nombre:            d.Entidad,
			Situacion:         info(d.Situacion),
			MontoCentavos:     d.Monto,
			DiasAtraso:        dias,
			EnSituacion1Desde: dateString(d.EnSituacion1Desde),
			Indicadores:       indicadores(d.Indicadores),
		})
		out.Resumen.TotalCentavos += d.Monto
		if d.Situacion.Known() {
			worst = max(worst, d.Situacion)
		}
	}
	out.Resumen.CantidadEntidades = len(res.Informe.Deudas)
	out.Resumen.PeorSituacion = info(worst)

	for _, p := range res.Historial.Periodos {
		var total money.Cents
		for _, e := range p.Entidades {
			total += e.Monto
		}
		out.Historial = append(out.Historial, mesJSON{
			Periodo:       p.Periodo.String(),
			PeorSituacion: info(p.PeorSituacion()),
			TotalCentavos: total,
		})
	}
	for _, c := range res.Cheques.Rechazados {
		out.Cheques = append(out.Cheques, chequeJSON{
			Numero:        c.Numero,
			Causal:        c.Causal,
			FechaRechazo:  c.FechaRechazo.Format(time.DateOnly),
			MontoCentavos: c.Monto,
			Pagado:        c.FechaPago != nil,
			FechaPago:     dateString(c.FechaPago),
			MultaPagada:   c.FechaPagoMulta != nil,
			EstadoMulta:   c.EstadoMulta,
		})
	}
	return out
}

func (s *server) getSituacion(w http.ResponseWriter, r *http.Request) {
	id, err := cuit.Parse(chi.URLParam(r, "cuit"))
	if err != nil {
		s.metrics.Consultas.WithLabelValues("cuit_invalido").Inc()
		writeError(w, http.StatusBadRequest, "cuit_invalido", cuitMessage(err))
		return
	}
	res, err := s.situacion.Get(r.Context(), id)
	switch {
	case err == nil:
		result := "ok"
		if res.Stale {
			result = "stale"
		}
		s.metrics.Consultas.WithLabelValues(result).Inc()
		writeJSON(w, http.StatusOK, buildSituacion(res))
	case errors.Is(err, context.Canceled):
		// El usuario se fue: no hay a quién responder.
		s.metrics.Consultas.WithLabelValues("cancelada").Inc()
	case errors.Is(err, bcra.ErrBadRequest):
		s.metrics.Consultas.WithLabelValues("cuit_invalido").Inc()
		writeError(w, http.StatusBadRequest, "cuit_invalido", "El BCRA no acepta ese CUIT/CUIL. Revisá los números.")
	default:
		s.metrics.Consultas.WithLabelValues("bcra_no_disponible").Inc()
		s.log.Warn("consulta sin respuesta del BCRA", "error", err)
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusServiceUnavailable, "bcra_no_disponible",
			"El BCRA no está respondiendo en este momento. No es un problema tuyo: probá de nuevo en unos minutos.")
	}
}

func cuitMessage(err error) string {
	switch {
	case errors.Is(err, cuit.ErrCheckDigit):
		return "El CUIT/CUIL no es válido: revisá el último número."
	case errors.Is(err, cuit.ErrLength):
		return "El CUIT/CUIL tiene que tener 11 números."
	default:
		return "Escribí el CUIT/CUIL solo con números (podés usar guiones: 20-12345678-9)."
	}
}
