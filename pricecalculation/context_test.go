package pricecalculation

import (
	"testing"
	"time"

	"implementing-ddd-in-go/pricecalculation/domain"

	"github.com/rs/zerolog"
)

func TestContext_RecordDroppedVisit(t *testing.T) {
	logger := zerolog.Logger{}
	ctx := NewContext(logger)
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	personID := "person-1"
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	ctx.RecordDroppedVisit(personID, date)

	shouldApply := ctx.ShouldApplyAdditionalFee(personID, date)
	if shouldApply {
		t.Errorf("expected false for 1 drop, got true")
	}
}

func TestContext_ShouldApplyAdditionalFeeWhenThreeOrMoreDrops(t *testing.T) {
	logger := zerolog.Logger{}
	ctx := NewContext(logger)
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	personID := "person-1"
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	// Record 3 drops
	ctx.RecordDroppedVisit(personID, date)
	ctx.RecordDroppedVisit(personID, date)
	ctx.RecordDroppedVisit(personID, date)

	shouldApply := ctx.ShouldApplyAdditionalFee(personID, date)
	if !shouldApply {
		t.Errorf("expected true for 3 drops, got false")
	}
}

func TestContext_ResetClearsDropTrackingOnInitialize(t *testing.T) {
	logger := zerolog.Logger{}
	ctx := NewContext(logger)
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	personID := "person-1"
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	// Record 3 drops
	ctx.RecordDroppedVisit(personID, date)
	ctx.RecordDroppedVisit(personID, date)
	ctx.RecordDroppedVisit(personID, date)

	shouldApply := ctx.ShouldApplyAdditionalFee(personID, date)
	if !shouldApply {
		t.Errorf("expected true for 3 drops before reset, got false")
	}

	// Re-initialize context (simulating new scenario)
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	// After reset, the drop count should be 0
	shouldApply = ctx.ShouldApplyAdditionalFee(personID, date)
	if shouldApply {
		t.Errorf("expected false after reset, got true")
	}
}

func TestContext_MultiplePersons_IndependentTracking(t *testing.T) {
	logger := zerolog.Logger{}
	ctx := NewContext(logger)
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	// Person 1: 3 drops
	ctx.RecordDroppedVisit("person-1", date)
	ctx.RecordDroppedVisit("person-1", date)
	ctx.RecordDroppedVisit("person-1", date)

	// Person 2: 2 drops
	ctx.RecordDroppedVisit("person-2", date)
	ctx.RecordDroppedVisit("person-2", date)

	shouldApply1 := ctx.ShouldApplyAdditionalFee("person-1", date)
	shouldApply2 := ctx.ShouldApplyAdditionalFee("person-2", date)

	if !shouldApply1 {
		t.Errorf("expected true for person-1 with 3 drops, got false")
	}

	if shouldApply2 {
		t.Errorf("expected false for person-2 with 2 drops, got true")
	}
}

func TestContext_DifferentMonths_IndependentCounting(t *testing.T) {
	logger := zerolog.Logger{}
	ctx := NewContext(logger)
	ctx.Initialize(func(id string) (domain.ExternalVisitor, error) { return domain.ExternalVisitor{}, nil })

	personID := "person-1"
	mayDate := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)
	juneDate := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)

	// May: 3 drops
	ctx.RecordDroppedVisit(personID, mayDate)
	ctx.RecordDroppedVisit(personID, mayDate)
	ctx.RecordDroppedVisit(personID, mayDate)

	// June: 2 drops
	ctx.RecordDroppedVisit(personID, juneDate)
	ctx.RecordDroppedVisit(personID, juneDate)

	shouldApplyMay := ctx.ShouldApplyAdditionalFee(personID, mayDate)
	shouldApplyJune := ctx.ShouldApplyAdditionalFee(personID, juneDate)

	if !shouldApplyMay {
		t.Errorf("expected true for May with 3 drops, got false")
	}

	if shouldApplyJune {
		t.Errorf("expected false for June with 2 drops, got true")
	}
}
