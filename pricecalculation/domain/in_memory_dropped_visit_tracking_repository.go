package domain

// InMemoryDroppedVisitTrackingRepository is an in-memory implementation of DroppedVisitTrackingRepository
// It stores DroppedVisitTracker instances per person, suitable for per-scenario state management
type InMemoryDroppedVisitTrackingRepository struct {
	trackers map[string]*DroppedVisitTracker
}

// NewInMemoryDroppedVisitTrackingRepository creates a new in-memory repository
func NewInMemoryDroppedVisitTrackingRepository() *InMemoryDroppedVisitTrackingRepository {
	return &InMemoryDroppedVisitTrackingRepository{
		trackers: make(map[string]*DroppedVisitTracker),
	}
}

// GetOrCreateTracker retrieves an existing tracker for a person or creates a new one
func (r *InMemoryDroppedVisitTrackingRepository) GetOrCreateTracker(personID string) *DroppedVisitTracker {
	tracker, exists := r.trackers[personID]
	if !exists {
		newTracker := NewDroppedVisitTracker(personID)
		tracker = &newTracker
		r.trackers[personID] = tracker
	}
	return tracker
}

// Reset clears all tracking data for all persons
func (r *InMemoryDroppedVisitTrackingRepository) Reset() {
	r.trackers = make(map[string]*DroppedVisitTracker)
}
