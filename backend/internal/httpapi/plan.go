package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
	"github.com/CabreraRod/borratusdeudas/backend/internal/planner"
)

// --- Request ---
// Los montos llegan como texto en pesos ("150000.50" o "150000,50"): JSON no
// tiene decimales exactos, y no queremos pasar por float64.

type planRequest struct {
	Presupuesto string             `json:"presupuesto"`
	Deudas      []planDeudaRequest `json:"deudas"`
}

type planDeudaRequest struct {
	ID         string `json:"id"`
	Saldo      string `json:"saldo"`
	PagoMinimo string `json:"pagoMinimo"`
	Tasa       string `json:"tasa"`     // porcentaje: "120,5"
	TipoTasa   string `json:"tipoTasa"` // "TNA" | "TEA" | "CFT" | "TEM"
}

// --- Response ---

type planResponse struct {
	Avalancha               planJSON  `json:"avalancha"`
	BolaDeNieve             *planJSON `json:"bolaDeNieve"` // null si con ese presupuesto no cierra
	BolaDeNieveError        string    `json:"bolaDeNieveError,omitempty"`
	AhorroInteresesCentavos *int64    `json:"ahorroInteresesCentavos"`
}

type planJSON struct {
	Meses                    int             `json:"meses"`
	InteresesTotalesCentavos money.Cents     `json:"interesesTotalesCentavos"`
	PagadoTotalCentavos      money.Cents     `json:"pagadoTotalCentavos"`
	Deudas                   []planDeudaJSON `json:"deudas"`
	Prioridad                []string        `json:"prioridad"` // ids: a cuál va lo que sobra, en orden
	Cronograma               []planMesJSON   `json:"cronograma"`
}

type planDeudaJSON struct {
	ID                string      `json:"id"`
	MesSaldada        int         `json:"mesSaldada"`
	InteresesCentavos money.Cents `json:"interesesCentavos"`
	PagadoCentavos    money.Cents `json:"pagadoCentavos"`
}

type planMesJSON struct {
	Mes   int            `json:"mes"`
	Pagos []planPagoJSON `json:"pagos"`
}

type planPagoJSON struct {
	ID              string      `json:"id"`
	InteresCentavos money.Cents `json:"interesCentavos"`
	PagoCentavos    money.Cents `json:"pagoCentavos"`
	SaldoCentavos   money.Cents `json:"saldoCentavos"`
}

const maxPlanBody = 64 << 10

// Pesos: hasta 15 dígitos enteros y como mucho 2 decimales, con punto o coma.
// Se rechaza "150.000" (¿ciento cincuenta mil o ciento cincuenta?) en vez de
// adivinar.
var pesosRe = regexp.MustCompile(`^\d{1,15}([.,]\d{1,2})?$`)

func parsePesos(field, s string) (money.Cents, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	if !pesosRe.MatchString(s) {
		return 0, fmt.Errorf("%s: escribí el monto solo con números y hasta 2 decimales, sin separador de miles (ej: 150000,50)", field)
	}
	v, err := money.ParseDecimal(strings.Replace(s, ",", ".", 1), 2)
	if err != nil {
		return 0, fmt.Errorf("%s: monto inválido", field)
	}
	return money.Cents(v), nil
}

func parseRateKind(s string) (planner.RateKind, bool) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "TNA":
		return planner.TNA, true
	case "TEA", "CFT", "CFTEA":
		return planner.TEA, true
	case "TEM":
		return planner.TEM, true
	}
	return 0, false
}

func (req planRequest) toDomain() ([]planner.Debt, money.Cents, error) {
	budget, err := parsePesos("presupuesto", req.Presupuesto)
	if err != nil {
		return nil, 0, err
	}
	debts := make([]planner.Debt, 0, len(req.Deudas))
	for i, d := range req.Deudas {
		name := d.ID
		if name == "" {
			name = fmt.Sprintf("deuda %d", i+1)
		}
		if len(d.ID) > 64 {
			return nil, 0, fmt.Errorf("%s: el id es demasiado largo", name)
		}
		saldo, err := parsePesos(name+": saldo", d.Saldo)
		if err != nil {
			return nil, 0, err
		}
		minimo, err := parsePesos(name+": pago mínimo", d.PagoMinimo)
		if err != nil {
			return nil, 0, err
		}
		kind, ok := parseRateKind(d.TipoTasa)
		if !ok {
			return nil, 0, fmt.Errorf("%s: tipo de tasa tiene que ser TNA, TEA, CFT o TEM", name)
		}
		rate, err := planner.ParseRate(kind, d.Tasa)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: la tasa tiene que ser un porcentaje, por ejemplo 120,5", name)
		}
		debts = append(debts, planner.Debt{ID: d.ID, Balance: saldo, MinPayment: minimo, Rate: rate})
	}
	return debts, budget, nil
}

