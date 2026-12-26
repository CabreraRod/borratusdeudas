package planner

import (
	"errors"
	"math"
	"testing"

	"pgregory.net/rapid"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

func TestEvaluateOffer(t *testing.T) {
	const peso = 100
	tests := []struct {
		name      string
		debt      money.Cents
		offer     Offer
		wantTotal money.Cents
		wantExtra money.Cents
		wantTEM   float64 // en %
		wantCover int
	}{
		// Sistema francés: $100.000 al 5 % mensual en 12 cuotas = $11.282,54.
		{"francés al 5 % mensual", 100_000 * peso, Offer{Installments: 12, Installment: 1_128_254}, 13_539_048, 3_539_048, 5, 9},
		{"una cuota con 10 %", 100_000 * peso, Offer{Installments: 1, Installment: 110_000 * peso}, 110_000 * peso, 10_000 * peso, 10, 1},
		{"con anticipo", 100_000 * peso, Offer{Upfront: 50_000 * peso, Installments: 1, Installment: 60_000 * peso}, 110_000 * peso, 10_000 * peso, 20, 1},
		{"sin interés", 120_000 * peso, Offer{Installments: 12, Installment: 10_000 * peso}, 120_000 * peso, 0, 0, 0},
		{"quita", 100_000 * peso, Offer{Upfront: 10_000 * peso, Installments: 5, Installment: 10_000 * peso}, 60_000 * peso, -40_000 * peso, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EvaluateOffer(tt.debt, tt.offer)
			if err != nil {
				t.Fatal(err)
			}
			if got.Total != tt.wantTotal || got.Extra != tt.wantExtra || got.CoverDebt != tt.wantCover {
				t.Errorf("got %+v", got)
			}
			if tem := float64(got.Rate) / RateScale * 100; math.Abs(tem-tt.wantTEM) > 0.0001 {
				t.Errorf("TEM = %.6f %%, want %.4f %%", tem, tt.wantTEM)
			}
		})
	}
}

func TestEvaluateOfferInvalid(t *testing.T) {
	ok := Offer{Installments: 12, Installment: 1000}
	tests := map[string]struct {
		debt  money.Cents
		offer Offer
	}{
		"deuda cero":          {0, ok},
		"deuda enorme":        {MaxTotal + 1, ok},
		"sin cuotas":          {10_000, Offer{Installment: 1000}},
		"demasiadas cuotas":   {10_000, Offer{Installments: MaxInstallments + 1, Installment: 1000}},
		"cuota cero":          {10_000, Offer{Installments: 3}},
		"anticipo negativo":   {10_000, Offer{Upfront: -1, Installments: 3, Installment: 1000}},
		"anticipo >= deuda":   {10_000, Offer{Upfront: 10_000, Installments: 3, Installment: 1000}},
		"cuotas disparatadas": {100, Offer{Installments: 12, Installment: MaxTotal}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := EvaluateOffer(tt.debt, tt.offer); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestRatePercents(t *testing.T) {
	r := MonthlyRate(RateScale / 10) // 10 % mensual
	if got := r.NominalAnnualPercent(); got != 120 {
		t.Errorf("TNA = %v", got)
	}
	if got := r.EffectiveAnnualPercent(); got != 213.84 { // 1,1^12 - 1
		t.Errorf("TEA = %v", got)
	}
}

func genOffer(t *rapid.T) (money.Cents, Offer) {
	debt := money.Cents(rapid.Int64Range(100_000, 10_000_000_000).Draw(t, "deuda"))
	n := rapid.IntRange(1, 120).Draw(t, "cuotas")
	up := money.Cents(rapid.Int64Range(0, int64(debt)/2).Draw(t, "anticipo"))
	// Cuotas entre la mitad (quita) y cuatro veces lo que sería sin interés.
	flat := int64(debt-up)/int64(n) + 1
	return debt, Offer{Upfront: up, Installments: n, Installment: money.Cents(rapid.Int64Range(flat/2+1, flat*4).Draw(t, "cuota"))}
}

// La tasa es la correcta: con ella las cuotas saldan la deuda, y con un poco
// más ya no.
func TestPropOfferRateIsTight(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		debt, o := genOffer(t)
		res, err := EvaluateOffer(debt, o)
		if err != nil {
			t.Fatal(err)
		}
		if res.Total != debt+res.Extra {
			t.Fatalf("total %s != deuda %s + extra %s", res.Total, debt, res.Extra)
		}
		if res.Extra <= 0 {
			if res.Rate != 0 {
				t.Fatalf("sin interés pero tasa %d", res.Rate)
			}
			return
		}
		if !paysOff(debt-o.Upfront, o, res.Rate) || paysOff(debt-o.Upfront, o, res.Rate+1) {
			t.Fatalf("la tasa %d no es el límite", res.Rate)
		}
		if res.CoverDebt < 1 || res.CoverDebt > o.Installments {
			t.Fatalf("CoverDebt = %d de %d", res.CoverDebt, o.Installments)
		}
	})
}

// Una cuota más cara nunca da una tasa más baja.
func TestPropOfferRateIsMonotonic(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		debt, o := genOffer(t)
		a, err := EvaluateOffer(debt, o)
		if err != nil {
			t.Fatal(err)
		}
		o.Installment += money.Cents(rapid.Int64Range(1, int64(o.Installment)).Draw(t, "aumento"))
		b, err := EvaluateOffer(debt, o)
		if err != nil {
			t.Fatal(err)
		}
		if b.Rate < a.Rate {
			t.Fatalf("subió la cuota y bajó la tasa: %d -> %d", a.Rate, b.Rate)
		}
	})
}

// El calculador de ofertas y el de planes hablan el mismo idioma: un plan con
// la tasa implícita y la cuota como presupuesto termina en esas cuotas.
func TestPropOfferMatchesPlanner(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		debt, o := genOffer(t)
		res, err := EvaluateOffer(debt, o)
		if err != nil {
			t.Fatal(err)
		}
		if res.Extra <= 0 {
			return
		}
		plan, err := Simulate([]Debt{{ID: "x", Balance: debt - o.Upfront, Rate: res.Rate}}, o.Installment, Avalanche)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Months) > o.Installments {
			t.Fatalf("el plan tarda %d meses, la oferta %d", len(plan.Months), o.Installments)
		}
	})
}
