package utils

import (
	"encoding/json"
	"net/http"
)

func EscribirJSON(w http.ResponseWriter, estado int, datos any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	_ = json.NewEncoder(w).Encode(datos)
}

func EscribirError(w http.ResponseWriter, estado int, mensaje string) {
	EscribirJSON(w, estado, map[string]string{"error": mensaje})
}
