package resolvers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/brecabral/weather-by-cep/internal/entity"
)

type WeatherByAddr struct{}

func NewWeatherByAddr() *WeatherByAddr {
	return &WeatherByAddr{}
}

func (r *WeatherByAddr) GetWeather(in entity.Addr) (entity.Weather, error) {
	var out entity.Weather

	result, err := weatherAPIRequest(string(in))
	if err != nil {
		return out, err
	}

	out = entity.Weather(result)
	return out, nil
}

type weatherAPIResponse struct {
	Curr struct {
		TempC float32 `json:"temp_c"`
	} `json:"current"`
	Err *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func weatherAPIRequest(addr string) (float32, error) {
	encodeAddr := url.QueryEscape(addr)
	key := os.Getenv("WEATHER_API_KEY")
	if key == "" {
		log.Print("API KEY NOT FOUND")
		return 0, errors.New("Weather API KEY not found")
	}

	url := "https://api.weatherapi.com/v1/current.json?q=" + encodeAddr + "&key=" + key
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, errors.New("WeatherAPI Error")
	}

	var data weatherAPIResponse
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return 0, err
	}

	if data.Err != nil {
		return 0, errors.New(data.Err.Message)
	}

	return data.Curr.TempC, nil
}
