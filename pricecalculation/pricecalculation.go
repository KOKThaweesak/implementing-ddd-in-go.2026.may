package pricecalculation

type CalculatedPrice struct {
	PersonID      string
	VisitID       string
	PriceAmount   float64
	PriceCurrency string
}

func CalculatePrice(visit Visit) CalculatedPrice {
	usd, _ := NewCurrency("USD")
	total, _ := NewPrice(0, usd)
	for _, f := range visit.droppedFractions {
		total, _ = total.Add(f.Price())
	}
	return CalculatedPrice{
		PersonID:      visit.personID,
		VisitID:       visit.visitID,
		PriceAmount:   total.Amount(),
		PriceCurrency: total.Currency().String(),
	}
}
