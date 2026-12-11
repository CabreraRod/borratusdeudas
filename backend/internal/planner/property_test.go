package planner

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"pgregory.net/rapid"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

// genDebts genera entre 1 y 6 deudas con números del orden de una persona:
// saldos hasta $1.000.000, tasas hasta 15 % mensual, mínimos variados.
func genDebts(t *rapid.T) []Debt {
	n := rapid.IntRange(1, 6).Draw(t, "n")
	debts := make([]Debt, n)
	for i := range debts {
		bal := money.Cents(rapid.Int64Range(0, 100_000_000).Draw(t, fmt.Sprintf("balance%d", i)))
		debts[i] = Debt{
			ID:      fmt.Sprintf("d%d", i),
			Balance: bal,
			// Mínimo entre 0 y el doble del saldo (cubre "mínimo > saldo").
			MinPayment: money.Cents(rapid.Int64Range(0, int64(bal)*2+1).Draw(t, fmt.Sprintf("min%d", i))),
			// Tasa en puntos básicos mensuales: 0 a 15 %.
			Rate: MonthlyRate(rapid.Int64Range(0, 1500).Draw(t, fmt.Sprintf("bp%d", i)) * (RateScale / 10_000)),
		}
	}
	return debts
}

// genBudget genera un presupuesto alrededor de lo que hace falta: a veces no
// alcanza, a veces sobra.
func genBudget(t *rapid.T, debts []Debt) money.Cents {
	var mins, total money.Cents
	for _, d := range debts {
		mins += min(d.MinPayment, d.Balance)
		total += d.Balance
	}
	extra := rapid.Int64Range(-int64(mins)/10, int64(total)/3+1).Draw(t, "extra")
	return max(1, mins+money.Cents(extra))
}

func initialTotal(debts []Debt) money.Cents {
	var t money.Cents
	for _, d := range debts {
		t += d.Balance
	}
	return t
}

// Invariantes de cualquier plan exitoso, para ambas estrategias.
func TestPropPlanInvariants(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		debts := genDebts(t)
		budget := genBudget(t, debts)
		s := rapid.SampledFrom([]Strategy{Avalanche, Snowball}).Draw(t, "strategy")

		plan, err := Simulate(debts, budget, s)
		if err != nil {
			// Con entradas válidas, el único error posible es de presupuesto.
			if !errors.Is(err, ErrBudgetBelowMinimums) && !errors.Is(err, ErrInterestExceedsBudget) && !errors.Is(err, ErrTooLong) {
				t.Fatalf("error inesperado: %v", err)
			}
			return
		}

		start := initialTotal(debts)
		// El total pagado nunca es menor al saldo inicial...
		if plan.TotalPaid < start {
			t.Fatalf("pagado %s < saldo inicial %s", plan.TotalPaid, start)
		}
		// ...y es exactamente saldo inicial + intereses (no se pierde ni se
		// inventa un centavo).
		if plan.TotalPaid != start+plan.TotalInterest {
			t.Fatalf("pagado %s != inicial %s + interés %s", plan.TotalPaid, start, plan.TotalInterest)
		}
		if len(plan.Months) > MaxMonths {
			t.Fatalf("%d meses", len(plan.Months))
		}

		prev := make([]money.Cents, len(debts))
		for i, d := range debts {
			prev[i] = d.Balance
		}
		for m, month := range plan.Months {
			var paid money.Cents
			last := m == len(plan.Months)-1
			for i, p := range month.Payments {
				// Ningún saldo queda negativo.
				if p.Balance < 0 || p.Paid < 0 || p.Interest < 0 {
					t.Fatalf("mes %d deuda %d: valores negativos %+v", m+1, i, p)
				}
				// Contabilidad de cada deuda: saldo = anterior + interés - pago.
				if p.Balance != prev[i]+p.Interest-p.Paid {
					t.Fatalf("mes %d deuda %d: %s + %s - %s != %s", m+1, i, prev[i], p.Interest, p.Paid, p.Balance)
				}
				// Siempre se cubre el mínimo (o el saldo, si es menor).
				if due := min(debts[i].MinPayment, prev[i]+p.Interest); prev[i] > 0 && p.Paid < due {
					t.Fatalf("mes %d deuda %d: pagó %s < mínimo %s", m+1, i, p.Paid, due)
				}
				paid += p.Paid
				prev[i] = p.Balance
			}
			// Nunca se gasta más que el presupuesto, y se usa entero salvo
			// en el último mes.
			if paid > budget || (!last && paid != budget) {
				t.Fatalf("mes %d: pagó %s con presupuesto %s", m+1, paid, budget)
			}
		}
		for i, b := range prev {
			if b != 0 {
				t.Fatalf("deuda %d termina con saldo %s", i, b)
			}
		}
	})
}

