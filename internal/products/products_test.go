package products

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/axtentz/go_ecommerce/pkg/database"
	"github.com/axtentz/go_ecommerce/pkg/middleware"
	"github.com/axtentz/go_ecommerce/pkg/utils"
	"github.com/go-chi/chi/v5"
)

func prepararBDParaPrueba(t *testing.T) *sql.DB {
	t.Helper()
	bd, err := database.Abrir(":memory:")
	if err != nil {
		t.Fatalf("abrir bd: %v", err)
	}
	t.Cleanup(func() { _ = bd.Close() })

	if err := database.EjecutarMigraciones(bd, "../../migrations"); err != nil {
		t.Fatalf("ejecutar migraciones: %v", err)
	}
	return bd
}

func prepararServicioPrueba(t *testing.T) *Servicio {
	t.Helper()
	bd := prepararBDParaPrueba(t)
	repo := NuevoRepositorio(bd)
	return NuevoServicio(repo)
}

func TestCategoriasCRUD(t *testing.T) {
	servicio := prepararServicioPrueba(t)
	ctx := context.Background()

	// Lista vacía al inicio
	categorias, err := servicio.ListarCategorias(ctx)
	if err != nil {
		t.Fatalf("listar categorías: %v", err)
	}
	if len(categorias) != 0 {
		t.Fatalf("se esperaban 0 categorías, se obtuvieron %d", len(categorias))
	}

	// Error de validación con nombre vacío
	if _, err := servicio.CrearCategoria(ctx, SolicitudCrearCategoria{Nombre: "   "}); !errors.Is(err, utils.ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion, se obtuvo %v", err)
	}

	// Crear categorías
	c1, err := servicio.CrearCategoria(ctx, SolicitudCrearCategoria{Nombre: "Electronics", Descripcion: "Devices"})
	if err != nil {
		t.Fatalf("crear categoría 1: %v", err)
	}
	if c1.ID <= 0 || c1.Nombre != "Electronics" {
		t.Fatalf("categoría inesperada: %+v", c1)
	}

	if _, err := servicio.CrearCategoria(ctx, SolicitudCrearCategoria{Nombre: "Books", Descripcion: "Printed books"}); err != nil {
		t.Fatalf("crear categoría 2: %v", err)
	}

	// Categoría duplicada devuelve ErrConflicto
	if _, err := servicio.CrearCategoria(ctx, SolicitudCrearCategoria{Nombre: "Electronics"}); !errors.Is(err, utils.ErrConflicto) {
		t.Fatalf("se esperaba ErrConflicto, se obtuvo %v", err)
	}

	// Listar ordenadas alfabéticamente por nombre
	categorias, err = servicio.ListarCategorias(ctx)
	if err != nil {
		t.Fatalf("listar categorías: %v", err)
	}
	if len(categorias) != 2 {
		t.Fatalf("se esperaban 2 categorías, se obtuvieron %d", len(categorias))
	}
	if categorias[0].Nombre != "Books" || categorias[1].Nombre != "Electronics" {
		t.Fatalf("se esperaba [Books, Electronics], se obtuvo [%s, %s]", categorias[0].Nombre, categorias[1].Nombre)
	}
}

