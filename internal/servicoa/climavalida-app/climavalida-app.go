package climaValidaApp

import (
	"regexp"
)

type ClimaValidaApp struct {
	ClimaService ClimaServiceInterface
}

func NewClimaValidaApp(climaServiceInterface ClimaServiceInterface) ClimaValidaAppInterface {
	return &ClimaValidaApp{climaServiceInterface}
}

func (app *ClimaValidaApp) BuscaClima(cep string) (*ClimaValidaModel, error) {

	regexMatch, err := regexp.MatchString("\\d{8}", cep)

	if err != nil {
		return nil, ErrCepInvalido
	}

	if !regexMatch {
		return nil, ErrCepInvalido
	}

	climaServiceModel, err := app.ClimaService.BuscaClima(cep)

	if err != nil {
		return nil, err
	}

	clima := &ClimaValidaModel{
		Temp_C: climaServiceModel.Temp_C,
		Temp_F: climaServiceModel.Temp_F,
		Temp_K: climaServiceModel.Temp_K,
	}

	return clima, nil
}

func ConverteParaFahrenheit(celsius float32) float32 {
	return celsius*1.8 + 32
}

func ConverteParaKelvin(celsius float32) float32 {
	return celsius + 273
}
