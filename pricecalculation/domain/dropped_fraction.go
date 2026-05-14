package domain

import "errors"

var ErrUnknownFractionType = errors.New("fraction type not known")

const ConstructionWaste = "Construction waste"
const GreenWaste = "Green waste"

var allowedFractionTypePrices = map[string]Price{
	"Green waste":        NewPriceFromUSDcents(10),
	"Construction waste": NewPriceFromUSDcents(15),
}

type FractionType struct {
	Name  string
	Price Price
}

func NewFractionTypeFromString(fractionType string) (FractionType, error) {
	if price, ok := allowedFractionTypePrices[fractionType]; ok {
		return FractionType{Name: fractionType, Price: price}, nil
	}
	return FractionType{}, ErrUnknownFractionType
}

type DroppedFraction struct {
	Weight       Weight
	FractionType FractionType
}

func NewDroppedFraction(fractionType FractionType, weight Weight) DroppedFraction {
	return DroppedFraction{FractionType: fractionType, Weight: weight}
}

func (df DroppedFraction) CalculatePrice() Price {
	return df.FractionType.Price.Times(df.Weight.Amount())
}
