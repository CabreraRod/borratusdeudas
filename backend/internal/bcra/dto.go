package bcra

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

// Tipos que espejan el JSON de la API. A propósito NO tienen los campos
// "identificacion" ni "denominacion": el nombre de la persona no hace falta
// para el producto, así que se descarta al decodificar y nunca llega a
// memoria de largo plazo ni a la cache.
//
// Los montos se leen como json.Number (texto) y se convierten a centavos sin
// pasar por float64.

type envelope struct {
	Status        int             `json:"status"`
	Results       json.RawMessage `json:"results"`
	ErrorMessages []string        `json:"errorMessages"`
}

type deudasDTO struct {
	Periodos []struct {
		Periodo   string `json:"periodo"`
		Entidades []struct {
			Entidad                 string      `json:"entidad"`
			Situacion               int         `json:"situacion"`
			FechaSit1               *string     `json:"fechaSit1"`
			Monto                   json.Number `json:"monto"`
			DiasAtrasoPago          int         `json:"diasAtrasoPago"`
			Refinanciaciones        bool        `json:"refinanciaciones"`
			RecategorizacionOblig   bool        `json:"recategorizacionOblig"`
			SituacionJuridica       bool        `json:"situacionJuridica"`
			IrrecDisposicionTecnica bool        `json:"irrecDisposicionTecnica"`
			EnRevision              bool        `json:"enRevision"`
			ProcesoJud              bool        `json:"procesoJud"`
		} `json:"entidades"`
	} `json:"periodos"`
}

type historicasDTO struct {
	Periodos []struct {
		Periodo   string `json:"periodo"`
		Entidades []struct {
			Entidad    string      `json:"entidad"`
			Situacion  int         `json:"situacion"`
			Monto      json.Number `json:"monto"`
			EnRevision bool        `json:"enRevision"`
			ProcesoJud bool        `json:"procesoJud"`
		} `json:"entidades"`
	} `json:"periodos"`
}

type chequesDTO struct {
	Causales []struct {
		Causal    string `json:"causal"`
		Entidades []struct {
			Entidad int `json:"entidad"`
			Detalle []struct {
				NroCheque      int64       `json:"nroCheque"`
				FechaRechazo   string      `json:"fechaRechazo"`
				Monto          json.Number `json:"monto"`
				FechaPago      *string     `json:"fechaPago"`
				FechaPagoMulta *string     `json:"fechaPagoMulta"`
				EstadoMulta    *string     `json:"estadoMulta"`
				DenomJuridica  *string     `json:"denomJuridica"`
				EnRevision     bool        `json:"enRevision"`
				ProcesoJud     bool        `json:"procesoJud"`
			} `json:"detalle"`
		} `json:"entidades"`
	} `json:"causales"`
}

// Escalas para money.ParseDecimal. Las unidades difieren entre endpoints
// (ver testdata/README.md):
const (
	scaleMilesDePesos = 5 // Deudas e Históricas: miles de $ -> centavos
	scalePesos        = 2 // ChequesRechazados: $ -> centavos
)

func parseMonto(n json.Number, scale int) (money.Cents, error) {
	v, err := money.ParseDecimal(n.String(), scale)
	if err != nil {
		return 0, fmt.Errorf("monto %q: %w", n.String(), err)
	}
	if v < 0 {
		return 0, fmt.Errorf("monto negativo %q", n.String())
	}
	return money.Cents(v), nil
}

func parseSituacion(v int) (Situacion, error) {
	if v < 0 || v > 255 {
		return 0, fmt.Errorf("situacion %d fuera de rango", v)
	}
	// Valores desconocidos (>6) se conservan: Label() los muestra como
	// "Situación desconocida" en vez de romper la consulta entera.
	return Situacion(v), nil
}

const dateLayout = "2006-01-02"

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("fecha %q inválida", s)
	}
	return t, nil
}

