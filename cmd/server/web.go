package main

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/axtentz/go_ecommerce/internal/products"
	"github.com/axtentz/go_ecommerce/pkg/utils"
	"github.com/go-chi/chi/v5"
)

// CatalogoLectura desacopla la capa web del repositorio SQLite concreto
type CatalogoLectura interface {
	ListarProductos(ctx context.Context, filtro products.FiltroProducto) (*products.PaginaProductos, error)
	ListarCategorias(ctx context.Context) ([]products.Categoria, error)
	ObtenerProducto(ctx context.Context, id int64) (*products.Producto, error)
}

type controladorWeb struct {
	catalogo   CatalogoLectura
	plantillas map[string]*template.Template
}

func nuevoControladorWeb(catalogo CatalogoLectura, carpetaPlantillas string) (*controladorWeb, error) {
	paginas := []string{
		"home.html",
		"products.html",
		"product_detail.html",
		"cart.html",
		"login.html",
		"register.html",
		"admin/dashboard.html",
	}

	rutaBase := filepath.Join(carpetaPlantillas, "base.html")
	plantillas := make(map[string]*template.Template, len(paginas))
	for _, pagina := range paginas {
		t, err := template.ParseFiles(rutaBase, filepath.Join(carpetaPlantillas, pagina))
		if err != nil {
			return nil, err
		}
		plantillas[pagina] = t
	}

	return &controladorWeb{
		catalogo:   catalogo,
		plantillas: plantillas,
	}, nil
}

func (cw *controladorWeb) renderizar(w http.ResponseWriter, pagina string, datos any) {
	t, ok := cw.plantillas[pagina]
	if !ok {
		http.Error(w, "plantilla no encontrada", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", datos); err != nil {
		log.Printf("error renderizando %s: %v", pagina, err)
		http.Error(w, "error al renderizar la página", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}

func (cw *controladorWeb) Inicio(w http.ResponseWriter, r *http.Request) {
	pagina, err := cw.catalogo.ListarProductos(r.Context(), products.FiltroProducto{Pagina: 1, Limite: 6})
	if err != nil {
		http.Error(w, "error al cargar productos", http.StatusInternalServerError)
		return
	}
	cw.renderizar(w, "home.html", map[string]any{
		"Products": pagina.Items,
	})
}

func (cw *controladorWeb) Productos(w http.ResponseWriter, r *http.Request) {
	buscar := r.URL.Query().Get("search")
	categoriaID, _ := strconv.ParseInt(r.URL.Query().Get("category_id"), 10, 64)
	numPagina, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if numPagina <= 0 {
		numPagina = 1
	}

	categorias, err := cw.catalogo.ListarCategorias(r.Context())
	if err != nil {
		http.Error(w, "error al cargar categorías", http.StatusInternalServerError)
		return
	}

	pagina, err := cw.catalogo.ListarProductos(r.Context(), products.FiltroProducto{
		Buscar:      buscar,
		CategoriaID: categoriaID,
		Pagina:      numPagina,
		Limite:      24,
	})
	if err != nil {
		http.Error(w, "error al cargar productos", http.StatusInternalServerError)
		return
	}

	cw.renderizar(w, "products.html", map[string]any{
		"Products":           pagina.Items,
		"Categories":         categorias,
		"Search":             buscar,
		"SelectedCategoryID": categoriaID,
	})
}

func (cw *controladorWeb) DetalleProducto(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}

	producto, err := cw.catalogo.ObtenerProducto(r.Context(), id)
	if err != nil {
		if errors.Is(err, utils.ErrNoEncontrado) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "error al cargar el producto", http.StatusInternalServerError)
		return
	}

	cw.renderizar(w, "product_detail.html", map[string]any{
		"Product": producto,
	})
}

func (cw *controladorWeb) Carrito(w http.ResponseWriter, r *http.Request) {
	cw.renderizar(w, "cart.html", nil)
}

func (cw *controladorWeb) Login(w http.ResponseWriter, r *http.Request) {
	cw.renderizar(w, "login.html", nil)
}

func (cw *controladorWeb) Registro(w http.ResponseWriter, r *http.Request) {
	cw.renderizar(w, "register.html", nil)
}

func (cw *controladorWeb) Admin(w http.ResponseWriter, r *http.Request) {
	cw.renderizar(w, "admin/dashboard.html", nil)
}
