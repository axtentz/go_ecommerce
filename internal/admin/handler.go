package admin

import (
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
		if mwAdmin != nil {
			r.Use(mwAdmin)
		}
		r.Get("/admin/dashboard", h.obtenerDashboard)
		r.Get("/admin/users", h.listarUsuarios)
		r.Put("/admin/users/{id}/role", h.actualizarRolUsuario)
		r.Delete("/admin/users/{id}", h.desactivarUsuario)
		r.Get("/admin/orders", h.listarOrdenes)
	})
}

func (h *Handler) obtenerDashboard(w http.ResponseWriter, r *http.Request) {
	resumen, err := h.servicio.ObtenerDashboard(r.Context())
	if err != nil {
		manejarError(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, resumen)
}

func (h *Handler) listarUsuarios(w http.ResponseWriter, r *http.Request) {
	usuarios, err := h.servicio.ListarUsuarios(r.Context())
	if err != nil {
		manejarError(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, usuarios)
}

func (h *Handler) actualizarRolUsuario(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	usuarioID, err := leerParametroID(r, "id")
	if err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "id de usuario inválido")
		return
	}

	var sol SolicitudRol
	if err := utils.LeerJSON(w, r, &sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo de solicitud inválido")
		return
	}

	if err := h.servicio.ActualizarRolUsuario(r.Context(), adminID, usuarioID, sol.Rol); err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, map[string]string{"message": "rol actualizado"})
}

func (h *Handler) desactivarUsuario(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	usuarioID, err := leerParametroID(r, "id")
	if err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "id de usuario inválido")
		return
	}

	if err := h.servicio.DesactivarUsuario(r.Context(), adminID, usuarioID); err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, map[string]string{"message": "usuario desactivado"})
}

func (h *Handler) listarOrdenes(w http.ResponseWriter, r *http.Request) {
	ordenes, err := h.servicio.ListarOrdenes(r.Context())
	if err != nil {
		manejarError(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, ordenes)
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
	case errors.Is(err, utils.ErrConflicto):
		utils.EscribirError(w, http.StatusConflict, err.Error())
	default:
		utils.EscribirError(w, http.StatusInternalServerError, "error interno del servidor")
	}
}
