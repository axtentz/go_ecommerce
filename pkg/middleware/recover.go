package middleware

import (
	"log"
	"net/http"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

// RecuperarPanico evita que un panic inesperado tumbe todo el servidor HTTP
func RecuperarPanico(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recuperado en %s %s: %v", r.Method, r.URL.Path, err)
				utils.EscribirError(w, http.StatusInternalServerError, "error interno del servidor")
			}
		}()
		siguiente.ServeHTTP(w, r)
	})
}
