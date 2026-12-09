package orders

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

func (h *Handler) RegistrarRutas(r chi.Router, mwAuth, mwAdmin func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		if mwAuth != nil {
			r.Use(mwAuth)
		}
		r.Post("/orders", h.crearOrden)
		r.Get("/orders", h.listarOrdenes)
		r.Get("/orders/{id}", h.obtenerOrden)
		r.Post("/orders/{id}/cancel", h.cancelarOrden)

		r.Group(func(r chi.Router) {
			if mwAdmin != nil {
				r.Use(mwAdmin)
			}
			r.Put("/orders/{id}/status", h.actualizarEstado)
		})
	})
}

func (h *Handler) crearOrden(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var sol SolicitudCrearOrden
	if err := json.NewDecoder(r.Body).Decode(&sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo de solicitud inválido")
		return
	}

	orden, err := h.servicio.CrearOrden(r.Context(), usuarioID, sol.DireccionEnvio)
	if err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusCreated, orden)
}

func (h *Handler) listarOrdenes(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	ordenes, err := h.servicio.ListarOrdenes(r.Context(), usuarioID)
	if err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, ordenes)
}

func (h *Handler) obtenerOrden(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	rol, _ := middleware.ObtenerRolUsuario(r.Context())

	ordenID, err := leerParametroID(r, "id")
	if err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "id de orden inválido")
		return
	}

	orden, err := h.servicio.ObtenerOrdenPorID(r.Context(), usuarioID, rol, ordenID)
	if err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, orden)
}

func (h *Handler) cancelarOrden(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	rol, _ := middleware.ObtenerRolUsuario(r.Context())

	ordenID, err := leerParametroID(r, "id")
	if err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "id de orden inválido")
		return
	}

	orden, err := h.servicio.CancelarOrden(r.Context(), usuarioID, rol, ordenID)
	if err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, orden)
}

func (h *Handler) actualizarEstado(w http.ResponseWriter, r *http.Request) {
	ordenID, err := leerParametroID(r, "id")
	if err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "id de orden inválido")
		return
	}

	var sol SolicitudActualizarEstado
	if err := json.NewDecoder(r.Body).Decode(&sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo de solicitud inválido")
		return
	}

	orden, err := h.servicio.ActualizarEstado(r.Context(), ordenID, sol.Estado)
	if err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, orden)
}

func leerParametroID(r *http.Request, clave string) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, clave), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("id inválido")
	}
	return id, nil
}

func manejarError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, utils.ErrValidacion):
		utils.EscribirError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, utils.ErrNoAutorizado):
		utils.EscribirError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, utils.ErrProhibido):
		utils.EscribirError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, utils.ErrNoEncontrado):
		utils.EscribirError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, utils.ErrConflicto), errors.Is(err, utils.ErrSinStock):
		utils.EscribirError(w, http.StatusConflict, err.Error())
	default:
		utils.EscribirError(w, http.StatusInternalServerError, "error interno del servidor")
	}
}
