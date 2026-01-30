package resolvers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/brecabral/weather-by-cep/internal/entity"
)

type AddrByCEP struct{}

func NewAddrByCEP() *AddrByCEP {
	return &AddrByCEP{}
}

func (r *AddrByCEP) GetAddr(in entity.CEP) (entity.Addr, error) {
	var out entity.Addr

	result, err := viaCEPRequest(string(in))
	if err != nil {
		return out, err
	}

	out = entity.Addr(result)
	return out, nil
}

type ViaCEPResponse struct {
	Localidade string `json:"localidade"`
	Erro       bool   `json:"erro,omitempty"`
}

func viaCEPRequest(cep string) (string, error) {
	url := "https://viacep.com.br/ws/" + cep + "/json/"
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", errors.New("ViaCEP Error")
	}

	var data ViaCEPResponse
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return "", err
	}

	if data.Erro {
		return "", errors.New("CEP Error")
	}

	return data.Localidade, nil
}
