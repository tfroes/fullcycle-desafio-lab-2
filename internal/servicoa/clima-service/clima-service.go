package climaService

import (
	"encoding/json"
	"errors"
	climaValidaApp "fullcycle-desafio-lab-2/internal/servicoa/climavalida-app"
	climaApp "fullcycle-desafio-lab-2/internal/servicob/clima-app"
	"io"
	"net/http"
	"net/url"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type ClimaService struct {
	urlBaseService string
}

func NewClimaService(urlBase string) *ClimaService {
	if urlBase != "" {
		return &ClimaService{urlBase}
	}

	return &ClimaService{"http://localhost:8085"}
}

func (v *ClimaService) BuscaClima(cep string) (*climaValidaApp.ClimaServiceModel, error) {

	req, err := http.NewRequest(
		"GET",
		v.urlBaseService+"/clima/"+url.QueryEscape(cep),
		nil)

	if err != nil {
		return nil, err
	}

	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}
	resp, err := client.Do(req)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusUnprocessableEntity {
		return nil, climaApp.ErrCepInvalido
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, climaApp.ErrCepNaoEncontrado
	}

	if resp.StatusCode == http.StatusInternalServerError {
		return nil, errors.New("erro interno do serviço B")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("erro não mapeado")
	}

	body, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()

	if err != nil {
		return nil, err
	}

	var m climaApp.ClimaModel
	err = json.Unmarshal(body, &m)

	if err != nil {
		return nil, err
	}

	model := &climaValidaApp.ClimaServiceModel{
		Temp_C: m.Temp_C,
		Temp_F: m.Temp_F,
		Temp_K: m.Temp_K,
	}

	return model, nil
}
