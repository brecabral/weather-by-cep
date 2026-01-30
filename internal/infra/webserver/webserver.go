package webserver

import (
	"encoding/json"
	"net/http"

	"github.com/brecabral/weather-by-cep/internal/usecase"
)

type WebServer struct {
	addrHTTP    string
	ucTempByCEP *usecase.TempByCEP
}

func NewWebServer(addrHTTP string, uc *usecase.TempByCEP) WebServer {
	return WebServer{
		addrHTTP:    addrHTTP,
		ucTempByCEP: uc,
	}
}

func (ws *WebServer) AddHandler(str string, handler http.HandlerFunc) {
	http.HandleFunc(str, handler)
}

func (ws *WebServer) Start() error {
	return http.ListenAndServe(ws.addrHTTP, nil)
}

func (ws *WebServer) CEPHandler(w http.ResponseWriter, r *http.Request) {
	cep := r.URL.Query().Get("cep")
	result, err := ws.ucTempByCEP.Execute(usecase.TempByCEPInputDTO{Value: cep})
	if err != nil {
		handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]float32{
		"temp_C": result.TempC,
		"temp_F": result.TempF,
		"temp_K": result.TempK,
	})
}

func handleError(w http.ResponseWriter, err error) {
	switch err {
	case usecase.ErrInvalidCEP:
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)

	case usecase.ErrCEPNotFound:
		http.Error(w, err.Error(), http.StatusNotFound)

	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
