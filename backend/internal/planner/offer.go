package planner

import (
	"fmt"
	"math"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

// MaxInstallments acota las cuotas de una oferta (30 años).
const MaxInstallments = 360

// Offer es lo que propone una entidad para cerrar una deuda: un anticipo
// (puede ser 0) y cuotas fijas mensuales. La primera cuota vence al mes.
type Offer struct {
	Upfront      money.Cents
	Installments int
	Installment  money.Cents
}

// OfferResult dice cuánto cuesta de verdad una oferta.
type OfferResult struct {
	Total money.Cents // anticipo + todas las cuotas
	// Extra es Total menos la deuda: positivo es interés, negativo es quita.
	Extra money.Cents
	// Rate es la tasa efectiva mensual implícita. Como sale de lo que se paga
	// de verdad, ya incluye impuestos y cargos. 0 si no hay interés.
	Rate MonthlyRate
	// CoverDebt es la cuota con la que ya se devolvió la deuda original; de ahí
	// en adelante todo es interés. 0 si alcanza con el anticipo o si es quita.
	CoverDebt int
}

// EvaluateOffer calcula el costo real de una oferta sobre una deuda.
func EvaluateOffer(debt money.Cents, o Offer) (OfferResult, error) {
	switch {
	case debt <= 0 || debt > MaxTotal:
		return OfferResult{}, fmt.Errorf("%w: la deuda tiene que ser mayor a cero", ErrInvalidInput)
	case o.Installments < 1 || o.Installments > MaxInstallments:
		return OfferResult{}, fmt.Errorf("%w: las cuotas tienen que ser entre 1 y %d", ErrInvalidInput, MaxInstallments)
	case o.Installment <= 0 || o.Installment > MaxTotal:
		return OfferResult{}, fmt.Errorf("%w: el valor de la cuota tiene que ser mayor a cero", ErrInvalidInput)
	case o.Upfront < 0 || o.Upfront >= debt:
		return OfferResult{}, fmt.Errorf("%w: el anticipo tiene que ser menor que la deuda", ErrInvalidInput)
	}
	// No desborda: 360 cuotas × MaxTotal (1e15) < 2^63.
	total := o.Upfront + money.Cents(o.Installments)*o.Installment
	res := OfferResult{Total: total, Extra: total - debt}
	if res.Extra <= 0 {
		return res, nil
	}
	financed := debt - o.Upfront
	res.CoverDebt = int((financed + o.Installment - 1) / o.Installment)

	if paysOff(financed, o, maxMonthlyRate) {
		return OfferResult{}, fmt.Errorf("%w: las cuotas son demasiado altas para esa deuda, revisá los montos", ErrInvalidInput)
	}
	// Búsqueda binaria de la tasa más alta con la que esas cuotas saldan la
	// deuda. Es entera y usa el mismo redondeo mensual que los planes, así que
	// cargar la tasa en un plan da las mismas cuotas.
	lo, hi := MonthlyRate(0), maxMonthlyRate // lo salda; hi no
	for hi-lo > 1 {
		mid := lo + (hi-lo)/2
		if paysOff(financed, o, mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	res.Rate = lo
	return res, nil
}

// paysOff dice si las cuotas de o saldan balance con esa tasa.
func paysOff(balance money.Cents, o Offer, r MonthlyRate) bool {
	for range o.Installments {
		interest := r.Interest(balance)
		if interest >= o.Installment {
			return false // el saldo ya no baja: no se salda nunca (ni desborda)
		}
		balance += interest - o.Installment
		if balance <= 0 {
			return true
		}
	}
	return false
}

// NominalAnnualPercent es la TNA en porcentaje: 12 veces la mensual.
func (r MonthlyRate) NominalAnnualPercent() float64 {
	return round2(float64(r) * 12 / RateScale * 100)
}

// EffectiveAnnualPercent es la tasa efectiva anual en porcentaje. Con la tasa
// implícita de una oferta equivale al CFT: ya incluye todo lo que se paga.
func (r MonthlyRate) EffectiveAnnualPercent() float64 {
	return round2(math.Expm1(12*math.Log1p(float64(r)/RateScale)) * 100)
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
