package pricecalculation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"implementing-ddd-in-go/pricecalculation"
)

func TestNewPrice_ValidPrice(t *testing.T) {
	usd, _ := pricecalculation.NewCurrency("USD")
	p, err := pricecalculation.NewPrice(10.0, usd)
	assert.NoError(t, err)
	assert.Equal(t, 10.0, p.Amount())
}

func TestNewPrice_BelowZero(t *testing.T) {
	usd, _ := pricecalculation.NewCurrency("USD")
	_, err := pricecalculation.NewPrice(-5.0, usd)
	assert.Error(t, err)
}

func TestPrice_Equals_SameAmountAndCurrency(t *testing.T) {
	usd, _ := pricecalculation.NewCurrency("USD")
	p1, _ := pricecalculation.NewPrice(10.0, usd)
	p2, _ := pricecalculation.NewPrice(10.0, usd)
	assert.True(t, p1.Equals(p2))
}

func TestPrice_Equals_DifferentAmount(t *testing.T) {
	usd, _ := pricecalculation.NewCurrency("USD")
	p1, _ := pricecalculation.NewPrice(10.0, usd)
	p2, _ := pricecalculation.NewPrice(20.0, usd)
	assert.False(t, p1.Equals(p2))
}

func TestPrice_Add(t *testing.T) {
	usd, _ := pricecalculation.NewCurrency("USD")
	p1, _ := pricecalculation.NewPrice(10.0, usd)
	p2, _ := pricecalculation.NewPrice(5.0, usd)
	result, err := p1.Add(p2)
	assert.NoError(t, err)
	assert.Equal(t, 15.0, result.Amount())
}
