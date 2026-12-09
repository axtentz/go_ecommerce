package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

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
	r.Post("/register", h.Registrar)
	r.Post("/login", h.IniciarSesion)
	r.Post("/refresh", h.Refrescar)

	r.Group(func(r chi.Router) {
		if mwAuth != nil {
			r.Use(mwAuth)
		}
		r.Post("/logout", h.CerrarSesion)
		r.Get("/me", h.Perfil)
	})
}

func (h *Handler) Registrar(w http.ResponseWriter, r *http.Request) {
	var sol SolicitudRegistro
	if err := decodificarJSON(r, &sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo JSON inválido")
		return
	}

	resp, err := h.servicio.Registrar(r.Context(), sol)
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusCreated, resp)
}

func (h *Handler) IniciarSesion(w http.ResponseWriter, r *http.Request) {
	var sol SolicitudLogin
	if err := decodificarJSON(r, &sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo JSON inválido")
		return
	}

	resp, err := h.servicio.IniciarSesion(r.Context(), sol)
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, resp)
}

func (h *Handler) Refrescar(w http.ResponseWriter, r *http.Request) {
	var sol SolicitudRefresco
	if err := decodificarJSON(r, &sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo JSON inválido")
		return
	}

	resp, err := h.servicio.Refrescar(r.Context(), sol)
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, resp)
}

func (h *Handler) CerrarSesion(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	var sol SolicitudLogout
	// Permitimos cuerpo vacío en logout para revocar todas las sesiones del usuario
	if err := decodificarJSON(r, &sol); err != nil && !errors.Is(err, io.EOF) {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo JSON inválido")
		return
	}

	if err := h.servicio.CerrarSesion(r.Context(), usuarioID, sol); err != nil {
		escribirErrorServicio(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, map[string]string{"message": "sesión cerrada"})
}

func (h *Handler) Perfil(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}

	usuario, err := h.servicio.ObtenerPerfil(r.Context(), usuarioID)
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, usuario)
}

func decodificarJSON(r *http.Request, destino any) error {
	return json.NewDecoder(r.Body).Decode(destino)
}

func escribirErrorServicio(w http.ResponseWriter, err error) {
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
