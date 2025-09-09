package viacepService

import (
	climaApp "fullcycle-desafio-lab-2/internal/servicob/clima-app"
)

type GetModel struct {
	Cep         string
	Logradouro  string
	Complemento string
	Unidade     string
	Bairro      string
	Localidade  string
	Uf          string
	Estado      string
	Regiao      string
	Ibge        string
	Gia         string
	Ddd         string
	Siafi       string
}

func (m *GetModel) Map() *climaApp.CepServiceModel {
	return &climaApp.CepServiceModel{
		Cep:        m.Cep,
		Localidade: m.Localidade,
	}
}
