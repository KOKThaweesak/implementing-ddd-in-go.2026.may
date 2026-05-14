package pricecalculation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"implementing-ddd-in-go/pricecalculation"
	"implementing-ddd-in-go/pricecalculation/domain"
)

func TestCalculatePriceForVisitorCity_OakCity_SquirrelGus(t *testing.T) {
	// arrange
	greenWaste, _ := domain.NewFractionTypeFromString(domain.GreenWaste)
	constructionWaste, _ := domain.NewFractionTypeFromString(domain.ConstructionWaste)

	fractions := []domain.DroppedFraction{
		domain.NewDroppedFraction(greenWaste, domain.NewWeightFromKG(83)),
		domain.NewDroppedFraction(constructionWaste, domain.NewWeightFromKG(18)),
	}

	visitor, _ := domain.NewExternalVisitor("private", "Squirrel Gus", "Lowest Branch 19", "Oak City")
	visit := pricecalculation.NewVisitWithVisitor("Squirrel Gus", "1", fractions, visitor)

	// act
	calculatedPrice := pricecalculation.CalculatePriceForVisitorCity(visit)

	// assert
	assert.Equal(t, "Squirrel Gus", calculatedPrice.PersonID)
	assert.Equal(t, "1", calculatedPrice.VisitID)
	assert.Equal(t, 10.06, calculatedPrice.PriceAmount)
	assert.Equal(t, "USD", calculatedPrice.PriceCurrency)
}

func TestCalculatePriceForVisitorCity_Pineville(t *testing.T) {
	// arrange
	greenWaste, _ := domain.NewFractionTypeFromString(domain.GreenWaste)
	constructionWaste, _ := domain.NewFractionTypeFromString(domain.ConstructionWaste)

	fractions := []domain.DroppedFraction{
		domain.NewDroppedFraction(greenWaste, domain.NewWeightFromKG(15)),
		domain.NewDroppedFraction(constructionWaste, domain.NewWeightFromKG(39)),
	}

	visitor, _ := domain.NewExternalVisitor("private", "Bald Eagle", "Pine Street 1", "Pineville")
	visit := pricecalculation.NewVisitWithVisitor("Bald Eagle", "1", fractions, visitor)

	// act
	calculatedPrice := pricecalculation.CalculatePriceForVisitorCity(visit)

	// assert
	assert.Equal(t, "Bald Eagle", calculatedPrice.PersonID)
	assert.Equal(t, "1", calculatedPrice.VisitID)
	assert.Equal(t, 7.35, calculatedPrice.PriceAmount)
	assert.Equal(t, "USD", calculatedPrice.PriceCurrency)
}

func TestCalculatePrice_DefaultPricing(t *testing.T) {
	// arrange
	greenWaste, _ := domain.NewFractionTypeFromString(domain.GreenWaste)
	constructionWaste, _ := domain.NewFractionTypeFromString(domain.ConstructionWaste)

	fractions := []domain.DroppedFraction{
		domain.NewDroppedFraction(greenWaste, domain.NewWeightFromKG(15)),
		domain.NewDroppedFraction(constructionWaste, domain.NewWeightFromKG(39)),
	}

	visit := pricecalculation.NewVisit("Bald Eagle", "1", fractions)

	// act
	calculatedPrice := pricecalculation.CalculatePrice(visit)

	// assert
	assert.Equal(t, "Bald Eagle", calculatedPrice.PersonID)
	assert.Equal(t, "1", calculatedPrice.VisitID)
	assert.Equal(t, 7.35, calculatedPrice.PriceAmount)
	assert.Equal(t, "USD", calculatedPrice.PriceCurrency)
}
