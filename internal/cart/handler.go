package cart

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/axtentz/go_ecommerce/pkg/middleware"
	"github.com/axtentz/go_ecommerce/pkg/utils"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	servicio *Servicio
}

func NuevoHandler(servicio *Servicio) *Handler {
	return &Handler{servicio: servicio}
}

func (h *Handler) RegistrarRutas(r chi.Router, mwAuth func(http.Handler) http.Handler) {
	// Todas las rutas del carrito requieren usuario autenticado
	r.Group(func(r chi.Router) {
		if mwAuth != nil {
			r.Use(mwAuth)
		}
		r.Get("/cart", h.obtenerCarrito)
		r.Post("/cart/items", h.agregarItem)
		r.Put("/cart/items/{id}", h.actualizarItem)
		r.Delete("/cart/items/{id}", h.eliminarItem)
		r.Delete("/cart", h.vaciarCarrito)
	})
}

func (h *Handler) obtenerCarrito(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := extraerUsuarioID(w, r)
	if !ok {
		return
	}

	carrito, err := h.servicio.ObtenerCarrito(r.Context(), usuarioID)
	if err != nil {
		escribirErrorDominio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, carrito)
}

func (h *Handler) agregarItem(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := extraerUsuarioID(w, r)
	if !ok {
		return
	}

	var req SolicitudAgregarItem
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo de solicitud inválido")
		return
	}

	carrito, err := h.servicio.AgregarItem(r.Context(), usuarioID, req)
	if err != nil {
		escribirErrorDominio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusCreated, carrito)
}

func (h *Handler) actualizarItem(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := extraerUsuarioID(w, r)
	if !ok {
		return
	}

	itemID, err := leerParametroID(r, "id")
	if err != nil || itemID <= 0 {
		utils.EscribirError(w, http.StatusBadRequest, "id de item inválido")
		return
	}

	var req SolicitudActualizarItem
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo de solicitud inválido")
		return
	}

	carrito, err := h.servicio.ActualizarCantidad(r.Context(), usuarioID, itemID, req)
	if err != nil {
		escribirErrorDominio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, carrito)
}

func (h *Handler) eliminarItem(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := extraerUsuarioID(w, r)
	if !ok {
		return
	}

	itemID, err := leerParametroID(r, "id")
	if err != nil || itemID <= 0 {
		utils.EscribirError(w, http.StatusBadRequest, "id de item inválido")
		return
	}

	if err := h.servicio.EliminarItem(r.Context(), usuarioID, itemID); err != nil {
		escribirErrorDominio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, map[string]string{"message": "item eliminado"})
}

func (h *Handler) vaciarCarrito(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := extraerUsuarioID(w, r)
	if !ok {
		return
	}

	if err := h.servicio.Vaciar(r.Context(), usuarioID); err != nil {
		escribirErrorDominio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, map[string]string{"message": "carrito vaciado"})
}

func extraerUsuarioID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	usuarioID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok || usuarioID <= 0 {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return 0, false
	}
	return usuarioID, true
}

func leerParametroID(r *http.Request, clave string) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, clave), 10, 64)
}

func escribirErrorDominio(w http.ResponseWriter, err error) {
	// Traducimos los errores de negocio al código HTTP correspondiente
	switch {
	case errors.Is(err, utils.ErrValidacion):
		utils.EscribirError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, utils.ErrNoEncontrado):
		utils.EscribirError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, utils.ErrSinStock):
		utils.EscribirError(w, http.StatusConflict, err.Error())
	case errors.Is(err, utils.ErrNoAutorizado):
		utils.EscribirError(w, http.StatusUnauthorized, err.Error())
	default:
		utils.EscribirError(w, http.StatusInternalServerError, "error interno del servidor")
	}
}