// Con tasas > 0, avalancha nunca paga más interés que bola de nieve, salvo
// por el redondeo al centavo.
//
// Con aritmética exacta avalancha es óptima (cada peso extra va a la tasa más
// alta). Pero el plan redondea el interés al centavo cada mes, como un banco,
// y eso puede dar vuelta diferencias mínimas. rapid lo encontró: saldos de 14
// y 13 centavos al 3,86 % y 3,85 % mensual -> avalancha paga 4 centavos más.
// Cada redondeo mueve a lo sumo medio centavo, pero ese medio centavo queda en
// el saldo y genera interés los meses siguientes: el error se capitaliza (ver
// roundingBound). Con tasas del 15 % mensual eso pesa: rapid encontró en CI una
// deuda de 4 centavos al 12,5 % donde avalancha paga 72 centavos más.
func TestPropAvalancheNeverPaysMoreInterest(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		debts := genDebts(t)
		for i := range debts {
			if debts[i].Rate == 0 {
				debts[i].Rate = RateScale / 10_000 // 0,01 % mensual
			}
		}
		budget := genBudget(t, debts)
		sb, errSB := Simulate(debts, budget, Snowball)
		av, errAV := Simulate(debts, budget, Avalanche)
		if errSB != nil {
			return
		}
		if errAV != nil {
			t.Fatalf("bola de nieve termina y avalancha no: %v", errAV)
		}
		r := maxRate(debts)
		tolerance := roundingBound(av, r) + roundingBound(sb, r)
		if av.TotalInterest > sb.TotalInterest+tolerance {
			t.Fatalf("avalancha %s > bola de nieve %s + tolerancia %s", av.TotalInterest, sb.TotalInterest, tolerance)
		}
	})
}

// roundingBound acota cuánto puede desviarse el interés total de un plan por
// redondear al centavo cada mes. Cada deuda abierta en el mes m se redondea
// una vez (error ≤ ½ centavo); ese error queda en el saldo y crece, a lo sumo,
// a la tasa más alta hasta el final del plan: ½ · (1+r)^(meses restantes).
// Contamos 1 centavo en vez de ½ como margen (el redondeo también puede
// correr un mes la cancelación de una deuda).
func roundingBound(p Plan, maxRate MonthlyRate) money.Cents {
	growth := 1 + float64(maxRate)/float64(RateScale)
	var bound float64
	for m, month := range p.Months {
		open := 0
		for _, pay := range month.Payments {
			if startBalance := pay.Balance + pay.Paid - pay.Interest; startBalance > 0 {
				open++
			}
		}
		bound += float64(open) * math.Pow(growth, float64(len(p.Months)-1-m))
	}
	// Con tasas altas y planes largos la cota crece sin límite: la acotamos
	// para no desbordar el int64 (en ese caso no restringe nada).
	return money.Cents(math.Ceil(min(bound, 1e15)))
}

func maxRate(debts []Debt) MonthlyRate {
	var r MonthlyRate
	for _, d := range debts {
		if d.Balance > 0 { // una deuda en cero no genera interés
			r = max(r, d.Rate)
		}
	}
	return r
}

