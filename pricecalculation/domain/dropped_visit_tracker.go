package domain

import "time"

// DroppedVisitTracker tracks the number of dropped garbage visits per month
// Used to determine if additional 5% fee should be applied
type DroppedVisitTracker struct {
	personID            string
	droppedCountByMonth map[string]uint // key: "YYYY-MM", value: count of drops
}

func NewDroppedVisitTracker(personID string) DroppedVisitTracker {
	return DroppedVisitTracker{
		personID:            personID,
		droppedCountByMonth: make(map[string]uint),
	}
}

// RecordDroppedVisit records a dropped visit for the given month
func (t *DroppedVisitTracker) RecordDroppedVisit(visitDate time.Time) {
	monthKey := t.getMonthKey(visitDate)
	t.droppedCountByMonth[monthKey]++
}

// GetDroppedCountForMonth returns the count of dropped visits in the given month
func (t DroppedVisitTracker) GetDroppedCountForMonth(visitDate time.Time) uint {
	monthKey := t.getMonthKey(visitDate)
	return t.droppedCountByMonth[monthKey]
}

// ShouldApplyAdditionalFee returns true if the dropped count is 3 or more in the given month
func (t DroppedVisitTracker) ShouldApplyAdditionalFee(visitDate time.Time) bool {
	return t.GetDroppedCountForMonth(visitDate) >= 3
}

// Reset clears all tracking data
func (t *DroppedVisitTracker) Reset() {
	t.droppedCountByMonth = make(map[string]uint)
}

// getMonthKey returns the month key in YYYY-MM format
func (t DroppedVisitTracker) getMonthKey(date time.Time) string {
	return date.Format("2006-01")
}
