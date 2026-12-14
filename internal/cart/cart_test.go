package cart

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

	"github.com/axtentz/go_ecommerce/pkg/database"
	"github.com/axtentz/go_ecommerce/pkg/middleware"
	"github.com/axtentz/go_ecommerce/pkg/utils"
	"github.com/go-chi/chi/v5"
)

func prepararBDPrueba(t *testing.T) *sql.DB {
	t.Helper()

	bd, err := database.Abrir(":memory:")
	if err != nil {
		t.Fatalf("abrir bd: %v", err)
	}
	t.Cleanup(func() {
		_ = bd.Close()
	})

	if err := database.EjecutarMigraciones(bd, "../../migrations"); err != nil {
		t.Fatalf("ejecutar migraciones: %v", err)
	}

	return bd
}

func cargarDatosPrueba(t *testing.T, bd *sql.DB) (usuarioID int64, otroUsuarioID int64, prodActivo1 int64, prodActivo2 int64, prodInactivo int64) {
	t.Helper()

	res, err := bd.Exec(`INSERT INTO users (name, email, password_hash) VALUES ('Alice', 'alice@test.com', 'hash')`)
	if err != nil {
		t.Fatalf("insertar usuario 1: %v", err)
	}
	usuarioID, _ = res.LastInsertId()

	res, err = bd.Exec(`INSERT INTO users (name, email, password_hash) VALUES ('Bob', 'bob@test.com', 'hash')`)
	if err != nil {
		t.Fatalf("insertar usuario 2: %v", err)
	}
	otroUsuarioID, _ = res.LastInsertId()

	res, err = bd.Exec(`INSERT INTO categories (name, description) VALUES ('Electrónica', 'Gadgets')`)
	if err != nil {
		t.Fatalf("insertar categoría: %v", err)
	}
	catID, _ := res.LastInsertId()

	res, err = bd.Exec(`INSERT INTO products (category_id, name, price, stock, image_url, active) VALUES (?, 'Teclado', 49.99, 5, '/img/kb.png', 1)`, catID)
	if err != nil {
		t.Fatalf("insertar producto 1: %v", err)
	}
	prodActivo1, _ = res.LastInsertId()

	res, err = bd.Exec(`INSERT INTO products (category_id, name, price, stock, image_url, active) VALUES (?, 'Mouse', 25.50, 10, '/img/mouse.png', 1)`, catID)
	if err != nil {
		t.Fatalf("insertar producto 2: %v", err)
	}
	prodActivo2, _ = res.LastInsertId()

	res, err = bd.Exec(`INSERT INTO products (category_id, name, price, stock, image_url, active) VALUES (?, 'Monitor Viejo', 199.99, 3, '', 0)`, catID)
	if err != nil {
		t.Fatalf("insertar producto inactivo: %v", err)
	}
	prodInactivo, _ = res.LastInsertId()

	return
}

