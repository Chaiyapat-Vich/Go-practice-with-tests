package convert

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func toFahrenheit(c int) float64 {
	f := (float64(c*9) / 5) + 32

	return f
}

type Result struct {
	Celsius    int     `json:"celsius"`
	Fahrenheit float64 `json:"fahrenheit"`
}

func Convert(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("c")
	celsius, err := strconv.Atoi(text)

	if err != nil {
		http.Error(w, "celsius must be number", http.StatusBadRequest)
		return
	}
	if celsius < -273 {
		http.Error(w, "celsius can't be lower than -273", http.StatusBadRequest)
		return
	}

	fahren := toFahrenheit(celsius)

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(Result{Celsius: celsius,Fahrenheit: fahren })
}
