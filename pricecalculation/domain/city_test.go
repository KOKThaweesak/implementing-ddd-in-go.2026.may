package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"implementing-ddd-in-go/pricecalculation/domain"
)

func TestFractionPricingRepository_GetPriceForGreenWaste_Pineville(t *testing.T) {
	repo := domain.NewFractionPricingRepository()
	city, _ := domain.NewCityFromString(domain.PinevilleCityName)

	price, err := repo.GetPriceForFraction(city, domain.GreenWaste)

	assert.NoError(t, err)
	assert.Equal(t, 0.1, price.Amount())
}

func TestFractionPricingRepository_GetPriceForConstructionWaste_Pineville(t *testing.T) {
	repo := domain.NewFractionPricingRepository()
	city, _ := domain.NewCityFromString(domain.PinevilleCityName)

	price, err := repo.GetPriceForFraction(city, domain.ConstructionWaste)

	assert.NoError(t, err)
	assert.Equal(t, 0.15, price.Amount())
}

func TestFractionPricingRepository_GetPriceForGreenWaste_OakCity(t *testing.T) {
	repo := domain.NewFractionPricingRepository()
	city, _ := domain.NewCityFromString(domain.OakCityCityName)

	price, err := repo.GetPriceForFraction(city, domain.GreenWaste)

	assert.NoError(t, err)
	assert.Equal(t, 0.08, price.Amount())
}

func TestFractionPricingRepository_GetPriceForConstructionWaste_OakCity(t *testing.T) {
	repo := domain.NewFractionPricingRepository()
	city, _ := domain.NewCityFromString(domain.OakCityCityName)

	price, err := repo.GetPriceForFraction(city, domain.ConstructionWaste)

	assert.NoError(t, err)
	assert.Equal(t, 0.19, price.Amount())
}

func TestCityCreation_Pineville(t *testing.T) {
	city, err := domain.NewCityFromString(domain.PinevilleCityName)

	assert.NoError(t, err)
	assert.Equal(t, domain.PinevilleCityName, city.Name())
}

func TestCityCreation_OakCity(t *testing.T) {
	city, err := domain.NewCityFromString(domain.OakCityCityName)

	assert.NoError(t, err)
	assert.Equal(t, domain.OakCityCityName, city.Name())
}

func TestCityCreation_UnknownCity(t *testing.T) {
	_, err := domain.NewCityFromString("UnknownCity")

	assert.Error(t, err)
	assert.Equal(t, domain.ErrUnknownCity, err)
}
