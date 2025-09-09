package climaApp

import (
	"context"
	"regexp"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type ClimaApp struct {
	CepService   CepServiceInterface
	ClimaService ClimaServiceInterface
}

func NewClimaApp(cepServiceInterface CepServiceInterface, climaServiceInterface ClimaServiceInterface) ClimaAppInterface {
	return &ClimaApp{cepServiceInterface, climaServiceInterface}
}

func (app *ClimaApp) BuscaClima(ctx context.Context, cep string) (*ClimaModel, error) {

	tracer := otel.Tracer("ClimaApp")
	ctx, span := tracer.Start(ctx, "BuscaClima")
	defer span.End()

	span.SetAttributes(
		attribute.String("climaApp.BuscaClima.cep", cep),
	)

	/*** CEP ***/

	err := app.validaCep(ctx, tracer, cep)

	if err != nil {
		return nil, err
	}

	cepServiceModel, err := app.buscaCEP(ctx, tracer, cep)

	if err != nil {
		return nil, err
	}

	/*** Clima ***/

	clima, err := app.buscaClima(ctx, tracer, cepServiceModel.Localidade)

	if err != nil {
		return nil, err
	}

	return clima, nil
}

func (app *ClimaApp) buscaClima(ctx context.Context, tracer trace.Tracer, localidade string) (*ClimaModel, error) {
	ctx, span := tracer.Start(ctx, "BuscaClimaLocalidade")
	defer span.End()

	climaServiceModel, err := app.ClimaService.BuscaClima(localidade)

	if err != nil {
		return nil, ErrCepNaoEncontrado
	}

	clima := &ClimaModel{
		Temp_C: climaServiceModel.Temp_C,
		Temp_F: ConverteParaFahrenheit(climaServiceModel.Temp_C),
		Temp_K: ConverteParaKelvin(climaServiceModel.Temp_C),
	}

	return clima, nil
}

func (app *ClimaApp) validaCep(ctx context.Context, tracer trace.Tracer, cep string) error {
	ctx, span := tracer.Start(ctx, "ValidaCEP")
	defer span.End()

	regexMatch, err := regexp.MatchString("\\d{8}", cep)

	if err != nil {
		return ErrCepInvalido
	}

	if !regexMatch {
		return ErrCepInvalido
	}

	return nil
}

func (app *ClimaApp) buscaCEP(ctx context.Context, tracer trace.Tracer, cep string) (*CepServiceModel, error) {
	ctx, span := tracer.Start(ctx, "BuscaCEP")
	defer span.End()

	cepServiceModel, err := app.CepService.BuscaCep(cep)

	if err != nil {
		return nil, ErrCepInvalido
	}

	if cepServiceModel.Cep == "" {
		return nil, ErrCepNaoEncontrado
	}
	return cepServiceModel, nil
}

func ConverteParaFahrenheit(celsius float32) float32 {
	return celsius*1.8 + 32
}

func ConverteParaKelvin(celsius float32) float32 {
	return celsius + 273
}
