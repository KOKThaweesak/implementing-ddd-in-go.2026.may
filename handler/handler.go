package handler

import (
	"github.com/rs/zerolog"

	"implementing-ddd-in-go/pricecalculation"
)

type forReinitializingContext func()

type Handler struct {
	logger                zerolog.Logger
	reinitializingContext forReinitializingContext
	pricecalculationCtx   *pricecalculation.Context
}

func New(logger zerolog.Logger, reinitializingContext forReinitializingContext) *Handler {
	return &Handler{logger: logger, reinitializingContext: reinitializingContext}
}

func NewWithContext(logger zerolog.Logger, reinitializingContext forReinitializingContext, ctx *pricecalculation.Context) *Handler {
	return &Handler{logger: logger, reinitializingContext: reinitializingContext, pricecalculationCtx: ctx}
}
