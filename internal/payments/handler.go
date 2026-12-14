package payments

import (
	"errors"
	"io"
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
	r.Post("/payments/webhook", h.webhook)

	r.Group(func(r chi.Router) {
		if mwAuth != nil {
			r.Use(mwAuth)
		}
		r.Post("/payments/checkout", h.checkout)
		r.Get("/payments/{id}", h.obtenerPago)

		r.Group(func(r chi.Router) {
			if mwAdmin != nil {
				r.Use(mwAdmin)
			}
			r.Post("/payments/{id}/refund", h.reembolsar)
		})
	})
}

func (h *Handler) checkout(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	rol, _ := middleware.ObtenerRolUsuario(r.Context())

	var sol SolicitudCheckout
	if err := utils.LeerJSON(w, r, &sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo de solicitud inválido")
		return
	}

	pago, err := h.servicio.Checkout(r.Context(), usuarioID, rol, sol)
	if err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusCreated, pago)
}

func (h *Handler) obtenerPago(w http.ResponseWriter, r *http.Request) {
	usuarioID, ok := middleware.ObtenerUsuarioID(r.Context())
	if !ok {
		utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	rol, _ := middleware.ObtenerRolUsuario(r.Context())

	pagoID, err := leerParametroID(r, "id")
	if err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "id de pago inválido")
		return
	}

	pago, err := h.servicio.ObtenerPago(r.Context(), usuarioID, rol, pagoID)
	if err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, pago)
}

func (h *Handler) webhook(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	cuerpo, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			utils.EscribirError(w, http.StatusRequestEntityTooLarge, "el cuerpo supera el límite de 1 MiB")
			return
		}
		utils.EscribirError(w, http.StatusBadRequest, "no se pudo leer el cuerpo del webhook")
		return
	}

	firma := r.Header.Get("X-Webhook-Signature")
	pago, err := h.servicio.ProcesarWebhook(r.Context(), cuerpo, firma)
	if err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, pago)
}

func (h *Handler) reembolsar(w http.ResponseWriter, r *http.Request) {
	pagoID, err := leerParametroID(r, "id")
	if err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "id de pago inválido")
		return
	}

	pago, err := h.servicio.Reembolsar(r.Context(), pagoID)
	if err != nil {
		manejarError(w, err)
		return
	}

	utils.EscribirJSON(w, http.StatusOK, pago)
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
