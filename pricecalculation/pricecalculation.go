package pricecalculation

import (
	"time"

	"implementing-ddd-in-go/pricecalculation/domain"
)

type CalculatedPrice struct {
	PersonID      string
	VisitID       string
	PriceAmount   float64
	PriceCurrency string
}

func CalculatePrice(visit Visit) CalculatedPrice {
	var total domain.Price
	for _, df := range visit.droppedFractions {
		total = total.Add(df.CalculatePrice())
	}
	return CalculatedPrice{
		PersonID:      visit.personID,
		VisitID:       visit.visitID,
		PriceAmount:   total.Amount(),
		PriceCurrency: total.Currency(),
	}
}

func CalculatePriceForVisitorCity(visit Visit) CalculatedPrice {
	pricingRepo := domain.NewFractionPricingRepository()
	city, err := domain.NewCityFromString(visit.visitor.City())
	if err != nil {
		// Fallback to default pricing if city is unknown
		return CalculatePrice(visit)
	}

	var total domain.Price
	for _, df := range visit.droppedFractions {
		price, err := pricingRepo.GetPriceForFraction(city, df.FractionType.Name)
		if err != nil {
			// Fallback to default pricing if fraction type is unknown
			price = df.FractionType.Price
		}
		fractionPrice := price.Times(df.Weight.Amount())
		total = total.Add(fractionPrice)
	}

	return CalculatedPrice{
		PersonID:      visit.personID,
		VisitID:       visit.visitID,
		PriceAmount:   total.Amount(),
		PriceCurrency: total.Currency(),
	}
}

// CalculatePriceWithAdditionalFee calculates price with context-aware additional fee for 3+ drops in same month
func CalculatePriceWithAdditionalFee(visit Visit, ctx *Context, visitDate time.Time) CalculatedPrice {
	// Record the dropped visit
	ctx.RecordDroppedVisit(visit.personID, visitDate)

	// Calculate base price
	calculatedPrice := CalculatePrice(visit)

	// Check if additional fee should be applied
	if ctx.ShouldApplyAdditionalFee(visit.personID, visitDate) {
		// Apply 5% surcharge
		basePrice := domain.NewPriceFromUSDcents(uint(calculatedPrice.PriceAmount * 100))
		surchargedPrice := basePrice.ApplySurcharge(5.0)
		calculatedPrice.PriceAmount = surchargedPrice.Amount()
	}

	return calculatedPrice
}

// CalculatePriceForVisitorCityWithAdditionalFee calculates city-aware price with context-aware additional fee
func CalculatePriceForVisitorCityWithAdditionalFee(visit Visit, ctx *Context, visitDate time.Time) CalculatedPrice {
	// Record the dropped visit
	ctx.RecordDroppedVisit(visit.personID, visitDate)

	// Calculate base price with city awareness
	calculatedPrice := CalculatePriceForVisitorCity(visit)

	// Check if additional fee should be applied
	if ctx.ShouldApplyAdditionalFee(visit.personID, visitDate) {
		// Apply 5% surcharge
		basePrice := domain.NewPriceFromUSDcents(uint(calculatedPrice.PriceAmount * 100))
		surchargedPrice := basePrice.ApplySurcharge(5.0)
		calculatedPrice.PriceAmount = surchargedPrice.Amount()
	}

	return calculatedPrice
}
