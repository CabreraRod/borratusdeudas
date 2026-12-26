// Package planner arma planes de pago de deudas, mes a mes, con dos
// estrategias: avalancha (primero la tasa más alta: es la que menos interés
// paga) y bola de nieve (primero el saldo más chico: da victorias rápidas).
//
// Es lógica pura: sin IO, sin reloj, sin float salvo en la conversión de
// tasas efectivas (ver ParseRate). Todos los montos están en centavos.
//
// Modelo de cada mes, en este orden:
//
//  1. Cada deuda abierta suma su interés del mes (redondeado al centavo).
//  2. Se paga el mínimo de cada deuda (o el saldo, si es menor).
//  3. Lo que sobra del presupuesto va a la deuda prioritaria; si la salda,
//     el resto pasa a la siguiente. Al saldarse una deuda, su mínimo queda
//     libre y se suma al excedente de los meses siguientes.
package planner

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

const (
	// MaxMonths corta planes que no tienen sentido práctico (50 años).
	MaxMonths = 600
	// MaxDebts acota la entrada.
	MaxDebts = 50
	// MaxTotal: suma máxima de saldos ($10 billones). Junto con el tope de
	// tasas garantiza que el cálculo de interés no desborde.
	MaxTotal money.Cents = 1_000_000_000_000_000
)

var (
	ErrInvalidInput = errors.New("planner: datos inválidos")
	// ErrBudgetBelowMinimums: no alcanza ni para los pagos mínimos.
	ErrBudgetBelowMinimums = errors.New("planner: el presupuesto no cubre los pagos mínimos")
	// ErrInterestExceedsBudget: en algún mes el interés total iguala o supera
	// el presupuesto, así que la deuda deja de bajar. Ver MinViableBudget.
	ErrInterestExceedsBudget = errors.New("planner: el interés supera al presupuesto")
	// ErrTooLong: el plan tardaría más de MaxMonths.
	ErrTooLong = errors.New("planner: el plan tarda demasiado")
)

// BudgetError da los números para un mensaje claro al usuario.
type BudgetError struct {
	Kind     error       // ErrBudgetBelowMinimums | ErrInterestExceedsBudget | ErrTooLong
	Budget   money.Cents // lo que el usuario puede pagar por mes
	Required money.Cents // mínimos o interés del mes, según Kind
	Month    int         // mes en que se detectó (1 = primero)
}

func (e *BudgetError) Error() string {
	switch {
	case errors.Is(e.Kind, ErrBudgetBelowMinimums):
		return fmt.Sprintf("tu presupuesto de $%s no alcanza para los pagos mínimos, que suman $%s", e.Budget, e.Required)
	case errors.Is(e.Kind, ErrInterestExceedsBudget):
		return fmt.Sprintf("en el mes %d el interés ($%s) supera a tu presupuesto de $%s: la deuda no bajaría", e.Month, e.Required, e.Budget)
	default:
		return fmt.Sprintf("con $%s por mes el plan tardaría más de %d meses", e.Budget, MaxMonths)
	}
}

func (e *BudgetError) Is(target error) bool { return target == e.Kind }

// Debt es una deuda tal como la carga el usuario.
type Debt struct {
	ID         string // lo define el cliente; único dentro del plan
	Balance    money.Cents
	MinPayment money.Cents // 0 si no tiene mínimo
	Rate       MonthlyRate
}

type Strategy uint8

const (
	Avalanche Strategy = iota + 1 // mayor tasa primero
	Snowball                      // menor saldo primero
)

func (s Strategy) String() string {
	switch s {
	case Avalanche:
		return "avalancha"
	case Snowball:
		return "bola_de_nieve"
	}
	return fmt.Sprintf("Strategy(%d)", uint8(s))
}

// Plan es el cronograma de una estrategia.
type Plan struct {
	Strategy Strategy
	Months   []Month      // Months[0] es el mes 1; len = meses hasta deuda cero
	Debts    []DebtResult // en el orden de entrada
	// Priority: índices de Debts en el orden en que reciben el excedente. No es
	// el orden en que se terminan: una deuda chica y barata puede saldarse
	// antes con solo pagar su mínimo.
	Priority      []int
	TotalInterest money.Cents
	TotalPaid     money.Cents
}

