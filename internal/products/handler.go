package products

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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
	r.Get("/categories", h.ListarCategorias)
	r.Get("/products", h.ListarProductos)
	r.Get("/products/{id}", h.ObtenerProducto)

	// Las rutas de escritura requieren sesión válida y rol de administrador
	r.Group(func(r chi.Router) {
		if mwAuth != nil {
			r.Use(mwAuth)
		}
		if mwAdmin != nil {
			r.Use(mwAdmin)
		}
		r.Post("/categories", h.CrearCategoria)
		r.Post("/products", h.CrearProducto)
		r.Put("/products/{id}", h.ActualizarProducto)
		r.Delete("/products/{id}", h.EliminarProducto)
	})
}

func (h *Handler) ListarCategorias(w http.ResponseWriter, r *http.Request) {
	categorias, err := h.servicio.ListarCategorias(r.Context())
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, categorias)
}

func (h *Handler) CrearCategoria(w http.ResponseWriter, r *http.Request) {
	var sol SolicitudCrearCategoria
	if err := json.NewDecoder(r.Body).Decode(&sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo de solicitud inválido")
		return
	}

	categoria, err := h.servicio.CrearCategoria(r.Context(), sol)
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusCreated, categoria)
}

func (h *Handler) ListarProductos(w http.ResponseWriter, r *http.Request) {
	consulta := r.URL.Query()
	filtro := FiltroProducto{
		Buscar: consulta.Get("search"),
	}

	if valor := consulta.Get("category_id"); valor != "" {
		categoriaID, err := strconv.ParseInt(valor, 10, 64)
		if err != nil || categoriaID <= 0 {
			utils.EscribirError(w, http.StatusBadRequest, "category_id inválido")
			return
		}
		filtro.CategoriaID = categoriaID
	}
	if valor := consulta.Get("page"); valor != "" {
		pagina, err := strconv.Atoi(valor)
		if err != nil || pagina < 1 {
			utils.EscribirError(w, http.StatusBadRequest, "page inválido")
			return
		}
		filtro.Pagina = pagina
	}
	if valor := consulta.Get("limit"); valor != "" {
		limite, err := strconv.Atoi(valor)
		if err != nil || limite < 1 {
			utils.EscribirError(w, http.StatusBadRequest, "limit inválido")
			return
		}
		filtro.Limite = limite
	}

	pagina, err := h.servicio.ListarProductos(r.Context(), filtro)
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, pagina)
}

func (h *Handler) ObtenerProducto(w http.ResponseWriter, r *http.Request) {
	id, err := obtenerParamID(r, "id")
	if err != nil || id <= 0 {
		utils.EscribirError(w, http.StatusBadRequest, "id de producto inválido")
		return
	}

	producto, err := h.servicio.ObtenerProducto(r.Context(), id)
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, producto)
}

func (h *Handler) CrearProducto(w http.ResponseWriter, r *http.Request) {
	var sol SolicitudCrearProducto
	if err := json.NewDecoder(r.Body).Decode(&sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo de solicitud inválido")
		return
	}

	producto, err := h.servicio.CrearProducto(r.Context(), sol)
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusCreated, producto)
}

func (h *Handler) ActualizarProducto(w http.ResponseWriter, r *http.Request) {
	id, err := obtenerParamID(r, "id")
	if err != nil || id <= 0 {
		utils.EscribirError(w, http.StatusBadRequest, "id de producto inválido")
		return
	}

	var sol SolicitudActualizarProducto
	if err := json.NewDecoder(r.Body).Decode(&sol); err != nil {
		utils.EscribirError(w, http.StatusBadRequest, "cuerpo de solicitud inválido")
		return
	}

	producto, err := h.servicio.ActualizarProducto(r.Context(), id, sol)
	if err != nil {
		escribirErrorServicio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, producto)
}

func (h *Handler) EliminarProducto(w http.ResponseWriter, r *http.Request) {
	id, err := obtenerParamID(r, "id")
	if err != nil || id <= 0 {
		utils.EscribirError(w, http.StatusBadRequest, "id de producto inválido")
		return
	}

	if err := h.servicio.EliminarProducto(r.Context(), id); err != nil {
		escribirErrorServicio(w, err)
		return
	}
	utils.EscribirJSON(w, http.StatusOK, map[string]string{"message": "producto eliminado"})
}

func obtenerParamID(r *http.Request, clave string) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, clave), 10, 64)
}

func escribirErrorServicio(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, utils.ErrNoEncontrado):
		utils.EscribirError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, utils.ErrConflicto):
		utils.EscribirError(w, http.StatusConflict, err.Error())
	case errors.Is(err, utils.ErrValidacion):
		utils.EscribirError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, utils.ErrNoAutorizado):
		utils.EscribirError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, utils.ErrProhibido):
		utils.EscribirError(w, http.StatusForbidden, err.Error())
	default:
		utils.EscribirError(w, http.StatusInternalServerError, "error interno del servidor")
	}
}