func TestServicioCicloCarrito(t *testing.T) {
	bd := prepararBDPrueba(t)
	usuarioID, otroUsuarioID, prod1, prod2, prodInactivo := cargarDatosPrueba(t, bd)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)
	ctx := context.Background()

	// Carrito inicialmente vacío
	c, err := srv.ObtenerCarrito(ctx, usuarioID)
	if err != nil {
		t.Fatalf("ObtenerCarrito: %v", err)
	}
	if len(c.Items) != 0 || c.Total != 0 || c.CantidadItems != 0 {
		t.Fatalf("se esperaba carrito vacío, se obtuvo %+v", c)
	}

	// Agregar producto 1 (cantidad 2)
	c, err = srv.AgregarItem(ctx, usuarioID, SolicitudAgregarItem{ProductoID: prod1, Cantidad: 2})
	if err != nil {
		t.Fatalf("AgregarItem prod1: %v", err)
	}
	if len(c.Items) != 1 || c.CantidadItems != 2 || c.Total != 99.98 {
		t.Fatalf("carrito inesperado tras agregar prod1: %+v", c)
	}
	item1ID := c.Items[0].ID

	// Incrementar producto 1 (+2 => total 4, stock es 5)
	c, err = srv.AgregarItem(ctx, usuarioID, SolicitudAgregarItem{ProductoID: prod1, Cantidad: 2})
	if err != nil {
		t.Fatalf("incrementar prod1: %v", err)
	}
	if c.Items[0].Cantidad != 4 || c.CantidadItems != 4 || c.Total != 199.96 {
		t.Fatalf("carrito inesperado tras incrementar: %+v", c)
	}

	// Superar stock al incrementar (4 + 2 = 6 > 5)
	_, err = srv.AgregarItem(ctx, usuarioID, SolicitudAgregarItem{ProductoID: prod1, Cantidad: 2})
	if !errors.Is(err, utils.ErrSinStock) {
		t.Fatalf("se esperaba ErrSinStock, se obtuvo %v", err)
	}

	// Agregar producto inactivo -> ErrNoEncontrado
	_, err = srv.AgregarItem(ctx, usuarioID, SolicitudAgregarItem{ProductoID: prodInactivo, Cantidad: 1})
	if !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado para producto inactivo, se obtuvo %v", err)
	}

	// Agregar producto inexistente -> ErrNoEncontrado
	_, err = srv.AgregarItem(ctx, usuarioID, SolicitudAgregarItem{ProductoID: 9999, Cantidad: 1})
	if !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado para producto inexistente, se obtuvo %v", err)
	}

	// Agregar segundo producto
	c, err = srv.AgregarItem(ctx, usuarioID, SolicitudAgregarItem{ProductoID: prod2, Cantidad: 3})
	if err != nil {
		t.Fatalf("AgregarItem prod2: %v", err)
	}
	if len(c.Items) != 2 || c.CantidadItems != 7 {
		t.Fatalf("se esperaban 2 items / 7 unidades, se obtuvo %+v", c)
	}

	// Actualizar cantidad de item1 a 1
	c, err = srv.ActualizarCantidad(ctx, usuarioID, item1ID, SolicitudActualizarItem{Cantidad: 1})
	if err != nil {
		t.Fatalf("ActualizarCantidad: %v", err)
	}
	if c.Items[0].Cantidad != 1 || c.CantidadItems != 4 {
		t.Fatalf("carrito inesperado tras actualizar: %+v", c)
	}

	// Actualizar item1 por encima del stock -> ErrSinStock
	_, err = srv.ActualizarCantidad(ctx, usuarioID, item1ID, SolicitudActualizarItem{Cantidad: 6})
	if !errors.Is(err, utils.ErrSinStock) {
		t.Fatalf("se esperaba ErrSinStock al actualizar, se obtuvo %v", err)
	}

	// Otro usuario no puede modificar ni eliminar items ajenos -> ErrNoEncontrado
	_, err = srv.ActualizarCantidad(ctx, otroUsuarioID, item1ID, SolicitudActualizarItem{Cantidad: 1})
	if !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado al actualizar item ajeno, se obtuvo %v", err)
	}
	if err := srv.EliminarItem(ctx, otroUsuarioID, item1ID); !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado al eliminar item ajeno, se obtuvo %v", err)
	}

	// Eliminar item1
	if err := srv.EliminarItem(ctx, usuarioID, item1ID); err != nil {
		t.Fatalf("EliminarItem: %v", err)
	}
	c, err = srv.ObtenerCarrito(ctx, usuarioID)
	if err != nil {
		t.Fatalf("ObtenerCarrito tras eliminar: %v", err)
	}
	if len(c.Items) != 1 || c.Items[0].ProductoID != prod2 {
		t.Fatalf("se esperaba solo prod2, se obtuvo %+v", c)
	}

	// Vaciar carrito
	if err := srv.Vaciar(ctx, usuarioID); err != nil {
		t.Fatalf("Vaciar: %v", err)
	}
	c, err = srv.ObtenerCarrito(ctx, usuarioID)
	if err != nil {
		t.Fatalf("ObtenerCarrito tras vaciar: %v", err)
	}
	if len(c.Items) != 0 || c.Total != 0 || c.CantidadItems != 0 {
		t.Fatalf("se esperaba carrito vacío tras vaciar, se obtuvo %+v", c)
	}
}

