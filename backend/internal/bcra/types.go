// Package bcra es el cliente de la API pública "Central de Deudores v1.0" del
// BCRA, con las capas de resiliencia que necesita un servicio que no
// controlamos: timeouts, reintentos con backoff y circuit breaker.
//
// Los tipos de este archivo son el modelo de dominio: montos en centavos,
// fechas parseadas, situaciones tipadas. Los tipos que espejan el JSON viven
// en dto.go y no salen del paquete.
package bcra

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

// Fetcher es la interfaz común a todas las capas (HTTP, reintentos, breaker,
// y más adelante cache). Un 404 del BCRA no es un error: devuelve un
// resultado vacío.
type Fetcher interface {
	Deudas(ctx context.Context, id cuit.CUIT) (Informe, error)
	Historicas(ctx context.Context, id cuit.CUIT) (Historial, error)
	Cheques(ctx context.Context, id cuit.CUIT) (Cheques, error)
}

// Situacion es la clasificación del deudor informada por la entidad.
type Situacion uint8

const (
	// SinInformacion aparece solo en el historial: la entidad no informó
	// deuda ese mes. No está en el manual del BCRA pero sí en las respuestas.
	SinInformacion Situacion = 0
	Normal         Situacion = 1 // "En situación normal"
	RiesgoBajo     Situacion = 2 // "Riesgo bajo" / "Con seguimiento especial"
	RiesgoMedio    Situacion = 3 // "Riesgo medio" / "Con problemas"
	RiesgoAlto     Situacion = 4 // "Riesgo alto" / "Alto riesgo de insolvencia"
	Irrecuperable  Situacion = 5
	// IrrecuperablePorDisposicionTecnica es la situación 6 del régimen
	// informativo. El manual de la API v1.0 no la lista, pero la mapeamos
	// por si aparece.
	IrrecuperablePorDisposicionTecnica Situacion = 6
)

// Known informa si la situación está entre las que sabemos interpretar.
func (s Situacion) Known() bool { return s <= IrrecuperablePorDisposicionTecnica }

// Label es el texto simple que ve el usuario.
func (s Situacion) Label() string {
	switch s {
	case SinInformacion:
		return "Sin deuda informada"
	case Normal:
		return "Al día"
	case RiesgoBajo:
		return "Atraso leve"
	case RiesgoMedio:
		return "Con problemas"
	case RiesgoAlto:
		return "Riesgo alto"
	case Irrecuperable, IrrecuperablePorDisposicionTecnica:
		return "Irrecuperable"
	default:
		return "Situación desconocida"
	}
}

func (s Situacion) String() string { return "situacion(" + strconv.Itoa(int(s)) + ")" }

// Periodo es un mes informado ("AAAAMM" en la API).
type Periodo struct {
	Year  int
	Month time.Month
}

// ParsePeriodo interpreta "AAAAMM".
func ParsePeriodo(s string) (Periodo, error) {
	t, err := time.Parse("200601", s)
	if err != nil || len(s) != 6 {
		return Periodo{}, fmt.Errorf("periodo %q inválido", s)
	}
	return Periodo{Year: t.Year(), Month: t.Month()}, nil
}

func (p Periodo) IsZero() bool { return p == Periodo{} }

// Before ordena períodos cronológicamente.
func (p Periodo) Before(o Periodo) bool {
	return p.Year < o.Year || (p.Year == o.Year && p.Month < o.Month)
}

// String devuelve "AAAA-MM".
func (p Periodo) String() string { return fmt.Sprintf("%04d-%02d", p.Year, int(p.Month)) }

// Informe es la foto del último período informado (endpoint Deudas).
type Informe struct {
	Periodo Periodo // cero si no hay deudas
	Deudas  []Deuda
}

// Deuda es lo que una entidad informó para el último período.
type Deuda struct {
	Entidad   string
	Situacion Situacion
	Monto     money.Cents
	// DiasAtraso: el BCRA informa 0 como "no aplica", no como "al día".
	DiasAtraso int
	// EnSituacion1Desde es nil si hoy no está en situación 1.
	EnSituacion1Desde *time.Time
	Indicadores       Indicadores
}

// Indicadores son las marcas que acompañan a la situación.
type Indicadores struct {
	Refinanciaciones                   bool // la deuda fue refinanciada
	RecategorizacionObligatoria        bool // el BCRA obligó a recategorizarla
	SituacionJuridica                  bool // concurso, quiebra o gestión judicial
	IrrecuperablePorDisposicionTecnica bool
	EnRevision                         bool // el dato está siendo revisado (Ley 25.326)
	ProcesoJudicial                    bool // el dato está en litigio (Ley 25.326)
}

// Historial cubre los últimos 24 meses, ordenado del más viejo al más nuevo.
type Historial struct {
	Periodos []PeriodoHistorico
}

// PeriodoHistorico contiene solo las entidades que informaron deuda ese mes.
type PeriodoHistorico struct {
	Periodo   Periodo
	Entidades []DeudaHistorica
}

type DeudaHistorica struct {
	Entidad         string
	Situacion       Situacion
	Monto           money.Cents
	EnRevision      bool
	ProcesoJudicial bool
}

// PeorSituacion devuelve la situación más grave del mes (SinInformacion si
// ninguna entidad informó deuda).
func (p PeriodoHistorico) PeorSituacion() Situacion {
	worst := SinInformacion
	for _, e := range p.Entidades {
		worst = max(worst, e.Situacion)
	}
	return worst
}

// Cheques son los cheques rechazados (endpoint ChequesRechazados).
type Cheques struct {
	Rechazados []ChequeRechazado
}

type ChequeRechazado struct {
	Causal string // "SIN FONDOS" | "DEFECTOS FORMALES"
	// EntidadGrupo es un número de agrupamiento por banco; el BCRA no
	// informa el nombre del banco en este endpoint.
	EntidadGrupo int
	Numero       int64
	FechaRechazo time.Time
	Monto        money.Cents
	// FechaPago es cuándo se levantó el cheque (nil = sigue impago).
	FechaPago      *time.Time
	FechaPagoMulta *time.Time
	// EstadoMulta viene vacío si la multa se pagó; si no: IMPAGA, SUSPENDIDO...
	EstadoMulta string
	// DenominacionJuridica: empresa vinculada al cheque cuando se consulta a
	// una persona humana.
	DenominacionJuridica string
	EnRevision           bool
	ProcesoJudicial      bool
}
