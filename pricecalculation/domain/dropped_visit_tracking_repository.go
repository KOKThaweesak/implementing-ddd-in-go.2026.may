package domain

// DroppedVisitTrackingRepository defines the interface for managing dropped visit tracking
type DroppedVisitTrackingRepository interface {
	// GetOrCreateTracker retrieves or creates a tracker for the given person
	GetOrCreateTracker(personID string) *DroppedVisitTracker

	// Reset clears all tracking data (used for scenario resets)
	Reset()
}
