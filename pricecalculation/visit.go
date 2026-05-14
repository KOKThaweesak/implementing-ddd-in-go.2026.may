package pricecalculation

import "implementing-ddd-in-go/pricecalculation/domain"

type Visit struct {
	personID         string
	visitID          string
	droppedFractions []domain.DroppedFraction
	visitor          domain.ExternalVisitor
}

func NewVisit(personID, visitID string, droppedFractions []domain.DroppedFraction) Visit {
	return Visit{personID: personID, visitID: visitID, droppedFractions: droppedFractions}
}

func NewVisitWithVisitor(personID, visitID string, droppedFractions []domain.DroppedFraction, visitor domain.ExternalVisitor) Visit {
	return Visit{personID: personID, visitID: visitID, droppedFractions: droppedFractions, visitor: visitor}
}

func (v Visit) Visitor() domain.ExternalVisitor {
	return v.visitor
}
