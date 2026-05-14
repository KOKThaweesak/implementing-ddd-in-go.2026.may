package domain

import (
	"testing"
	"time"
)

func TestNewInMemoryDroppedVisitTrackingRepository(t *testing.T) {
	repo := NewInMemoryDroppedVisitTrackingRepository()

	if repo == nil {
		t.Errorf("expected repo to be created, got nil")
	}

	if len(repo.trackers) != 0 {
		t.Errorf("expected empty trackers map, got %d entries", len(repo.trackers))
	}
}

func TestGetOrCreateTracker_CreatesNewTracker(t *testing.T) {
	repo := NewInMemoryDroppedVisitTrackingRepository()
	personID := "person-1"

	tracker := repo.GetOrCreateTracker(personID)

	if tracker == nil {
		t.Errorf("expected tracker to be created, got nil")
	}

	if tracker.personID != personID {
		t.Errorf("expected personID %s, got %s", personID, tracker.personID)
	}
}

func TestGetOrCreateTracker_ReturnsExistingTracker(t *testing.T) {
	repo := NewInMemoryDroppedVisitTrackingRepository()
	personID := "person-1"

	tracker1 := repo.GetOrCreateTracker(personID)
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)
	tracker1.RecordDroppedVisit(date)

	tracker2 := repo.GetOrCreateTracker(personID)

	count := tracker2.GetDroppedCountForMonth(date)
	if count != 1 {
		t.Errorf("expected count 1, got %d", count)
	}
}

func TestGetOrCreateTracker_MultiplePersons(t *testing.T) {
	repo := NewInMemoryDroppedVisitTrackingRepository()
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	tracker1 := repo.GetOrCreateTracker("person-1")
	tracker1.RecordDroppedVisit(date)

	tracker2 := repo.GetOrCreateTracker("person-2")
	tracker2.RecordDroppedVisit(date)
	tracker2.RecordDroppedVisit(date)

	count1 := tracker1.GetDroppedCountForMonth(date)
	count2 := tracker2.GetDroppedCountForMonth(date)

	if count1 != 1 {
		t.Errorf("expected person-1 count 1, got %d", count1)
	}

	if count2 != 2 {
		t.Errorf("expected person-2 count 2, got %d", count2)
	}
}

func TestReset_ClearsAllTrackers(t *testing.T) {
	repo := NewInMemoryDroppedVisitTrackingRepository()
	date := time.Date(2024, 5, 15, 0, 0, 0, 0, time.UTC)

	tracker1 := repo.GetOrCreateTracker("person-1")
	tracker1.RecordDroppedVisit(date)

	tracker2 := repo.GetOrCreateTracker("person-2")
	tracker2.RecordDroppedVisit(date)
	tracker2.RecordDroppedVisit(date)

	repo.Reset()

	tracker1Reset := repo.GetOrCreateTracker("person-1")
	tracker2Reset := repo.GetOrCreateTracker("person-2")

	count1 := tracker1Reset.GetDroppedCountForMonth(date)
	count2 := tracker2Reset.GetDroppedCountForMonth(date)

	if count1 != 0 {
		t.Errorf("expected person-1 count 0 after reset, got %d", count1)
	}

	if count2 != 0 {
		t.Errorf("expected person-2 count 0 after reset, got %d", count2)
	}
}
