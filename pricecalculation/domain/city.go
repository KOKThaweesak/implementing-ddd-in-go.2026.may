package domain

import "errors"

var ErrUnknownCity = errors.New("unknown city")

const PinevilleCityName = "Pineville"
const OakCityCityName = "Oak City"

var knownCities = map[string]bool{
	PinevilleCityName: true,
	OakCityCityName:   true,
}

type City struct {
	name string
}

func NewCityFromString(cityName string) (City, error) {
	if _, ok := knownCities[cityName]; !ok {
		return City{}, ErrUnknownCity
	}
	return City{name: cityName}, nil
}

func (c City) Name() string {
	return c.name
}

func (c City) Equals(other City) bool {
	return c.name == other.name
}
