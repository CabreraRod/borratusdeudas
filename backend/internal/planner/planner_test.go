package planner

import (
	"errors"
	"strings"
	"testing"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

const pct1 MonthlyRate = RateScale / 100 // 1 % mensual

func pesos(p int64) money.Cents { return money.Cents(p * 100) }

func TestSimulateEdgeCases(t *testing.T) {
	tests := []struct {
		name          string
		debts         []Debt
		budget        money.Cents
		strategy      Strategy
		wantErr       error
		wantMonths    int
		wantInterest  money.Cents
		wantPayoffs   []int // PayoffMonth por deuda, en orden de entrada
		errMustMentio string
	}{
		{
			name:         "una sola deuda sin interés",
			debts:        []Debt{{ID: "a", Balance: pesos(1000), MinPayment: pesos(100)}},
			budget:       pesos(300),
			strategy:     Avalanche,
			wantMonths:   4, // 300+300+300+100
			wantInterest: 0,
			wantPayoffs:  []int{4},
		},
		{
			name:         "tasa 0 en todas: ambas estrategias pagan cero interés",
			debts:        []Debt{{ID: "a", Balance: pesos(500)}, {ID: "b", Balance: pesos(200)}},
			budget:       pesos(100),
			strategy:     Snowball,
			wantMonths:   7,
			wantInterest: 0,
			wantPayoffs:  []int{7, 2}, // bola de nieve: primero la de $200
		},
		{
			name:         "deuda ya saldada se ignora",
			debts:        []Debt{{ID: "a", Balance: 0, MinPayment: pesos(50)}, {ID: "b", Balance: pesos(100)}},
			budget:       pesos(100),
			strategy:     Avalanche,
			wantMonths:   1,
			wantInterest: 0,
			wantPayoffs:  []int{0, 1},
		},
		{
			name:        "todo saldado: plan vacío",
			debts:       []Debt{{ID: "a"}},
			budget:      pesos(100),
			strategy:    Avalanche,
			wantMonths:  0,
			wantPayoffs: []int{0},
		},
		{
			name: "cuota mínima mayor al saldo: paga solo el saldo y el resto va a la otra",
			debts: []Debt{
				{ID: "chica", Balance: pesos(50), MinPayment: pesos(200)},
				{ID: "grande", Balance: pesos(1000), MinPayment: pesos(10)},
			},
			budget:      pesos(300),
			strategy:    Avalanche,
			wantMonths:  4, // mes 1: 50 + 250; queda 750 -> 300, 300, 150
			wantPayoffs: []int{1, 4},
		},
		{
			name: "un mes con interés: 1 % sobre $1000",
			debts: []Debt{
				{ID: "a", Balance: pesos(1000), MinPayment: pesos(100), Rate: pct1},
			},
			budget:       pesos(2000),
			strategy:     Avalanche,
			wantMonths:   1,
			wantInterest: pesos(10),
			wantPayoffs:  []int{1},
		},
		{
			name: "presupuesto menor que la suma de mínimos",
			debts: []Debt{
				{ID: "a", Balance: pesos(1000), MinPayment: pesos(100)},
				{ID: "b", Balance: pesos(1000), MinPayment: pesos(150)},
			},
			budget:        pesos(200),
			strategy:      Avalanche,
			wantErr:       ErrBudgetBelowMinimums,
			errMustMentio: "250.00",
		},
		{
			name:     "el interés supera al presupuesto: la deuda nunca baja",
			debts:    []Debt{{ID: "a", Balance: pesos(100_000), Rate: 10 * pct1}},
			budget:   pesos(9_000), // interés del mes: $10.000
			strategy: Avalanche,
			wantErr:  ErrInterestExceedsBudget,
		},
		{
			name: "diverge más adelante: los mínimos se van a una deuda sin interés",
			// Mes 1: interés 100 < presupuesto 101, pero la de 10 % crece
			// mientras se paga la otra, y al final el interés supera los 101.
			debts: []Debt{
				{ID: "cara", Balance: pesos(1000), Rate: 10 * pct1},
				{ID: "gratis", Balance: pesos(100), MinPayment: pesos(50)},
			},
			budget:   pesos(101),
			strategy: Avalanche,
			wantErr:  ErrInterestExceedsBudget,
		},
		{name: "sin presupuesto", debts: []Debt{{ID: "a", Balance: 1}}, budget: 0, strategy: Avalanche, wantErr: ErrInvalidInput},
		{name: "saldo negativo", debts: []Debt{{ID: "a", Balance: -1}}, budget: 1, strategy: Avalanche, wantErr: ErrInvalidInput},
		{name: "tasa negativa", debts: []Debt{{ID: "a", Balance: 1, Rate: -1}}, budget: 1, strategy: Avalanche, wantErr: ErrInvalidInput},
		{name: "IDs repetidos", debts: []Debt{{ID: "a", Balance: 1}, {ID: "a", Balance: 1}}, budget: 2, strategy: Avalanche, wantErr: ErrInvalidInput},
		{name: "sin deudas", debts: nil, budget: 1, strategy: Avalanche, wantErr: ErrInvalidInput},
		{name: "estrategia desconocida", debts: []Debt{{ID: "a", Balance: 1}}, budget: 1, strategy: Strategy(9), wantErr: ErrInvalidInput},
		{name: "saldo total absurdo", debts: []Debt{{ID: "a", Balance: MaxTotal}, {ID: "b", Balance: 1}}, budget: 1, strategy: Avalanche, wantErr: ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := Simulate(tt.debts, tt.budget, tt.strategy)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				if tt.errMustMentio != "" && !strings.Contains(err.Error(), tt.errMustMentio) {
					t.Errorf("el error %q debería mencionar %q", err, tt.errMustMentio)
				}
				return
			}
			if got := len(plan.Months); got != tt.wantMonths {
				t.Errorf("meses = %d, want %d", got, tt.wantMonths)
			}
			if plan.TotalInterest != tt.wantInterest {
				t.Errorf("interés = %s, want %s", plan.TotalInterest, tt.wantInterest)
			}
			for i, want := range tt.wantPayoffs {
				if got := plan.Debts[i].PayoffMonth; got != want {
					t.Errorf("deuda %s: se salda en el mes %d, want %d", plan.Debts[i].ID, got, want)
				}
			}
		})
	}
}

