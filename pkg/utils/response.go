package utils

import (
	"encoding/json"
	"net/http"
)

func EscribirJSON(w http.ResponseWriter, estado int, datos any) {
	cuerpo, err := json.Marshal(datos)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"error al serializar respuesta"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	_, _ = w.Write(cuerpo)
}

func EscribirError(w http.ResponseWriter, estado int, mensaje string) {
	EscribirJSON(w, estado, map[string]string{"error": mensaje})
}

// LeerJSON limita el tamaño del body a 1 MiB y decodifica el JSON en destino
func LeerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(destino)
}
