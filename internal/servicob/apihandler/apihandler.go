package apihandler

import (
	"encoding/json"
	"errors"
	climaApp "fullcycle-desafio-lab-2/internal/servicob/clima-app"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type ClimaApiHandler struct {
	App climaApp.ClimaAppInterface
}

func NewClimaApiHandler(climaApp climaApp.ClimaAppInterface) *ClimaApiHandler {
	return &ClimaApiHandler{climaApp}
}

func (api ClimaApiHandler) GetClimaHandler(w http.ResponseWriter, r *http.Request) {
	/*** ***/

	carrier := propagation.HeaderCarrier(r.Header)
	ctx := r.Context()
	ctx = otel.GetTextMapPropagator().Extract(ctx, carrier)

	tracer := otel.Tracer("ClimaApp")
	ctx, span := tracer.Start(ctx, "GetClimaHandler")
	defer span.End()

	//span.SetName("GetClimaHandler")
	/*** ***/

	cep := strings.Split(r.RequestURI, "/")[2]

	clima, err := api.App.BuscaClima(ctx, cep)

	if err != nil {

		if errors.Is(err, climaApp.ErrCepInvalido) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(&ErrorModel{"invalid zipcode"})
			return
		}

		if errors.Is(err, climaApp.ErrCepNaoEncontrado) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(&ErrorModel{"can not find zipcode"})
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(&ErrorModel{err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(clima)
}