func TestProductosCRUDYValidacion(t *testing.T) {
	servicio := prepararServicioPrueba(t)
	ctx := context.Background()

	cat, err := servicio.CrearCategoria(ctx, SolicitudCrearCategoria{Nombre: "Peripherals"})
	if err != nil {
		t.Fatalf("crear categoría: %v", err)
	}

	casosInvalidos := []struct {
		nombre string
		sol    SolicitudCrearProducto
	}{
		{"sin categoría", SolicitudCrearProducto{CategoriaID: 0, Nombre: "Mouse", Precio: 10, Stock: 5}},
		{"sin nombre", SolicitudCrearProducto{CategoriaID: cat.ID, Nombre: "  ", Precio: 10, Stock: 5}},
		{"precio negativo", SolicitudCrearProducto{CategoriaID: cat.ID, Nombre: "Mouse", Precio: -1, Stock: 5}},
		{"stock negativo", SolicitudCrearProducto{CategoriaID: cat.ID, Nombre: "Mouse", Precio: 10, Stock: -2}},
		{"categoría inexistente", SolicitudCrearProducto{CategoriaID: 999, Nombre: "Mouse", Precio: 10, Stock: 5}},
	}
	for _, caso := range casosInvalidos {
		if _, err := servicio.CrearProducto(ctx, caso.sol); !errors.Is(err, utils.ErrValidacion) {
			t.Fatalf("%s: se esperaba ErrValidacion, se obtuvo %v", caso.nombre, err)
		}
	}

	// Crear producto
	creado, err := servicio.CrearProducto(ctx, SolicitudCrearProducto{
		CategoriaID: cat.ID,
		Nombre:      "Mechanical Keyboard",
		Descripcion: "RGB switches",
		Precio:      99.50,
		Stock:       15,
		ImagenURL:   "/images/kb.png",
	})
	if err != nil {
		t.Fatalf("crear producto: %v", err)
	}
	if creado.ID <= 0 || creado.NombreCategoria != "Peripherals" || !creado.Activo {
		t.Fatalf("producto creado inesperado: %+v", creado)
	}

	// Obtener producto
	obtenido, err := servicio.ObtenerProducto(ctx, creado.ID)
	if err != nil {
		t.Fatalf("obtener producto: %v", err)
	}
	if obtenido.Nombre != "Mechanical Keyboard" || obtenido.Precio != 99.50 {
		t.Fatalf("producto obtenido inesperado: %+v", obtenido)
	}

	// Actualizar producto
	actualizado, err := servicio.ActualizarProducto(ctx, creado.ID, SolicitudActualizarProducto{
		CategoriaID: cat.ID,
		Nombre:      "Mechanical Keyboard Pro",
		Descripcion: "Updated",
		Precio:      120.00,
		Stock:       10,
		ImagenURL:   "/images/kb-pro.png",
	})
	if err != nil {
		t.Fatalf("actualizar producto: %v", err)
	}
	if actualizado.Nombre != "Mechanical Keyboard Pro" || actualizado.Precio != 120.00 || actualizado.Stock != 10 {
		t.Fatalf("producto actualizado inesperado: %+v", actualizado)
	}

	// Eliminado lógico
	if err := servicio.EliminarProducto(ctx, creado.ID); err != nil {
		t.Fatalf("eliminar producto: %v", err)
	}

	// Un producto eliminado lógicamente no debe volver a consultarse ni actualizarse
	if _, err := servicio.ObtenerProducto(ctx, creado.ID); !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado tras eliminar, se obtuvo %v", err)
	}
	if err := servicio.EliminarProducto(ctx, creado.ID); !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado en segundo eliminado, se obtuvo %v", err)
	}
	if _, err := servicio.ActualizarProducto(ctx, creado.ID, SolicitudActualizarProducto{
		CategoriaID: cat.ID,
		Nombre:      "X",
		Precio:      1,
		Stock:       1,
	}); !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado al actualizar eliminado, se obtuvo %v", err)
	}
}

func TestListarProductosFiltroYPaginacion(t *testing.T) {
	servicio := prepararServicioPrueba(t)
	ctx := context.Background()

	cat1, err := servicio.CrearCategoria(ctx, SolicitudCrearCategoria{Nombre: "Laptops"})
	if err != nil {
		t.Fatalf("crear cat1: %v", err)
	}
	cat2, err := servicio.CrearCategoria(ctx, SolicitudCrearCategoria{Nombre: "Audio"})
	if err != nil {
		t.Fatalf("crear cat2: %v", err)
	}

	p1, _ := servicio.CrearProducto(ctx, SolicitudCrearProducto{CategoriaID: cat1.ID, Nombre: "ThinkPad X1", Precio: 1500, Stock: 5})
	_, _ = servicio.CrearProducto(ctx, SolicitudCrearProducto{CategoriaID: cat1.ID, Nombre: "MacBook Pro", Precio: 2200, Stock: 3})
	_, _ = servicio.CrearProducto(ctx, SolicitudCrearProducto{CategoriaID: cat1.ID, Nombre: "Dell XPS", Precio: 1400, Stock: 4})
	_, _ = servicio.CrearProducto(ctx, SolicitudCrearProducto{CategoriaID: cat2.ID, Nombre: "Sony Headphones", Precio: 300, Stock: 20})
	eliminado, _ := servicio.CrearProducto(ctx, SolicitudCrearProducto{CategoriaID: cat2.ID, Nombre: "Old Speaker", Precio: 50, Stock: 2})
	if err := servicio.EliminarProducto(ctx, eliminado.ID); err != nil {
		t.Fatalf("eliminar producto: %v", err)
	}

	// Búsqueda sin distinguir mayúsculas/minúsculas
	pagina, err := servicio.ListarProductos(ctx, FiltroProducto{Buscar: "thinkpad"})
	if err != nil {
		t.Fatalf("buscar productos: %v", err)
	}
	if pagina.Total != 1 || len(pagina.Items) != 1 || pagina.Items[0].ID != p1.ID {
		t.Fatalf("se esperaba 1 resultado ThinkPad, se obtuvo %+v", pagina)
	}

	// Filtrar por categoría (excluye los eliminados)
	pagina, err = servicio.ListarProductos(ctx, FiltroProducto{CategoriaID: cat2.ID})
	if err != nil {
		t.Fatalf("filtrar por categoría: %v", err)
	}
	if pagina.Total != 1 || len(pagina.Items) != 1 || pagina.Items[0].Nombre != "Sony Headphones" {
		t.Fatalf("se esperaba 1 producto activo en Audio, se obtuvo %+v", pagina)
	}

	// Paginación sobre los 4 productos activos
	pagina1, err := servicio.ListarProductos(ctx, FiltroProducto{Pagina: 1, Limite: 2})
	if err != nil {
		t.Fatalf("página 1: %v", err)
	}
	if pagina1.Total != 4 || len(pagina1.Items) != 2 || pagina1.Pagina != 1 || pagina1.Limite != 2 {
		t.Fatalf("página 1 inesperada: %+v", pagina1)
	}

	pagina2, err := servicio.ListarProductos(ctx, FiltroProducto{Pagina: 2, Limite: 2})
	if err != nil {
		t.Fatalf("página 2: %v", err)
	}
	if pagina2.Total != 4 || len(pagina2.Items) != 2 || pagina2.Pagina != 2 {
		t.Fatalf("página 2 inesperada: %+v", pagina2)
	}
}

