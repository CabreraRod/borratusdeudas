package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
	"github.com/CabreraRod/borratusdeudas/backend/internal/planner"
)

const (
	maxOfertaBody = 4 << 10
	maxOfertas    = 3
)

type ofertaRequest struct {
	Deuda   string            `json:"deuda"`
	Ofertas []ofertaItemInput `json:"ofertas"`
}

type ofertaItemInput struct {
	Anticipo   string `json:"anticipo"`
	Cuotas     int    `json:"cuotas"`
	ValorCuota string `json:"valorCuota"`
}

type ofertaResponse struct {
	DeudaCentavos money.Cents  `json:"deudaCentavos"`
	Ofertas       []ofertaJSON `json:"ofertas"` // en el orden del pedido
}

type ofertaJSON struct {
	TotalCentavos money.Cents `json:"totalCentavos"`
	// DiferenciaCentavos: total menos deuda. Positivo es interés; negativo, quita.
	DiferenciaCentavos money.Cents `json:"diferenciaCentavos"`
	CuotasCubrenDeuda  int         `json:"cuotasCubrenDeuda"`
	TNA                float64     `json:"tna"` // %
	TEA                float64     `json:"tea"` // %, comparable con un CFT
}

func (s *server) postOferta(w http.ResponseWriter, r *http.Request) {
	invalid := func(code, msg string) {
		s.metrics.Ofertas.WithLabelValues("invalido").Inc()
		writeError(w, http.StatusBadRequest, code, msg)
	}
	var req ofertaRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxOfertaBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		invalid("pedido_invalido", "No pudimos leer los datos de la oferta.")
		return
	}
	if len(req.Ofertas) == 0 || len(req.Ofertas) > maxOfertas {
		invalid("dato_invalido", fmt.Sprintf("Cargá entre 1 y %d ofertas.", maxOfertas))
		return
	}
	debt, err := parsePesos("deuda", req.Deuda)
	if err != nil {
		invalid("dato_invalido", err.Error())
		return
	}
	resp := ofertaResponse{DeudaCentavos: debt, Ofertas: make([]ofertaJSON, len(req.Ofertas))}
	for i, in := range req.Ofertas {
		res, err := in.evaluate(debt)
		if err != nil {
			invalid("dato_invalido", fmt.Sprintf("Oferta %d: %s.", i+1, strings.TrimPrefix(err.Error(), planner.ErrInvalidInput.Error()+": ")))
			return
		}
		resp.Ofertas[i] = ofertaJSON{
			TotalCentavos:      res.Total,
			DiferenciaCentavos: res.Extra,
			CuotasCubrenDeuda:  res.CoverDebt,
			TNA:                res.Rate.NominalAnnualPercent(),
			TEA:                res.Rate.EffectiveAnnualPercent(),
		}
	}
	s.metrics.Ofertas.WithLabelValues("ok").Inc()
	writeJSON(w, http.StatusOK, resp)
}

func (in ofertaItemInput) evaluate(debt money.Cents) (planner.OfferResult, error) {
	up, err := parsePesos("anticipo", in.Anticipo)
	if err != nil {
		return planner.OfferResult{}, err
	}
	installment, err := parsePesos("valor de la cuota", in.ValorCuota)
	if err != nil {
		return planner.OfferResult{}, err
	}
	return planner.EvaluateOffer(debt, planner.Offer{Upfront: up, Installments: in.Cuotas, Installment: installment})
}