// Month tiene un Payment por deuda, en el orden de entrada.
type Month struct {
	Payments []Payment
}

type Payment struct {
	Interest money.Cents // interés sumado este mes
	Paid     money.Cents // lo que se pagó este mes
	Balance  money.Cents // saldo al cierre del mes
}

type DebtResult struct {
	ID           string
	PayoffMonth  int // mes en que queda en cero; 0 si ya estaba saldada
	InterestPaid money.Cents
	TotalPaid    money.Cents
}

// Simulate arma el plan de una estrategia.
func Simulate(debts []Debt, budget money.Cents, s Strategy) (Plan, error) {
	if err := validate(debts, budget, s); err != nil {
		return Plan{}, err
	}
	n := len(debts)
	bal := make([]money.Cents, n)
	plan := Plan{Strategy: s, Debts: make([]DebtResult, n)}
	for i, d := range debts {
		bal[i] = d.Balance
		plan.Debts[i].ID = d.ID
	}

	// Chequeo de mínimos con los números del mes 1. Después nunca suben: una
	// deuda que pagó su mínimo entero sigue pagando a lo sumo ese mínimo, y
	// una que pagó menos (saldo < mínimo) quedó saldada.
	var minNeed money.Cents
	for i, d := range debts {
		if bal[i] > 0 {
			minNeed += min(d.MinPayment, bal[i]+d.Rate.Interest(bal[i]))
		}
	}
	if budget < minNeed {
		return Plan{}, &BudgetError{Kind: ErrBudgetBelowMinimums, Budget: budget, Required: minNeed, Month: 1}
	}

	order := priority(debts, s)
	plan.Priority = order
	for month := 1; anyOpen(bal); month++ {
		if month > MaxMonths {
			return Plan{}, &BudgetError{Kind: ErrTooLong, Budget: budget, Month: month}
		}
		pays := make([]Payment, n)

		// 1. Interés.
		var interest money.Cents
		for i, d := range debts {
			if bal[i] > 0 {
				it := d.Rate.Interest(bal[i])
				pays[i].Interest = it
				bal[i] += it
				interest += it
			}
		}
		// Si el interés del mes se come todo el presupuesto, el saldo total
		// no baja: el plan no termina nunca.
		if interest >= budget {
			return Plan{}, &BudgetError{Kind: ErrInterestExceedsBudget, Budget: budget, Required: interest, Month: month}
		}

		avail := budget
		pay := func(i int, amount money.Cents) {
			pays[i].Paid += amount
			bal[i] -= amount
			avail -= amount
		}
		// 2. Mínimos.
		for i, d := range debts {
			if bal[i] > 0 {
				pay(i, min(d.MinPayment, bal[i]))
			}
		}
		// 3. Excedente, en orden de prioridad.
		for _, i := range order {
			if avail == 0 {
				break
			}
			if bal[i] > 0 {
				pay(i, min(avail, bal[i]))
			}
		}

		for i := range debts {
			pays[i].Balance = bal[i]
			r := &plan.Debts[i]
			r.InterestPaid += pays[i].Interest
			r.TotalPaid += pays[i].Paid
			if bal[i] == 0 && r.PayoffMonth == 0 && pays[i].Paid > 0 {
				r.PayoffMonth = month
			}
			plan.TotalInterest += pays[i].Interest
			plan.TotalPaid += pays[i].Paid
		}
		plan.Months = append(plan.Months, Month{Payments: pays})
	}
	return plan, nil
}

