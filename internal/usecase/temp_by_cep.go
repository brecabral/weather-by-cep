package usecase

import (
	"errors"

	"github.com/brecabral/weather-by-cep/internal/entity"
)

var (
	ErrInvalidCEP  = errors.New("invalid zipcode")
	ErrCEPNotFound = errors.New("can not find zipcode")
)

type TempByCEPInputDTO struct {
	Value string
}

type TempByCEPOutputDTO struct {
	TempC float32
	TempF float32
	TempK float32
}

type TempByCEP struct {
	addrResolver    entity.AddrResolver
	weatherResolver entity.WeatherResolver
}

func NewTempByCEPUseCase(ar entity.AddrResolver, wr entity.WeatherResolver) *TempByCEP {
	return &TempByCEP{
		addrResolver:    ar,
		weatherResolver: wr,
	}
}

func (uc *TempByCEP) Execute(in TempByCEPInputDTO) (*TempByCEPOutputDTO, error) {
	var out *TempByCEPOutputDTO
	cep, err := entity.NewCEP(in.Value)
	if err != nil {
		return out, ErrInvalidCEP
	}
	addr, err := uc.addrResolver.GetAddr(cep)
	if err != nil {
		return out, ErrCEPNotFound
	}
	weather, err := uc.weatherResolver.GetWeather(addr)
	if err != nil {
		return out, err
	}

	out = &TempByCEPOutputDTO{
		TempC: float32(weather),
		TempF: weather.ToF(),
		TempK: weather.ToK(),
	}

	return out, nil
}
