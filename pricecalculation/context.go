package pricecalculation

import (
	"time"

	"implementing-ddd-in-go/pricecalculation/domain"

	"github.com/rs/zerolog"
)

type forGettingVisitorByID func(id string) (domain.ExternalVisitor, error)

type Context struct {
	logger                         zerolog.Logger
	GetVisitorByID                 forGettingVisitorByID
	InitCounter                    uint
	DroppedVisitTrackingRepository domain.DroppedVisitTrackingRepository
}

func NewContext(logger zerolog.Logger) *Context {
	return &Context{
		logger:                         logger,
		DroppedVisitTrackingRepository: domain.NewInMemoryDroppedVisitTrackingRepository(),
	}
}

func (context *Context) Initialize(getVisitorByID forGettingVisitorByID) {
	context.GetVisitorByID = getVisitorByID
	context.InitCounter++
	context.DroppedVisitTrackingRepository.Reset()

	context.logger.Debug().Msgf("context init count: %d", context.InitCounter)
}

// RecordDroppedVisit records a dropped visit for the given person at the specified date
func (context *Context) RecordDroppedVisit(personID string, visitDate time.Time) {
	tracker := context.DroppedVisitTrackingRepository.GetOrCreateTracker(personID)
	tracker.RecordDroppedVisit(visitDate)
}

// ShouldApplyAdditionalFee returns true if an additional 5% fee should be applied
// for the given person at the specified date (3 or more drops in the same month)
func (context *Context) ShouldApplyAdditionalFee(personID string, visitDate time.Time) bool {
	tracker := context.DroppedVisitTrackingRepository.GetOrCreateTracker(personID)
	return tracker.ShouldApplyAdditionalFee(visitDate)
}
