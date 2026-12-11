package planner

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"strings"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

// MonthlyRate es una tasa efectiva mensual en punto fijo: RateScale = 100 %.
// 12 decimales alcanzan de sobra: el error de redondeo sobre $10.000 millones
// es menor a un centavo.
type MonthlyRate int64

const RateScale = 1_000_000_000_000

// RateKind dice cómo viene expresada la tasa que el usuario lee en su resumen.
type RateKind uint8

const (
	// TNA: tasa nominal anual. La mensual es TNA/12 (así la calculan los
	// bancos en Argentina para tarjetas y préstamos).
	TNA RateKind = iota + 1
	// TEA: tasa efectiva anual. También sirve para el CFTEA (costo
	// financiero total efectivo anual) del resumen. Mensual = (1+TEA)^(1/12)-1.
	// Usar el CFT sobreestima un poco el interés (incluye IVA y cargos):
	// es el lado conservador para un plan de pagos.
	TEA
	// TEM: tasa efectiva mensual, ya viene lista.
	TEM
)

func (k RateKind) String() string {
	switch k {
	case TNA:
		return "TNA"
	case TEA:
		return "TEA"
	case TEM:
		return "TEM"
	}
	return fmt.Sprintf("RateKind(%d)", uint8(k))
}

var ErrInvalidRate = errors.New("planner: tasa inválida")

// maxAnnualPercent acota la entrada: más de 10.000 % anual es un error de tipeo.
const maxAnnualPercent = 10_000

// ParseRate convierte el porcentaje que tipea el usuario ("120,5" o "120.5")
// en una tasa efectiva mensual.
//
// TNA y TEM se convierten en aritmética entera exacta (con redondeo al
// entero más cercano en la última posición). TEA usa float64 para la raíz 12:
// es el único punto del planner con punto flotante, y el resultado se
// redondea a 12 decimales; el error relativo es < 1e-12.
func ParseRate(kind RateKind, percent string) (MonthlyRate, error) {
	s := strings.TrimSpace(percent)
	if !strings.Contains(s, ".") {
		s = strings.Replace(s, ",", ".", 1)
	}
	// microPct: millonésimas de punto porcentual. 1 % = 1_000_000.
	microPct, err := money.ParseDecimal(s, 6)
	if err != nil {
		return 0, fmt.Errorf("%w: %q no es un porcentaje", ErrInvalidRate, percent)
	}
	if microPct < 0 {
		return 0, fmt.Errorf("%w: no puede ser negativa", ErrInvalidRate)
	}
	// 1 microPct = 1e-8 en fracción = 1e4 unidades de RateScale.
	const unitsPerMicroPct = RateScale / 100_000_000
	switch kind {
	case TEM:
		if microPct > maxAnnualPercent*1_000_000/12 {
			return 0, fmt.Errorf("%w: TEM demasiado alta", ErrInvalidRate)
		}
		return MonthlyRate(microPct * unitsPerMicroPct), nil
	case TNA:
		if microPct > maxAnnualPercent*1_000_000 {
			return 0, fmt.Errorf("%w: TNA demasiado alta", ErrInvalidRate)
		}
		return MonthlyRate(divRound(microPct*unitsPerMicroPct, 12)), nil
	case TEA:
		if microPct > maxAnnualPercent*1_000_000 {
			return 0, fmt.Errorf("%w: TEA demasiado alta", ErrInvalidRate)
		}
		annual := float64(microPct) / 1e8
		monthly := math.Expm1(math.Log1p(annual) / 12) // (1+a)^(1/12) - 1, sin cancelación
		return MonthlyRate(math.Round(monthly * RateScale)), nil
	default:
		return 0, fmt.Errorf("%w: tipo %v desconocido", ErrInvalidRate, kind)
	}
}

// divRound divide enteros no negativos redondeando la mitad hacia arriba.
func divRound(a, b int64) int64 { return (a + b/2) / b }

// Interest devuelve el interés de un mes sobre balance, en centavos,
// redondeado al centavo más cercano (la mitad hacia arriba, como un resumen
// bancario). Usa multiplicación de 128 bits: no hay overflow para saldos
// hasta MaxTotal y tasas hasta 10.000 % anual.
func (r MonthlyRate) Interest(balance money.Cents) money.Cents {
	if balance <= 0 || r <= 0 {
		return 0
	}
	hi, lo := bits.Mul64(uint64(balance), uint64(r))
	lo, carry := bits.Add64(lo, RateScale/2, 0)
	hi += carry
	q, _ := bits.Div64(hi, lo, RateScale) // hi < RateScale por las cotas de entrada
	return money.Cents(q)                 //nolint:gosec // q ≤ balance·(1+tasa) < MaxInt64 por las cotas de entrada
}
