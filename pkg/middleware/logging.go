package middleware

import (
	"log"
	"net/http"
	"time"
)

type registradorEstado struct {
	http.ResponseWriter
	estado int
}

func (re *registradorEstado) WriteHeader(codigo int) {
	re.estado = codigo
	re.ResponseWriter.WriteHeader(codigo)
}

func RegistroPeticiones(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		reg := &registradorEstado{ResponseWriter: w, estado: http.StatusOK}
		siguiente.ServeHTTP(reg, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, reg.estado, time.Since(inicio))
	})
}
