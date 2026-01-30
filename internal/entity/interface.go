package entity

type AddrResolver interface {
	GetAddr(cep CEP) (Addr, error)
}

type WeatherResolver interface {
	GetWeather(addr Addr) (Weather, error)
}
