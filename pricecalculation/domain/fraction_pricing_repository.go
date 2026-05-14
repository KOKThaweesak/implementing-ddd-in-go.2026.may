package domain

type FractionPricingRepository struct {
	cityPrices map[string]map[string]Price
}

func NewFractionPricingRepository() FractionPricingRepository {
	return FractionPricingRepository{
		cityPrices: map[string]map[string]Price{
			PinevilleCityName: {
				GreenWaste:        NewPriceFromUSDcents(10),
				ConstructionWaste: NewPriceFromUSDcents(15),
			},
			OakCityCityName: {
				GreenWaste:        NewPriceFromUSDcents(8),
				ConstructionWaste: NewPriceFromUSDcents(19),
			},
		},
	}
}

func (r FractionPricingRepository) GetPriceForFraction(city City, fractionType string) (Price, error) {
	cityPrices, ok := r.cityPrices[city.Name()]
	if !ok {
		return Price{}, ErrUnknownCity
	}

	price, ok := cityPrices[fractionType]
	if !ok {
		return Price{}, ErrUnknownFractionType
	}

	return price, nil
}