func validate(debts []Debt, budget money.Cents, s Strategy) error {
	if s != Avalanche && s != Snowball {
		return fmt.Errorf("%w: estrategia %v", ErrInvalidInput, s)
	}
	if len(debts) == 0 || len(debts) > MaxDebts {
		return fmt.Errorf("%w: hace falta entre 1 y %d deudas", ErrInvalidInput, MaxDebts)
	}
	if budget <= 0 || budget > MaxTotal {
		return fmt.Errorf("%w: el presupuesto mensual tiene que ser mayor a cero", ErrInvalidInput)
	}
	seen := make(map[string]bool, len(debts))
	var total money.Cents
	for _, d := range debts {
		if seen[d.ID] {
			return fmt.Errorf("%w: deuda %q repetida", ErrInvalidInput, d.ID)
		}
		seen[d.ID] = true
		if d.Balance < 0 || d.MinPayment < 0 || d.Rate < 0 {
			return fmt.Errorf("%w: deuda %q con valores negativos", ErrInvalidInput, d.ID)
		}
		if d.Balance > MaxTotal-total || d.MinPayment > MaxTotal {
			return fmt.Errorf("%w: montos demasiado grandes", ErrInvalidInput)
		}
		if d.Rate > maxMonthlyRate {
			return fmt.Errorf("%w: deuda %q con tasa demasiado alta", ErrInvalidInput, d.ID)
		}
		total += d.Balance
	}
	return nil
}

// maxMonthlyRate: 10.000 % nominal anual / 12, el tope de ParseRate.
const maxMonthlyRate = MonthlyRate(maxAnnualPercent * RateScale / 100 / 12)

// priority devuelve los índices en el orden en que reciben el excedente.
// El orden se fija al inicio y no cambia durante el plan.
func priority(debts []Debt, s Strategy) []int {
	idx := make([]int, len(debts))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(a, b int) int {
		da, db := debts[a], debts[b]
		if s == Avalanche {
			// Mayor tasa primero; empate: menor saldo.
			return cmp.Or(cmp.Compare(db.Rate, da.Rate), cmp.Compare(da.Balance, db.Balance))
		}
		// Menor saldo primero; empate: mayor tasa.
		return cmp.Or(cmp.Compare(da.Balance, db.Balance), cmp.Compare(db.Rate, da.Rate))
	})
	return idx
}

func anyOpen(bal []money.Cents) bool {
	return slices.ContainsFunc(bal, func(b money.Cents) bool { return b > 0 })
}

// Comparison junta las dos estrategias para mostrarlas lado a lado.
type Comparison struct {
	Avalanche Plan
	Snowball  Plan
	// InterestSaved: cuánto interés se ahorra con avalancha frente a bola de
	// nieve (>= 0 en la práctica; ver los property tests).
	InterestSaved money.Cents
}

// Compare simula ambas estrategias. Si alguna falla, devuelve ese error.
func Compare(debts []Debt, budget money.Cents) (Comparison, error) {
	av, err := Simulate(debts, budget, Avalanche)
	if err != nil {
		return Comparison{}, err
	}
	sb, err := Simulate(debts, budget, Snowball)
	if err != nil {
		return Comparison{}, err
	}
	return Comparison{Avalanche: av, Snowball: sb, InterestSaved: sb.TotalInterest - av.TotalInterest}, nil
}

// MinViableBudget busca el presupuesto mensual más chico con el que la
// estrategia salda todo en MaxMonths o menos. Sirve para el mensaje "con
// tu presupuesto no alcanza: necesitás al menos $X por mes".
//
// Hace búsqueda binaria entre los mínimos del mes 1 (cota inferior) y el
// total adeudado más el interés del mes 1 (con eso se paga todo en un mes).
// Son ~50 simulaciones en el peor caso. El resultado cumple que Simulate
// funciona con él y falla con un centavo menos.
func MinViableBudget(debts []Debt, s Strategy) (money.Cents, error) {
	if err := validate(debts, 1, s); err != nil {
		return 0, err
	}
	var lo, hi money.Cents // lo: no viable (o 0); hi: viable
	for _, d := range debts {
		if d.Balance > 0 {
			it := d.Rate.Interest(d.Balance)
			lo += min(d.MinPayment, d.Balance+it)
			hi += d.Balance + it
		}
	}
	if hi == 0 {
		return 0, nil // no hay nada que pagar
	}
	if lo > 0 {
		lo-- // queremos lo estrictamente no viable
	}
	viable := func(b money.Cents) bool {
		_, err := Simulate(debts, b, s)
		return err == nil
	}
	if lo > 0 && viable(lo) {
		return lo, nil
	}
	for hi-lo > 1 {
		mid := lo + (hi-lo)/2
		if viable(mid) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi, nil
}
