package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type cubetaCliente struct {
	conteo     int
	reinicioEn time.Time
}

func LimitePeticiones(peticionesPorMinuto int) func(http.Handler) http.Handler {
	var mu sync.Mutex
	clientes := make(map[string]*cubetaCliente)

	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}

			ahora := time.Now()
			mu.Lock()
			if len(clientes) > 200 {
				for k, v := range clientes {
					if ahora.After(v.reinicioEn) {
						delete(clientes, k)
					}
				}
			}
			cubeta, existe := clientes[ip]
			if !existe || ahora.After(cubeta.reinicioEn) {
				cubeta = &cubetaCliente{conteo: 0, reinicioEn: ahora.Add(time.Minute)}
				clientes[ip] = cubeta
			}
			cubeta.conteo++
			permitido := cubeta.conteo <= peticionesPorMinuto
			mu.Unlock()

			if !permitido {
				utils.EscribirError(w, http.StatusTooManyRequests, "límite de peticiones excedido")
				return
			}

			siguiente.ServeHTTP(w, r)
		})
	}
}
