package pricecalculation_test

import (
	"testing"
	"time"

	"github.com/rs/zerolog"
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

func TestCalculatePriceWithAdditionalFee_NoFeeOn1stVisit(t *testing.T) {
	// arrange
	greenWaste, _ := domain.NewFractionTypeFromString(domain.GreenWaste)
	fractions := []domain.DroppedFraction{
		domain.NewDroppedFraction(greenWaste, domain.NewWeightFromKG(10)),
	}
	visit := pricecalculation.NewVisit("Squirrel Gus", "visit-1", fractions)

	ctx := pricecalculation.NewContext(zerolog.Logger{})
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	visitDate := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	// act
	calculatedPrice := pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, visitDate)

	// assert - base price with no surcharge (1st visit)
	assert.Equal(t, "Squirrel Gus", calculatedPrice.PersonID)
	// 10 kg * $0.10 default price = $1.00
	assert.Equal(t, 1.00, calculatedPrice.PriceAmount)
}

func TestCalculatePriceWithAdditionalFee_FeeAppliedOn3rdVisit(t *testing.T) {
	// arrange
	greenWaste, _ := domain.NewFractionTypeFromString(domain.GreenWaste)
	fractions := []domain.DroppedFraction{
		domain.NewDroppedFraction(greenWaste, domain.NewWeightFromKG(10)),
	}
	visit := pricecalculation.NewVisit("Squirrel Gus", "visit-3", fractions)

	ctx := pricecalculation.NewContext(zerolog.Logger{})
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	visitDate := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	// Record 1st and 2nd visits to trigger fee on 3rd
	ctx.RecordDroppedVisit("Squirrel Gus", visitDate)
	ctx.RecordDroppedVisit("Squirrel Gus", visitDate)

	// act
	calculatedPrice := pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, visitDate)

	// assert - base price $1.00 + 5% surcharge = $1.05
	assert.Equal(t, "Squirrel Gus", calculatedPrice.PersonID)
	assert.Equal(t, 1.05, calculatedPrice.PriceAmount)
}
