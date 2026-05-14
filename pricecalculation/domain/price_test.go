package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"implementing-ddd-in-go/pricecalculation/domain"
)

func TestNewPrice_ValidPrice(t *testing.T) {
	price := domain.NewPriceFromUSDcents(735)

	assert.Equal(t, 7.35, price.Amount())
	assert.Equal(t, "USD", price.Currency())
}

func TestPrice_Equals_SameAmount(t *testing.T) {
	a := domain.NewPriceFromUSDcents(735)
	b := domain.NewPriceFromUSDcents(735)

	assert.True(t, a.Equals(b))
}

func TestPrice_Equals_DifferentAmount(t *testing.T) {
	a := domain.NewPriceFromUSDcents(735)
	b := domain.NewPriceFromUSDcents(100)

	assert.False(t, a.Equals(b))
}

func TestPrice_Add(t *testing.T) {
	a := domain.NewPriceFromUSDcents(150)
	b := domain.NewPriceFromUSDcents(585)
	sum := a.Add(b)

	assert.Equal(t, 7.35, sum.Amount())
}

func TestPrice_Times(t *testing.T) {
	price := domain.NewPriceFromUSDcents(150)
	result := price.Times(2)

	assert.Equal(t, 3.00, result.Amount())
}

func TestPrice_ApplySurcharge_5Percent(t *testing.T) {
	price := domain.NewPriceFromUSDcents(1000) // $10.00
	result := price.ApplySurcharge(5.0)        // 5% surcharge

	// $10.00 * 1.05 = $10.50
	assert.Equal(t, 10.50, result.Amount())
}

func TestPrice_ApplySurcharge_0Percent(t *testing.T) {
	price := domain.NewPriceFromUSDcents(1000) // $10.00
	result := price.ApplySurcharge(0.0)        // 0% surcharge

	assert.Equal(t, 10.00, result.Amount())
}