// Ejemplo trabajado a mano: dos deudas, se ve que avalancha ataca la cara
// y bola de nieve la chica, y que avalancha paga menos interés.
func TestCompareWorkedExample(t *testing.T) {
	debts := []Debt{
		{ID: "tarjeta", Balance: pesos(300_000), MinPayment: pesos(15_000), Rate: 8 * pct1},
		{ID: "prestamo", Balance: pesos(100_000), MinPayment: pesos(10_000), Rate: 4 * pct1},
	}
	c, err := Compare(debts, pesos(60_000))
	if err != nil {
		t.Fatal(err)
	}
	av, sb := c.Avalanche, c.Snowball

	// Mes 1, avalancha: intereses 24.000 + 4.000; mínimos 15.000 + 10.000;
	// el excedente de 35.000 va a la tarjeta (8 %).
	m1 := av.Months[0].Payments
	if m1[0].Interest != pesos(24_000) || m1[0].Paid != pesos(50_000) || m1[0].Balance != pesos(274_000) {
		t.Errorf("avalancha mes 1 tarjeta = %+v", m1[0])
	}
	if m1[1].Paid != pesos(10_000) || m1[1].Balance != pesos(94_000) {
		t.Errorf("avalancha mes 1 préstamo = %+v", m1[1])
	}
	// Bola de nieve: el excedente va al préstamo (saldo menor).
	s1 := sb.Months[0].Payments
	if s1[1].Paid != pesos(45_000) || s1[0].Paid != pesos(15_000) {
		t.Errorf("bola de nieve mes 1 = %+v", s1)
	}
	if sb.Debts[1].PayoffMonth >= av.Debts[1].PayoffMonth {
		t.Errorf("bola de nieve debería saldar primero el préstamo: %d vs %d", sb.Debts[1].PayoffMonth, av.Debts[1].PayoffMonth)
	}
	if c.InterestSaved <= 0 || c.InterestSaved != sb.TotalInterest-av.TotalInterest {
		t.Errorf("ahorro = %s (av %s, sb %s)", c.InterestSaved, av.TotalInterest, sb.TotalInterest)
	}
	if av.TotalPaid != pesos(400_000)+av.TotalInterest {
		t.Errorf("total pagado = %s, want saldo + interés", av.TotalPaid)
	}
}

func TestPriorityTieBreaks(t *testing.T) {
	debts := []Debt{
		{ID: "a", Balance: pesos(500), Rate: pct1},
		{ID: "b", Balance: pesos(300), Rate: pct1},
		{ID: "c", Balance: pesos(300), Rate: 2 * pct1},
	}
	ids := func(order []int) string {
		var s []string
		for _, i := range order {
			s = append(s, debts[i].ID)
		}
		return strings.Join(s, ",")
	}
	// Avalancha: mayor tasa; empate -> menor saldo; empate -> orden de entrada.
	if got := ids(priority(debts, Avalanche)); got != "c,b,a" {
		t.Errorf("avalancha = %s, want c,b,a", got)
	}
	// Bola de nieve: menor saldo; empate -> mayor tasa.
	if got := ids(priority(debts, Snowball)); got != "c,b,a" {
		t.Errorf("bola de nieve = %s, want c,b,a", got)
	}
}

func TestMinViableBudgetExplainsDivergence(t *testing.T) {
	// El caso "diverge más adelante" de la tabla: con $101 no alcanza.
	debts := []Debt{
		{ID: "cara", Balance: pesos(1000), Rate: 10 * pct1},
		{ID: "gratis", Balance: pesos(100), MinPayment: pesos(50)},
	}
	b, err := MinViableBudget(debts, Avalanche)
	if err != nil {
		t.Fatal(err)
	}
	if b <= pesos(101) {
		t.Fatalf("mínimo viable %s, debería ser más de $101", b)
	}
	if _, err := Simulate(debts, b, Avalanche); err != nil {
		t.Fatalf("con el mínimo viable falla: %v", err)
	}
	t.Logf("presupuesto mínimo viable: $%s", b)
}