func toPlanJSON(p planner.Plan) planJSON {
	out := planJSON{
		Meses:                    len(p.Months),
		InteresesTotalesCentavos: p.TotalInterest,
		PagadoTotalCentavos:      p.TotalPaid,
		Deudas:                   make([]planDeudaJSON, len(p.Debts)),
		Prioridad:                make([]string, len(p.Priority)),
		Cronograma:               make([]planMesJSON, len(p.Months)),
	}
	for i, d := range p.Priority {
		out.Prioridad[i] = p.Debts[d].ID
	}
	for i, d := range p.Debts {
		out.Deudas[i] = planDeudaJSON{ID: d.ID, MesSaldada: d.PayoffMonth, InteresesCentavos: d.InterestPaid, PagadoCentavos: d.TotalPaid}
	}
	for m, month := range p.Months {
		pagos := make([]planPagoJSON, len(month.Payments))
		for i, pay := range month.Payments {
			pagos[i] = planPagoJSON{ID: p.Debts[i].ID, InteresCentavos: pay.Interest, PagoCentavos: pay.Paid, SaldoCentavos: pay.Balance}
		}
		out.Cronograma[m] = planMesJSON{Mes: m + 1, Pagos: pagos}
	}
	return out
}

func (s *server) postPlan(w http.ResponseWriter, r *http.Request) {
	var req planRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPlanBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		s.metrics.Planes.WithLabelValues("invalido").Inc()
		writeError(w, http.StatusBadRequest, "pedido_invalido", "No pudimos leer los datos del plan.")
		return
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		writeError(w, http.StatusBadRequest, "pedido_invalido", "No pudimos leer los datos del plan.")
		return
	}
	debts, budget, err := req.toDomain()
	if err != nil {
		s.metrics.Planes.WithLabelValues("invalido").Inc()
		writeError(w, http.StatusBadRequest, "dato_invalido", err.Error())
		return
	}

	av, err := planner.Simulate(debts, budget, planner.Avalanche)
	if err != nil {
		s.planError(w, debts, err)
		return
	}
	resp := planResponse{Avalancha: toPlanJSON(av)}
	if sb, err := planner.Simulate(debts, budget, planner.Snowball); err == nil {
		j := toPlanJSON(sb)
		resp.BolaDeNieve = &j
		saved := int64(sb.TotalInterest - av.TotalInterest)
		resp.AhorroInteresesCentavos = &saved
	} else {
		// Puede pasar: con el mismo presupuesto, bola de nieve deja crecer la
		// deuda cara y no cierra. Igual mostramos avalancha.
		resp.BolaDeNieveError = err.Error()
	}
	s.metrics.Planes.WithLabelValues("ok").Inc()
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) planError(w http.ResponseWriter, debts []planner.Debt, err error) {
	switch {
	case errors.Is(err, planner.ErrInvalidInput):
		s.metrics.Planes.WithLabelValues("invalido").Inc()
		writeError(w, http.StatusBadRequest, "dato_invalido", strings.TrimPrefix(err.Error(), "planner: "))
	case errors.Is(err, planner.ErrBudgetBelowMinimums), errors.Is(err, planner.ErrInterestExceedsBudget), errors.Is(err, planner.ErrTooLong):
		s.metrics.Planes.WithLabelValues("presupuesto_insuficiente").Inc()
		apiErr := apiError{Code: "presupuesto_insuficiente", Message: err.Error()}
		if minBudget, mErr := planner.MinViableBudget(debts, planner.Avalanche); mErr == nil {
			v := int64(minBudget)
			apiErr.PresupuestoMinimoCentavos = &v
			apiErr.Message += fmt.Sprintf(". Para salir de la deuda necesitás al menos $%s por mes", minBudget)
		}
		writeJSON(w, http.StatusUnprocessableEntity, errorBody{Error: apiErr})
	default:
		s.log.Error("plan: error inesperado", "error", err)
		writeError(w, http.StatusInternalServerError, "error_interno", "Ocurrió un error inesperado.")
	}
}
