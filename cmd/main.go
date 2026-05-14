package main

import (
	"net/http"
	"os"

	"github.com/rs/zerolog"

	"implementing-ddd-in-go/cmd/config"
	"implementing-ddd-in-go/handler"
	"implementing-ddd-in-go/infrastructure"
	"implementing-ddd-in-go/pricecalculation"
)

func main() {
	conf, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	logger := zerolog.New(os.Stdout).With().Caller().Timestamp().Logger()

	externalVisitors := infrastructure.NewHTTPExternalVisitors(conf.WorkshopServerURL, http.DefaultClient.Do, logger)
	context := pricecalculation.NewContext(logger)
	reinitialContext := func() { context.Initialize(externalVisitors.GetVisitorByID) }

	visitors := infrastructure.NewHTTPExternalVisitors(conf.WorkshopServerURL, http.DefaultClient.Do, logger)
	_ = pricecalculation.Context{GetVisitorByID: visitors.GetVisitorByID}

	h := handler.NewWithContext(logger, reinitialContext, context)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h.Status)
	mux.HandleFunc("POST /startScenario", h.StartScenario)
	mux.HandleFunc("POST /calculatePrice", h.CalculatePrice)

	server := &http.Server{
		Addr:    conf.ServerPort,
		Handler: mux,
	}

	logger.Info().Str("port", conf.ServerPort).Msg("starting server")

	if err = server.ListenAndServe(); err != nil {
		panic(err)
	}
}
