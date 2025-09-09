package apihandler

import (
	"encoding/json"
	"errors"
	climaValidaApp "fullcycle-desafio-lab-2/internal/servicoa/climavalida-app"

	"net/http"
	"strings"
)

type ClimaValidaApiHandler struct {
	App climaValidaApp.ClimaValidaAppInterface
}

func NewClimaApiHandler(climaApp climaValidaApp.ClimaValidaAppInterface) *ClimaValidaApiHandler {
	return &ClimaValidaApiHandler{climaApp}
}

func (api ClimaValidaApiHandler) GetClimaHandler(w http.ResponseWriter, r *http.Request) {

	cep := strings.Split(r.RequestURI, "/")[2]

	clima, err := api.App.BuscaClima(cep)

	if err != nil {

		if errors.Is(err, climaValidaApp.ErrCepInvalido) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(&ErrorModel{"invalid zipcode"})
			return
		}

		if errors.Is(err, climaValidaApp.ErrCepNaoEncontrado) {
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
