package climaValidaApp

type ClimaValidaAppInterface interface {
	BuscaClima(cep string) (*ClimaValidaModel, error)
}

type ClimaServiceInterface interface {
	BuscaClima(cep string) (*ClimaServiceModel, error)
}

type ClimaServiceModel struct {
	Temp_C float32
	Temp_F float32
	Temp_K float32
}

type ClimaValidaModel struct {
	Temp_C float32
	Temp_F float32
	Temp_K float32
}
