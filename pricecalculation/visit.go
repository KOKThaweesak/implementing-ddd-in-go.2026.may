package pricecalculation

import (
	"time"

	"implementing-ddd-in-go/pricecalculation/domain"
)

type Visit struct {
	personID         string
	visitID          string
	droppedFractions []domain.DroppedFraction
	visitor          domain.ExternalVisitor
	visitDate        time.Time
}

func NewVisit(personID, visitID string, droppedFractions []domain.DroppedFraction) Visit {
	return Visit{personID: personID, visitID: visitID, droppedFractions: droppedFractions, visitDate: time.Now()}
}

func NewVisitWithVisitor(personID, visitID string, droppedFractions []domain.DroppedFraction, visitor domain.ExternalVisitor) Visit {
	return Visit{personID: personID, visitID: visitID, droppedFractions: droppedFractions, visitor: visitor, visitDate: time.Now()}
}

func NewVisitWithDate(personID, visitID string, droppedFractions []domain.DroppedFraction, visitor domain.ExternalVisitor, visitDate time.Time) Visit {
	return Visit{personID: personID, visitID: visitID, droppedFractions: droppedFractions, visitor: visitor, visitDate: visitDate}
}

func (v Visit) Visitor() domain.ExternalVisitor {
	return v.visitor
}

func (v Visit) VisitDate() time.Time {
	return v.visitDate
}

func (v Visit) PersonID() string {
	return v.personID
}
