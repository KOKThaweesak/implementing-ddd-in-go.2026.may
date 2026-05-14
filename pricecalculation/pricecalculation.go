package pricecalculation

import "implementing-ddd-in-go/pricecalculation/domain"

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