func TestRutasHandlerYPermisos(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	repo := NuevoRepositorio(bd)
	servicio := NuevoServicio(repo)
	handler := NuevoHandler(servicio)

	secreto := "test-secret-key"
	emisor := "test-issuer"
	audiencia := "test-audience"

	r := chi.NewRouter()
	handler.RegistrarRutas(
		r,
		middleware.RequiereAuth(secreto, emisor, audiencia),
		middleware.RequiereAdmin,
	)

	tokenAdmin, err := utils.GenerarTokenAcceso(1, "admin@test.com", "admin", secreto, emisor, audiencia, 15*time.Minute)
	if err != nil {
		t.Fatalf("generar token admin: %v", err)
	}
	tokenUsuario, err := utils.GenerarTokenAcceso(2, "user@test.com", "user", secreto, emisor, audiencia, 15*time.Minute)
	if err != nil {
		t.Fatalf("generar token usuario: %v", err)
	}

	// 1. POST /categories sin autenticar -> 401
	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`{"name":"Gaming"}`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 sin token en POST /categories, se obtuvo %d", rec.Code)
	}

	// 2. POST /categories con usuario normal -> 403
	req = httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`{"name":"Gaming"}`))
	req.Header.Set("Authorization", "Bearer "+tokenUsuario)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 para usuario normal en POST /categories, se obtuvo %d", rec.Code)
	}

	// 3. POST /categories con admin -> 201
	req = httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`{"name":"Gaming","description":"Consoles"}`))
	req.Header.Set("Authorization", "Bearer "+tokenAdmin)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 para admin en POST /categories, se obtuvo %d: %s", rec.Code, rec.Body.String())
	}
	var cat Categoria
	if err := json.NewDecoder(rec.Body).Decode(&cat); err != nil {
		t.Fatalf("decodificar categoría: %v", err)
	}

	// 4. GET /categories público -> 200
	req = httptest.NewRequest(http.MethodGet, "/categories", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en GET /categories, se obtuvo %d", rec.Code)
	}

	// 5. POST /products con admin -> 201
	cuerpo := fmt.Sprintf(`{"category_id":%d,"name":"Gamepad","description":"Wireless","price":59.99,"stock":10}`, cat.ID)
	req = httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(cuerpo))
	req.Header.Set("Authorization", "Bearer "+tokenAdmin)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 para admin en POST /products, se obtuvo %d: %s", rec.Code, rec.Body.String())
	}
	var prod Producto
	if err := json.NewDecoder(rec.Body).Decode(&prod); err != nil {
		t.Fatalf("decodificar producto: %v", err)
	}

	// 6. GET /products y GET /products/{id} públicos -> 200
	req = httptest.NewRequest(http.MethodGet, "/products?search=game&page=1&limit=5", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en GET /products, se obtuvo %d", rec.Code)
	}
	var pagina PaginaProductos
	if err := json.NewDecoder(rec.Body).Decode(&pagina); err != nil {
		t.Fatalf("decodificar página de productos: %v", err)
	}
	if pagina.Total != 1 || len(pagina.Items) != 1 {
		t.Fatalf("página inesperada: %+v", pagina)
	}

	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/products/%d", prod.ID), nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en GET /products/{id}, se obtuvo %d", rec.Code)
	}

	// 7. PUT /products/{id} con admin -> 200
	cuerpoActualizar := fmt.Sprintf(`{"category_id":%d,"name":"Gamepad Pro","description":"Updated","price":69.99,"stock":8}`, cat.ID)
	req = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/products/%d", prod.ID), bytes.NewBufferString(cuerpoActualizar))
	req.Header.Set("Authorization", "Bearer "+tokenAdmin)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 para admin en PUT /products/{id}, se obtuvo %d: %s", rec.Code, rec.Body.String())
	}

	// 8. DELETE /products/{id} con admin -> 200 y luego GET -> 404
	req = httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/products/%d", prod.ID), nil)
	req.Header.Set("Authorization", "Bearer "+tokenAdmin)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 para admin en DELETE /products/{id}, se obtuvo %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/products/%d", prod.ID), nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("se esperaba 404 para producto eliminado en GET /products/{id}, se obtuvo %d", rec.Code)
	}
}