func parseOptionalDate(s *string) (*time.Time, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	t, err := parseDate(*s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (d deudasDTO) toDomain() (Informe, error) {
	if len(d.Periodos) == 0 {
		return Informe{}, nil
	}
	// Deudas devuelve un solo período: el último informado.
	p := d.Periodos[0]
	per, err := ParsePeriodo(p.Periodo)
	if err != nil {
		return Informe{}, err
	}
	out := Informe{Periodo: per, Deudas: make([]Deuda, 0, len(p.Entidades))}
	for _, e := range p.Entidades {
		var errs []error
		sit, err := parseSituacion(e.Situacion)
		errs = append(errs, err)
		monto, err := parseMonto(e.Monto, scaleMilesDePesos)
		errs = append(errs, err)
		desde, err := parseOptionalDate(e.FechaSit1)
		errs = append(errs, err)
		if err := errors.Join(errs...); err != nil {
			return Informe{}, fmt.Errorf("entidad %q: %w", e.Entidad, err)
		}
		out.Deudas = append(out.Deudas, Deuda{
			Entidad:           e.Entidad,
			Situacion:         sit,
			Monto:             monto,
			DiasAtraso:        e.DiasAtrasoPago,
			EnSituacion1Desde: desde,
			Indicadores: Indicadores{
				Refinanciaciones:                   e.Refinanciaciones,
				RecategorizacionObligatoria:        e.RecategorizacionOblig,
				SituacionJuridica:                  e.SituacionJuridica,
				IrrecuperablePorDisposicionTecnica: e.IrrecDisposicionTecnica,
				EnRevision:                         e.EnRevision,
				ProcesoJudicial:                    e.ProcesoJud,
			},
		})
	}
	return out, nil
}

func (d historicasDTO) toDomain() (Historial, error) {
	out := Historial{Periodos: make([]PeriodoHistorico, 0, len(d.Periodos))}
	for _, p := range d.Periodos {
		per, err := ParsePeriodo(p.Periodo)
		if err != nil {
			return Historial{}, err
		}
		ph := PeriodoHistorico{Periodo: per}
		for _, e := range p.Entidades {
			sit, err := parseSituacion(e.Situacion)
			if err != nil {
				return Historial{}, fmt.Errorf("%s entidad %q: %w", per, e.Entidad, err)
			}
			// La API repite todas las entidades en los 24 meses; situación 0
			// significa "no informó ese mes" y no aporta nada.
			if sit == SinInformacion {
				continue
			}
			monto, err := parseMonto(e.Monto, scaleMilesDePesos)
			if err != nil {
				return Historial{}, fmt.Errorf("%s entidad %q: %w", per, e.Entidad, err)
			}
			ph.Entidades = append(ph.Entidades, DeudaHistorica{
				Entidad:         e.Entidad,
				Situacion:       sit,
				Monto:           monto,
				EnRevision:      e.EnRevision,
				ProcesoJudicial: e.ProcesoJud,
			})
		}
		out.Periodos = append(out.Periodos, ph)
	}
	// La API ordena del más nuevo al más viejo; para graficar conviene al revés.
	slices.SortFunc(out.Periodos, func(a, b PeriodoHistorico) int {
		switch {
		case a.Periodo.Before(b.Periodo):
			return -1
		case b.Periodo.Before(a.Periodo):
			return 1
		}
		return 0
	})
	return out, nil
}

func (d chequesDTO) toDomain() (Cheques, error) {
	var out Cheques
	for _, c := range d.Causales {
		for _, e := range c.Entidades {
			for _, x := range e.Detalle {
				var errs []error
				rechazo, err := parseDate(x.FechaRechazo)
				errs = append(errs, err)
				monto, err := parseMonto(x.Monto, scalePesos)
				errs = append(errs, err)
				pago, err := parseOptionalDate(x.FechaPago)
				errs = append(errs, err)
				pagoMulta, err := parseOptionalDate(x.FechaPagoMulta)
				errs = append(errs, err)
				if err := errors.Join(errs...); err != nil {
					return Cheques{}, fmt.Errorf("cheque %d: %w", x.NroCheque, err)
				}
				out.Rechazados = append(out.Rechazados, ChequeRechazado{
					Causal:               c.Causal,
					EntidadGrupo:         e.Entidad,
					Numero:               x.NroCheque,
					FechaRechazo:         rechazo,
					Monto:                monto,
					FechaPago:            pago,
					FechaPagoMulta:       pagoMulta,
					EstadoMulta:          deref(x.EstadoMulta),
					DenominacionJuridica: deref(x.DenomJuridica),
					EnRevision:           x.EnRevision,
					ProcesoJudicial:      x.ProcesoJud,
				})
			}
		}
	}
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
