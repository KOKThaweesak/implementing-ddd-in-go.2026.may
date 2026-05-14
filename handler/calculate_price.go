package handler

import (
	"encoding/json"
	"net/http"

	"implementing-ddd-in-go/pricecalculation"
	"implementing-ddd-in-go/pricecalculation/domain"
)

type calculatePriceRequest struct {
	PersonID         string            `json:"person_id"`
	VisitID          string            `json:"visit_id"`
	Date             string            `json:"date"`
	DroppedFractions []droppedFraction `json:"dropped_fractions"`
}

type droppedFraction struct {
	AmountDropped uint   `json:"amount_dropped"`
	FractionType  string `json:"fraction_type"`
}

type calculatePriceResponse struct {
	PersonID      string  `json:"person_id"`
	VisitID       string  `json:"visit_id"`
	PriceAmount   float64 `json:"price_amount"`
	PriceCurrency string  `json:"price_currency"`
}

func (h *Handler) CalculatePrice(w http.ResponseWriter, r *http.Request) {
	h.logger.Info().Msg("handling calculatePrice request")

	var req calculatePriceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error().Err(err).Msg("failed to decode request body")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var droppedFractions []domain.DroppedFraction
	for _, fraction := range req.DroppedFractions {
		fractionType, err := domain.NewFractionTypeFromString(fraction.FractionType)
		if err != nil {
			h.logger.Error().Msg(err.Error())
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		weight := domain.NewWeightFromKG(fraction.AmountDropped)
		droppedFraction := domain.NewDroppedFraction(fractionType, weight)
		droppedFractions = append(droppedFractions, droppedFraction)
	}

	var calculatedPrice pricecalculation.CalculatedPrice

	// Try to get visitor info for city-aware pricing
	if h.pricecalculationCtx != nil && h.pricecalculationCtx.GetVisitorByID != nil {
		visitor, err := h.pricecalculationCtx.GetVisitorByID(req.PersonID)
		if err != nil {
			h.logger.Error().Err(err).Str("person_id", req.PersonID).Msg("failed to get visitor")
			// Fall back to default pricing
			visit := pricecalculation.NewVisit(req.PersonID, req.VisitID, droppedFractions)
			calculatedPrice = pricecalculation.CalculatePrice(visit)
		} else {
			// Use city-aware pricing
			visit := pricecalculation.NewVisitWithVisitor(req.PersonID, req.VisitID, droppedFractions, visitor)
			calculatedPrice = pricecalculation.CalculatePriceForVisitorCity(visit)
		}
	} else {
		// Fall back to default pricing if context is not available
		visit := pricecalculation.NewVisit(req.PersonID, req.VisitID, droppedFractions)
		calculatedPrice = pricecalculation.CalculatePrice(visit)
	}

	resp := calculatePriceResponse{
		PersonID:      calculatedPrice.PersonID,
		VisitID:       calculatedPrice.VisitID,
		PriceAmount:   calculatedPrice.PriceAmount,
		PriceCurrency: calculatedPrice.PriceCurrency,
	}

	body, err := json.Marshal(resp)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to marshal response")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err = w.Write(body); err != nil {
		h.logger.Error().Err(err).Msg("failed to write response")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