func TestBuscarPorDescripcionYEliminarLimpiaCarrito(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	repo := NuevoRepositorio(bd)
	servicio := NuevoServicio(repo)
	ctx := context.Background()

	cat, err := servicio.CrearCategoria(ctx, SolicitudCrearCategoria{Nombre: "Monitores"})
	if err != nil {
		t.Fatalf("crear categoría: %v", err)
	}

	prod1, err := servicio.CrearProducto(ctx, SolicitudCrearProducto{
		CategoriaID: cat.ID,
		Nombre:      "Monitor 27",
		Descripcion: "Pantalla IPS antirreflejo 4K",
		Precio:      350,
		Stock:       6,
	})
	if err != nil {
		t.Fatalf("crear prod1: %v", err)
	}

	prod2, err := servicio.CrearProducto(ctx, SolicitudCrearProducto{
		CategoriaID: cat.ID,
		Nombre:      "Soporte VESA",
		Descripcion: "Brazo articulado de acero",
		Precio:      45,
		Stock:       12,
	})
	if err != nil {
		t.Fatalf("crear prod2: %v", err)
	}

	// Búsqueda por coincidencia en description (sin coincidir en name)
	pagina, err := servicio.ListarProductos(ctx, FiltroProducto{Buscar: "ANTIRREFLEJO"})
	if err != nil {
		t.Fatalf("listar por descripción: %v", err)
	}
	if pagina.Total != 1 || len(pagina.Items) != 1 || pagina.Items[0].ID != prod1.ID {
		t.Fatalf("se esperaba encontrar prod1 por su descripción, se obtuvo %+v", pagina)
	}

	// Insertamos un usuario y ambos productos en cart_items
	resUser, err := bd.Exec(`INSERT INTO users (name, email, password_hash, role, active) VALUES ('Cliente', 'cliente@test.com', 'hash', 'user', 1)`)
	if err != nil {
		t.Fatalf("insertar usuario de prueba: %v", err)
	}
	usuarioID, _ := resUser.LastInsertId()

	if _, err := bd.Exec(`INSERT INTO cart_items (user_id, product_id, quantity) VALUES (?, ?, 2), (?, ?, 1)`, usuarioID, prod1.ID, usuarioID, prod2.ID); err != nil {
		t.Fatalf("insertar items en carrito: %v", err)
	}

	// Al eliminar lógicamente prod1 se deben limpiar sus filas de cart_items sin tocar prod2
	if err := servicio.EliminarProducto(ctx, prod1.ID); err != nil {
		t.Fatalf("eliminar prod1: %v", err)
	}

	var enCarritoProd1, enCarritoProd2 int
	if err := bd.QueryRow(`SELECT COUNT(*) FROM cart_items WHERE product_id = ?`, prod1.ID).Scan(&enCarritoProd1); err != nil {
		t.Fatalf("contar cart_items prod1: %v", err)
	}
	if err := bd.QueryRow(`SELECT COUNT(*) FROM cart_items WHERE product_id = ?`, prod2.ID).Scan(&enCarritoProd2); err != nil {
		t.Fatalf("contar cart_items prod2: %v", err)
	}
	if enCarritoProd1 != 0 {
		t.Errorf("se esperaban 0 filas en cart_items para prod1 eliminado, quedaron %d", enCarritoProd1)
	}
	if enCarritoProd2 != 1 {
		t.Errorf("se esperaba 1 fila en cart_items para prod2 activo, quedaron %d", enCarritoProd2)
	}
}
