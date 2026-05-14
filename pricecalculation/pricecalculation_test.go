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
	assert.InDelta(t, 1.05, calculatedPrice.PriceAmount, 0.01)
}

// Session 2.5: Test additional fee when 3 deliveries or more in the same month
// Scenario: Person drops garbage 3+ times in one month, should pay 5% additional fee starting from 3rd drop
func TestSession2_5_AdditionalFeeWhen3DeliveriesOrMoreInSameMonth(t *testing.T) {
	// arrange
	greenWaste, _ := domain.NewFractionTypeFromString(domain.GreenWaste)
	constructionWaste, _ := domain.NewFractionTypeFromString(domain.ConstructionWaste)

	ctx := pricecalculation.NewContext(zerolog.Logger{})
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	mayDate := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)
	personID := "Squirrel Gus"

	// Visit 1: May 5th - no fee
	fractions1 := []domain.DroppedFraction{
		domain.NewDroppedFraction(greenWaste, domain.NewWeightFromKG(15)),
	}
	visit1 := pricecalculation.NewVisit(personID, "visit-1", fractions1)
	price1 := pricecalculation.CalculatePriceWithAdditionalFee(visit1, ctx, time.Date(2024, 5, 5, 0, 0, 0, 0, time.UTC))

	// Visit 2: May 10th - no fee
	fractions2 := []domain.DroppedFraction{
		domain.NewDroppedFraction(greenWaste, domain.NewWeightFromKG(20)),
	}
	visit2 := pricecalculation.NewVisit(personID, "visit-2", fractions2)
	price2 := pricecalculation.CalculatePriceWithAdditionalFee(visit2, ctx, time.Date(2024, 5, 10, 0, 0, 0, 0, time.UTC))

	// Visit 3: May 15th - WITH 5% fee (3rd drop in May)
	fractions3 := []domain.DroppedFraction{
		domain.NewDroppedFraction(greenWaste, domain.NewWeightFromKG(10)),
		domain.NewDroppedFraction(constructionWaste, domain.NewWeightFromKG(5)),
	}
	visit3 := pricecalculation.NewVisit(personID, "visit-3", fractions3)
	price3 := pricecalculation.CalculatePriceWithAdditionalFee(visit3, ctx, mayDate)

	// assert
	// Visit 1: 15 kg * $0.10 = $1.50 (no fee)
	assert.Equal(t, 1.50, price1.PriceAmount, "Visit 1 should have no fee")

	// Visit 2: 20 kg * $0.10 = $2.00 (no fee)
	assert.Equal(t, 2.00, price2.PriceAmount, "Visit 2 should have no fee")

	// Visit 3: (10 kg * $0.10 + 5 kg * $0.15) * 1.05 = $1.75 * 1.05 = $1.8375
	// Due to floating point rounding, we check within a small margin
	expectedPrice3 := 1.8375
	assert.InDelta(t, expectedPrice3, price3.PriceAmount, 0.01, "Visit 3 should have 5% fee applied")
}

// Session 2.5: Complex scenario with multiple persons and months
// Validates that fee tracking works correctly across multiple people and months
func TestSession2_5_ComplexScenario(t *testing.T) {
	// arrange
	greenWaste, _ := domain.NewFractionTypeFromString(domain.GreenWaste)

	ctx := pricecalculation.NewContext(zerolog.Logger{})
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	// Person 1: Squirrel Gus
	// May: 3 visits (should pay fee on 3rd)
	// June: 2 visits (no fee)
	// Person 2: Bald Eagle
	// May: 4 visits (fee on 3rd and 4th)
	// June: 1 visit (no fee)

	// ===== Person 1: Squirrel Gus =====

	// May 5: Visit 1 (no fee)
	fractions := []domain.DroppedFraction{
		domain.NewDroppedFraction(greenWaste, domain.NewWeightFromKG(10)),
	}
	visit := pricecalculation.NewVisit("Squirrel Gus", "visit-1", fractions)
	price := pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 5, 5, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 1.00, price.PriceAmount)

	// May 10: Visit 2 (no fee)
	visit = pricecalculation.NewVisit("Squirrel Gus", "visit-2", fractions)
	price = pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 5, 10, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 1.00, price.PriceAmount)

	// May 15: Visit 3 (WITH fee - 5% surcharge)
	visit = pricecalculation.NewVisit("Squirrel Gus", "visit-3", fractions)
	price = pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC))
	assert.InDelta(t, 1.05, price.PriceAmount, 0.01, "Squirrel Gus May visit 3 should have 5% fee")

	// June 5: Visit 1 in new month (no fee)
	visit = pricecalculation.NewVisit("Squirrel Gus", "visit-4", fractions)
	price = pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 6, 5, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 1.00, price.PriceAmount, "Squirrel Gus June visit 1 should reset counter, no fee")

	// June 10: Visit 2 (no fee)
	visit = pricecalculation.NewVisit("Squirrel Gus", "visit-5", fractions)
	price = pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 1.00, price.PriceAmount)

	// ===== Person 2: Bald Eagle =====

	// May 3: Visit 1 (no fee)
	visit = pricecalculation.NewVisit("Bald Eagle", "visit-1", fractions)
	price = pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 5, 3, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 1.00, price.PriceAmount)

	// May 8: Visit 2 (no fee)
	visit = pricecalculation.NewVisit("Bald Eagle", "visit-2", fractions)
	price = pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 5, 8, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 1.00, price.PriceAmount)

	// May 12: Visit 3 (WITH fee)
	visit = pricecalculation.NewVisit("Bald Eagle", "visit-3", fractions)
	price = pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 5, 12, 0, 0, 0, 0, time.UTC))
	assert.InDelta(t, 1.05, price.PriceAmount, 0.01, "Bald Eagle May visit 3 should have 5% fee")

	// May 20: Visit 4 (WITH fee)
	visit = pricecalculation.NewVisit("Bald Eagle", "visit-4", fractions)
	price = pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 5, 20, 0, 0, 0, 0, time.UTC))
	assert.InDelta(t, 1.05, price.PriceAmount, 0.01, "Bald Eagle May visit 4 should have 5% fee")

	// June 2: Visit 1 in new month (no fee, counter resets)
	visit = pricecalculation.NewVisit("Bald Eagle", "visit-5", fractions)
	price = pricecalculation.CalculatePriceWithAdditionalFee(visit, ctx, time.Date(2024, 6, 2, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 1.00, price.PriceAmount, "Bald Eagle June visit 1 should reset counter, no fee")
}
