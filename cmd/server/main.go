package main

import (
	"github.com/brecabral/weather-by-cep/internal/infra/resolvers"
	"github.com/brecabral/weather-by-cep/internal/infra/webserver"
	"github.com/brecabral/weather-by-cep/internal/usecase"
)

func main() {
	ar := resolvers.NewAddrByCEP()
	wr := resolvers.NewWeatherByAddr()

	ucTempByCEP := usecase.NewTempByCEPUseCase(ar, wr)

	ws := webserver.NewWebServer(":8080", ucTempByCEP)
	ws.AddHandler("/", ws.CEPHandler)
	ws.Start()
}
