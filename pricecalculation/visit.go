package pricecalculation

type DroppedFraction struct {
	amountDropped int
	fractionType  string
}

func NewDroppedFraction(amountDropped int, fractionType string) DroppedFraction {
	return DroppedFraction{amountDropped: amountDropped, fractionType: fractionType}
}

func (f DroppedFraction) Price() Price {
	usd, _ := NewCurrency("USD")
	switch f.fractionType {
	case "Green waste":
		p, _ := NewPrice(float64(f.amountDropped)*0.1, usd)
		return p
	case "Construction waste":
		p, _ := NewPrice(float64(f.amountDropped)*0.15, usd)
		return p
	default:
		p, _ := NewPrice(0, usd)
		return p
	}
}

type Visit struct {
	personID         string
	visitID          string
	droppedFractions []DroppedFraction
}

func NewVisit(personID, visitID string, droppedFractions []DroppedFraction) Visit {
	return Visit{personID: personID, visitID: visitID, droppedFractions: droppedFractions}
}