func TestHandlerEndpoints(t *testing.T) {
	bd := prepararBDPrueba(t)
	usuarioID, _, prod1, _, prodInactivo := cargarDatosPrueba(t, bd)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)
	h := NuevoHandler(srv)

	mwPrueba := func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Test-Auth") == "missing" {
				utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
				return
			}
			ctx := middleware.ConContextoUsuario(r.Context(), usuarioID, "alice@test.com", "user")
			siguiente.ServeHTTP(w, r.WithContext(ctx))
		})
	}

	r := chi.NewRouter()
	h.RegistrarRutas(r, mwPrueba)

	// 1. Petición sin autenticación -> 401
	req := httptest.NewRequest(http.MethodGet, "/cart", nil)
	req.Header.Set("X-Test-Auth", "missing")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401, se obtuvo %d", rec.Code)
	}

	// 2. GET /cart -> 200 vacío
	req = httptest.NewRequest(http.MethodGet, "/cart", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200, se obtuvo %d", rec.Code)
	}

	// 3. POST /cart/items cantidad inválida -> 400
	cuerpo, _ := json.Marshal(SolicitudAgregarItem{ProductoID: prod1, Cantidad: 0})
	req = httptest.NewRequest(http.MethodPost, "/cart/items", bytes.NewReader(cuerpo))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 por cantidad inválida, se obtuvo %d", rec.Code)
	}

	// 4. POST /cart/items producto inactivo -> 404
	cuerpo, _ = json.Marshal(SolicitudAgregarItem{ProductoID: prodInactivo, Cantidad: 1})
	req = httptest.NewRequest(http.MethodPost, "/cart/items", bytes.NewReader(cuerpo))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("se esperaba 404 para producto inactivo, se obtuvo %d", rec.Code)
	}

	// 5. POST /cart/items supera stock -> 409
	cuerpo, _ = json.Marshal(SolicitudAgregarItem{ProductoID: prod1, Cantidad: 99})
	req = httptest.NewRequest(http.MethodPost, "/cart/items", bytes.NewReader(cuerpo))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("se esperaba 409 por stock insuficiente, se obtuvo %d", rec.Code)
	}

	// 6. POST /cart/items válido -> 201
	cuerpo, _ = json.Marshal(SolicitudAgregarItem{ProductoID: prod1, Cantidad: 2})
	req = httptest.NewRequest(http.MethodPost, "/cart/items", bytes.NewReader(cuerpo))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201, se obtuvo %d: %s", rec.Code, rec.Body.String())
	}
	var respCarrito Carrito
	if err := json.Unmarshal(rec.Body.Bytes(), &respCarrito); err != nil {
		t.Fatalf("decodificar carrito: %v", err)
	}
	if len(respCarrito.Items) != 1 || respCarrito.CantidadItems != 2 {
		t.Fatalf("respuesta de carrito inesperada: %+v", respCarrito)
	}
	itemID := respCarrito.Items[0].ID

	// 7. PUT /cart/items/{id} válido -> 200
	cuerpoAct, _ := json.Marshal(SolicitudActualizarItem{Cantidad: 5})
	req = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/cart/items/%d", itemID), bytes.NewReader(cuerpoAct))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200, se obtuvo %d: %s", rec.Code, rec.Body.String())
	}

	// 8. PUT /cart/items/{id} supera stock -> 409
	cuerpoAct, _ = json.Marshal(SolicitudActualizarItem{Cantidad: 6})
	req = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/cart/items/%d", itemID), bytes.NewReader(cuerpoAct))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("se esperaba 409, se obtuvo %d", rec.Code)
	}

	// 9. DELETE /cart/items/{id} -> 200
	req = httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/cart/items/%d", itemID), nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200, se obtuvo %d", rec.Code)
	}

	// 10. DELETE /cart/items/{id} repetido -> 404
	req = httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/cart/items/%d", itemID), nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("se esperaba 404, se obtuvo %d", rec.Code)
	}

	// 11. DELETE /cart -> 200
	req = httptest.NewRequest(http.MethodDelete, "/cart", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200, se obtuvo %d", rec.Code)
	}
}

func TestObtenerCarritoRedondeoTotal(t *testing.T) {
	bd := prepararBDPrueba(t)
	usuarioID, _, _, _, _ := cargarDatosPrueba(t, bd)

	var catID int64
	if err := bd.QueryRow(`SELECT id FROM categories LIMIT 1`).Scan(&catID); err != nil {
		t.Fatalf("consultar categoría: %v", err)
	}

	// Dos productos con 3 decimales: 0.335 + 0.335 = 0.67 (si se redondeara cada item antes daría 0.68)
	res1, err := bd.Exec(`INSERT INTO products (category_id, name, price, stock, image_url, active) VALUES (?, 'P1', 0.335, 10, '', 1)`, catID)
	if err != nil {
		t.Fatalf("insertar p1: %v", err)
	}
	p1, _ := res1.LastInsertId()

	res2, err := bd.Exec(`INSERT INTO products (category_id, name, price, stock, image_url, active) VALUES (?, 'P2', 0.335, 10, '', 1)`, catID)
	if err != nil {
		t.Fatalf("insertar p2: %v", err)
	}
	p2, _ := res2.LastInsertId()

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)
	ctx := context.Background()

	if _, err := srv.AgregarItem(ctx, usuarioID, SolicitudAgregarItem{ProductoID: p1, Cantidad: 1}); err != nil {
		t.Fatalf("agregar p1: %v", err)
	}
	c, err := srv.AgregarItem(ctx, usuarioID, SolicitudAgregarItem{ProductoID: p2, Cantidad: 1})
	if err != nil {
		t.Fatalf("agregar p2: %v", err)
	}

	if c.Total != 0.67 {
		t.Fatalf("se esperaba total redondeado al final 0.67, se obtuvo %.4f", c.Total)
	}
}
