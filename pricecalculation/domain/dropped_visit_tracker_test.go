package domain
package domain

import (
	"testing"
	"time"
)

func TestNewDroppedVisitTracker(t *testing.T) {
	personID := "person-1"
	tracker := NewDroppedVisitTracker(personID)

	if tracker.personID != personID {
		t.Errorf("expected personID %s, got %s", personID, tracker.personID)
	}

	if len(tracker.droppedCountByMonth) != 0 {
		t.Errorf("expected empty map, got %d entries", len(tracker.droppedCountByMonth))
	}
}

func TestRecordDroppedVisit(t *testing.T) {
	tracker := NewDroppedVisitTracker("person-1")
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	tracker.RecordDroppedVisit(date)

	count := tracker.GetDroppedCountForMonth(date)
	if count != 1 {
		t.Errorf("expected count 1, got %d", count)
	}
}

func TestMultipleDropsInSameMonth(t *testing.T) {
	tracker := NewDroppedVisitTracker("person-1")
	date1 := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)
	date2 := time.Date(2024, 5, 20, 0, 0, 0, 0, time.UTC)
	date3 := time.Date(2024, 5, 25, 0, 0, 0, 0, time.UTC)

	tracker.RecordDroppedVisit(date1)
	tracker.RecordDroppedVisit(date2)
	tracker.RecordDroppedVisit(date3)

	count := tracker.GetDroppedCountForMonth(date1)
	if count != 3 {
		t.Errorf("expected count 3, got %d", count)
	}
}

func TestDropsInDifferentMonths(t *testing.T) {
	tracker := NewDroppedVisitTracker("person-1")
	mayDate := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)
	juneDate := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)

	tracker.RecordDroppedVisit(mayDate)
	tracker.RecordDroppedVisit(mayDate)
	tracker.RecordDroppedVisit(juneDate)

	mayCount := tracker.GetDroppedCountForMonth(mayDate)
	juneCount := tracker.GetDroppedCountForMonth(juneDate)

	if mayCount != 2 {
		t.Errorf("expected May count 2, got %d", mayCount)
	}

	if juneCount != 1 {
		t.Errorf("expected June count 1, got %d", juneCount)
	}
}

func TestShouldApplyAdditionalFeeWhenLessThan3(t *testing.T) {
	tracker := NewDroppedVisitTracker("person-1")
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	tracker.RecordDroppedVisit(date)
	tracker.RecordDroppedVisit(date)

	shouldApply := tracker.ShouldApplyAdditionalFee(date)
	if shouldApply {
		t.Errorf("expected false for 2 drops, got true")
	}
}

func TestShouldApplyAdditionalFeeWhenExactly3(t *testing.T) {
	tracker := NewDroppedVisitTracker("person-1")
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	tracker.RecordDroppedVisit(date)
	tracker.RecordDroppedVisit(date)
	tracker.RecordDroppedVisit(date)

	shouldApply := tracker.ShouldApplyAdditionalFee(date)
	if !shouldApply {
		t.Errorf("expected true for 3 drops, got false")
	}
}

func TestShouldApplyAdditionalFeeWhenMoreThan3(t *testing.T) {
	tracker := NewDroppedVisitTracker("person-1")
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	tracker.RecordDroppedVisit(date)
	tracker.RecordDroppedVisit(date)
	tracker.RecordDroppedVisit(date)
	tracker.RecordDroppedVisit(date)

	shouldApply := tracker.ShouldApplyAdditionalFee(date)
	if !shouldApply {
		t.Errorf("expected true for 4 drops, got false")
	}
}

func TestReset(t *testing.T) {
	tracker := NewDroppedVisitTracker("person-1")
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	tracker.RecordDroppedVisit(date)
	tracker.RecordDroppedVisit(date)

	tracker.Reset()

	count := tracker.GetDroppedCountForMonth(date)
	if count != 0 {
		t.Errorf("expected count 0 after reset, got %d", count)
	}
}