// Regresión: el contraejemplo mínimo que encontró rapid. Documenta que el
// redondeo al centavo puede hacer que avalancha pague unos centavos más.
func TestRoundingCanFavorSnowballByCents(t *testing.T) {
	debts := []Debt{
		{ID: "a", Balance: 14, MinPayment: 2, Rate: 386 * (RateScale / 10_000)},
		{ID: "b", Balance: 13, Rate: 385 * (RateScale / 10_000)},
	}
	c, err := Compare(debts, 4)
	if err != nil {
		t.Fatal(err)
	}
	if c.InterestSaved >= 0 {
		t.Skipf("el caso ya no reproduce (ahorro %s): revisar si cambió el redondeo", c.InterestSaved)
	}
	if tol := roundingBound(c.Avalanche, maxRate(debts)) + roundingBound(c.Snowball, maxRate(debts)); -c.InterestSaved > tol {
		t.Fatalf("diferencia %s mayor que la tolerancia %s", -c.InterestSaved, tol)
	}
}

// Simulate siempre termina (el test mismo colgaría si no), y si el
// presupuesto alcanza para todo, termina en un mes.
func TestPropTerminates(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		debts := genDebts(t)
		var all money.Cents
		for _, d := range debts {
			all += d.Balance + d.Rate.Interest(d.Balance)
		}
		budget := all + money.Cents(rapid.Int64Range(1, 1_000_000).Draw(t, "extra"))
		for _, s := range []Strategy{Avalanche, Snowball} {
			plan, err := Simulate(debts, budget, s)
			if err != nil {
				t.Fatalf("%v: %v", s, err)
			}
			want := 1
			if initialTotal(debts) == 0 {
				want = 0
			}
			if len(plan.Months) != want {
				t.Fatalf("%v: %d meses, want %d", s, len(plan.Months), want)
			}
		}
	})
}

// MinViableBudget devuelve un presupuesto que funciona, y uno menos no.
func TestPropMinViableBudget(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		debts := genDebts(t)
		s := rapid.SampledFrom([]Strategy{Avalanche, Snowball}).Draw(t, "strategy")
		b, err := MinViableBudget(debts, s)
		if err != nil {
			t.Fatal(err)
		}
		if initialTotal(debts) == 0 {
			if b != 0 {
				t.Fatalf("sin deuda debería ser 0, dio %s", b)
			}
			return
		}
		if _, err := Simulate(debts, b, s); err != nil {
			t.Fatalf("con %s falla: %v", b, err)
		}
		if b > 1 {
			if _, err := Simulate(debts, b-1, s); err == nil {
				t.Fatalf("con %s también funciona: no es el mínimo", b-1)
			}
		}
	})
}

// Regresión: el caso que rapid encontró en CI con 20.000 pruebas. Una deuda de
// 4 centavos al 12,5 % mensual genera medio centavo de interés por mes, que se
// redondea a 1: con pago mínimo de 1 centavo nunca baja mientras avalancha le
// manda el excedente a la otra (14,14 %). La diferencia (72 centavos) supera
// la cota sin capitalización (68) pero no la cota con capitalización.
func TestRoundingCompoundsAtHighRates(t *testing.T) {
	debts := []Debt{
		{ID: "a", Balance: 656_774, MinPayment: 98_397, Rate: 1414 * (RateScale / 10_000)},
		{ID: "b", Balance: 4, MinPayment: 1, Rate: 1250 * (RateScale / 10_000)},
	}
	c, err := Compare(debts, 98_401)
	if err != nil {
		t.Fatal(err)
	}
	if c.InterestSaved >= 0 {
		t.Skipf("el caso ya no reproduce (ahorro %s): revisar si cambió el redondeo", c.InterestSaved)
	}
	r := maxRate(debts)
	if tol := roundingBound(c.Avalanche, r) + roundingBound(c.Snowball, r); -c.InterestSaved > tol {
		t.Fatalf("diferencia %s mayor que la cota %s", -c.InterestSaved, tol)
	}
	t.Logf("avalancha paga %s más; cota %s", -c.InterestSaved, roundingBound(c.Avalanche, r)+roundingBound(c.Snowball, r))
}
