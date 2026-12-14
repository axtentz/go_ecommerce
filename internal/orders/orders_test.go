package orders

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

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
	t.Cleanup(func() {
		_ = bd.Close()
	})

	if err := database.EjecutarMigraciones(bd, "../../migrations"); err != nil {
		t.Fatalf("ejecutar migraciones: %v", err)
	}

	return bd
}

func crearUsuarioPrueba(t *testing.T, bd *sql.DB, correo, rol string) int64 {
	t.Helper()

	res, err := bd.Exec(`
		INSERT INTO users (name, email, password_hash, role)
		VALUES (?, ?, 'hash', ?)
	`, "Usuario Prueba", correo, rol)
	if err != nil {
		t.Fatalf("crear usuario prueba: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id usuario: %v", err)
	}
	return id
}

func crearCategoriaPrueba(t *testing.T, bd *sql.DB, nombre string) int64 {
	t.Helper()

	res, err := bd.Exec(`INSERT INTO categories (name) VALUES (?)`, nombre)
	if err != nil {
		t.Fatalf("crear categoría prueba: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id categoría: %v", err)
	}
	return id
}

func crearProductoPrueba(t *testing.T, bd *sql.DB, categoriaID int64, nombre string, precio float64, stock int) int64 {
	t.Helper()

	res, err := bd.Exec(`
		INSERT INTO products (category_id, name, price, stock, active)
		VALUES (?, ?, ?, ?, 1)
	`, categoriaID, nombre, precio, stock)
	if err != nil {
		t.Fatalf("crear producto prueba: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id producto: %v", err)
	}
	return id
}

func agregarAlCarritoPrueba(t *testing.T, bd *sql.DB, usuarioID, productoID int64, cantidad int) {
	t.Helper()

	if _, err := bd.Exec(`
		INSERT INTO cart_items (user_id, product_id, quantity)
		VALUES (?, ?, ?)
	`, usuarioID, productoID, cantidad); err != nil {
		t.Fatalf("agregar al carrito prueba: %v", err)
	}
}

func obtenerStockProducto(t *testing.T, bd *sql.DB, productoID int64) int {
	t.Helper()

	var stock int
	if err := bd.QueryRow(`SELECT stock FROM products WHERE id = ?`, productoID).Scan(&stock); err != nil {
		t.Fatalf("consultar stock producto: %v", err)
	}
	return stock
}

func contarItemsCarrito(t *testing.T, bd *sql.DB, usuarioID int64) int {
	t.Helper()

	var cantidad int
	if err := bd.QueryRow(`SELECT COUNT(*) FROM cart_items WHERE user_id = ?`, usuarioID).Scan(&cantidad); err != nil {
		t.Fatalf("contar carrito: %v", err)
	}
	return cantidad
}

func TestCrearOrdenExitoYDescuentoStock(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	ctx := context.Background()

	usuarioID := crearUsuarioPrueba(t, bd, "comprador@ejemplo.com", "user")
	otroUsuarioID := crearUsuarioPrueba(t, bd, "otro@ejemplo.com", "user")
	catID := crearCategoriaPrueba(t, bd, "Electrónica")
	p1 := crearProductoPrueba(t, bd, catID, "Teclado", 50.00, 10)
	p2 := crearProductoPrueba(t, bd, catID, "Ratón", 25.50, 5)

	agregarAlCarritoPrueba(t, bd, usuarioID, p1, 2)
	agregarAlCarritoPrueba(t, bd, usuarioID, p2, 3)
	agregarAlCarritoPrueba(t, bd, otroUsuarioID, p1, 1)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)

	orden, err := srv.CrearOrden(ctx, usuarioID, "  Av. Amazonas 123  ")
	if err != nil {
		t.Fatalf("CrearOrden falló: %v", err)
	}

	if orden.ID == 0 {
		t.Fatal("se esperaba un ID de orden distinto de cero")
	}
	if orden.UsuarioID != usuarioID {
		t.Fatalf("se esperaba usuarioID %d, llegó %d", usuarioID, orden.UsuarioID)
	}
	if orden.Estado != EstadoPendiente {
		t.Fatalf("se esperaba estado %q, llegó %q", EstadoPendiente, orden.Estado)
	}
	if orden.DireccionEnvio != "Av. Amazonas 123" {
		t.Fatalf("se esperaba dirección sin espacios extra, llegó %q", orden.DireccionEnvio)
	}
	totalEsperado := 2*50.00 + 3*25.50
	if orden.Total != totalEsperado {
		t.Fatalf("se esperaba total %.2f, llegó %.2f", totalEsperado, orden.Total)
	}
	if len(orden.Items) != 2 {
		t.Fatalf("se esperaban 2 items, llegaron %d", len(orden.Items))
	}
	if orden.CreadoEn.IsZero() || orden.ActualizadoEn.IsZero() {
		t.Fatal("se esperaban fechas de creación y actualización válidas")
	}

	if stock := obtenerStockProducto(t, bd, p1); stock != 8 {
		t.Fatalf("se esperaba stock 8 para p1, llegó %d", stock)
	}
	if stock := obtenerStockProducto(t, bd, p2); stock != 2 {
		t.Fatalf("se esperaba stock 2 para p2, llegó %d", stock)
	}
	if n := contarItemsCarrito(t, bd, usuarioID); n != 0 {
		t.Fatalf("se esperaba carrito vacío para el comprador, quedaron %d", n)
	}
	if n := contarItemsCarrito(t, bd, otroUsuarioID); n != 1 {
		t.Fatalf("el carrito de otro usuario no debía tocarse, tiene %d", n)
	}
}

func TestCrearOrdenValidacionYRollbackStock(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	ctx := context.Background()

	usuarioID := crearUsuarioPrueba(t, bd, "comprador@ejemplo.com", "user")
	catID := crearCategoriaPrueba(t, bd, "Libros")
	p1 := crearProductoPrueba(t, bd, catID, "Libro Go", 40.00, 5)
	p2 := crearProductoPrueba(t, bd, catID, "Libro Raro", 90.00, 1)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)

	if _, err := srv.CrearOrden(ctx, usuarioID, "   "); !errors.Is(err, utils.ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion por dirección vacía, llegó %v", err)
	}

	if _, err := srv.CrearOrden(ctx, usuarioID, "Calle 1"); !errors.Is(err, utils.ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion por carrito vacío, llegó %v", err)
	}

	// p1 alcanza pero p2 no: toda la transacción debe revertirse
	agregarAlCarritoPrueba(t, bd, usuarioID, p1, 2)
	agregarAlCarritoPrueba(t, bd, usuarioID, p2, 4)

	if _, err := srv.CrearOrden(ctx, usuarioID, "Calle 1"); !errors.Is(err, utils.ErrSinStock) {
		t.Fatalf("se esperaba ErrSinStock, llegó %v", err)
	}
	if stock := obtenerStockProducto(t, bd, p1); stock != 5 {
		t.Fatalf("se esperaba rollback de p1 a 5, llegó %d", stock)
	}
	if stock := obtenerStockProducto(t, bd, p2); stock != 1 {
		t.Fatalf("se esperaba p2 sin cambios en 1, llegó %d", stock)
	}
	if n := contarItemsCarrito(t, bd, usuarioID); n != 2 {
		t.Fatalf("el carrito debía conservar sus 2 items tras el rollback, tiene %d", n)
	}
}

func TestListarYObtenerOrdenPorIDPropiedad(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	ctx := context.Background()

	duenoID := crearUsuarioPrueba(t, bd, "dueno@ejemplo.com", "user")
	otroID := crearUsuarioPrueba(t, bd, "otro@ejemplo.com", "user")
	adminID := crearUsuarioPrueba(t, bd, "admin@ejemplo.com", "admin")
	catID := crearCategoriaPrueba(t, bd, "Hardware")
	p1 := crearProductoPrueba(t, bd, catID, "SSD", 120.00, 10)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)

	vacia, err := srv.ListarOrdenes(ctx, duenoID)
	if err != nil {
		t.Fatalf("ListarOrdenes vacía falló: %v", err)
	}
	if len(vacia) != 0 {
		t.Fatalf("se esperaban 0 órdenes, llegaron %d", len(vacia))
	}

	agregarAlCarritoPrueba(t, bd, duenoID, p1, 2)
	orden, err := srv.CrearOrden(ctx, duenoID, "Quito 101")
	if err != nil {
		t.Fatalf("CrearOrden falló: %v", err)
	}

	lista, err := srv.ListarOrdenes(ctx, duenoID)
	if err != nil {
		t.Fatalf("ListarOrdenes falló: %v", err)
	}
	if len(lista) != 1 || len(lista[0].Items) != 1 {
		t.Fatalf("se esperaba 1 orden con 1 item, llegó %+v", lista)
	}

	if _, err := srv.ObtenerOrdenPorID(ctx, duenoID, "user", orden.ID); err != nil {
		t.Fatalf("dueño no pudo ver su orden: %v", err)
	}

	if _, err := srv.ObtenerOrdenPorID(ctx, otroID, "user", orden.ID); !errors.Is(err, utils.ErrProhibido) {
		t.Fatalf("se esperaba ErrProhibido para otro usuario, llegó %v", err)
	}

	if _, err := srv.ObtenerOrdenPorID(ctx, adminID, "admin", orden.ID); err != nil {
		t.Fatalf("admin debería poder ver la orden: %v", err)
	}

	if _, err := srv.ObtenerOrdenPorID(ctx, adminID, "admin", 9999); !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado, llegó %v", err)
	}
}

func TestCancelarOrdenYActualizarEstado(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	ctx := context.Background()

	usuarioID := crearUsuarioPrueba(t, bd, "usuario@ejemplo.com", "user")
	otroID := crearUsuarioPrueba(t, bd, "otro@ejemplo.com", "user")
	catID := crearCategoriaPrueba(t, bd, "Audio")
	p1 := crearProductoPrueba(t, bd, catID, "Audífonos", 80.00, 6)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)

	agregarAlCarritoPrueba(t, bd, usuarioID, p1, 2)
	orden1, err := srv.CrearOrden(ctx, usuarioID, "Dirección 1")
	if err != nil {
		t.Fatalf("crear orden1: %v", err)
	}
	if stock := obtenerStockProducto(t, bd, p1); stock != 4 {
		t.Fatalf("se esperaba stock 4, llegó %d", stock)
	}

	if _, err := srv.CancelarOrden(ctx, otroID, "user", orden1.ID); !errors.Is(err, utils.ErrProhibido) {
		t.Fatalf("se esperaba ErrProhibido al cancelar orden ajena, llegó %v", err)
	}

	cancelada, err := srv.CancelarOrden(ctx, usuarioID, "user", orden1.ID)
	if err != nil {
		t.Fatalf("cancelar orden1: %v", err)
	}
	if cancelada.Estado != EstadoCancelada {
		t.Fatalf("se esperaba estado cancelado, llegó %q", cancelada.Estado)
	}
	if stock := obtenerStockProducto(t, bd, p1); stock != 6 {
		t.Fatalf("se esperaba stock devuelto a 6, llegó %d", stock)
	}

	if _, err := srv.CancelarOrden(ctx, usuarioID, "user", orden1.ID); !errors.Is(err, utils.ErrConflicto) {
		t.Fatalf("se esperaba ErrConflicto al cancelar dos veces, llegó %v", err)
	}

	agregarAlCarritoPrueba(t, bd, usuarioID, p1, 1)
	orden2, err := srv.CrearOrden(ctx, usuarioID, "Dirección 2")
	if err != nil {
		t.Fatalf("crear orden2: %v", err)
	}

	if _, err := srv.ActualizarEstado(ctx, orden2.ID, "invalido"); !errors.Is(err, utils.ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion por estado inválido, llegó %v", err)
	}
	if _, err := srv.ActualizarEstado(ctx, orden2.ID, string(EstadoEntregada)); !errors.Is(err, utils.ErrConflicto) {
		t.Fatalf("se esperaba ErrConflicto de pending a delivered, llegó %v", err)
	}

	for _, siguiente := range []EstadoOrden{EstadoConfirmada, EstadoEnviada, EstadoEntregada} {
		actualizada, err := srv.ActualizarEstado(ctx, orden2.ID, string(siguiente))
		if err != nil {
			t.Fatalf("ActualizarEstado a %s falló: %v", siguiente, err)
		}
		if actualizada.Estado != siguiente {
			t.Fatalf("se esperaba estado %s, llegó %s", siguiente, actualizada.Estado)
		}
	}

	if _, err := srv.CancelarOrden(ctx, usuarioID, "user", orden2.ID); !errors.Is(err, utils.ErrConflicto) {
		t.Fatalf("se esperaba ErrConflicto al cancelar orden entregada, llegó %v", err)
	}
}

func TestHandlersHTTPOrdenes(t *testing.T) {
	bd := prepararBDParaPrueba(t)

	usuarioID := crearUsuarioPrueba(t, bd, "httpuser@ejemplo.com", "user")
	otroID := crearUsuarioPrueba(t, bd, "httpotro@ejemplo.com", "user")
	adminID := crearUsuarioPrueba(t, bd, "httpadmin@ejemplo.com", "admin")
	catID := crearCategoriaPrueba(t, bd, "Periféricos")
	p1 := crearProductoPrueba(t, bd, catID, "Monitor", 200.00, 3)

	agregarAlCarritoPrueba(t, bd, usuarioID, p1, 2)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)
	handler := NuevoHandler(srv)

	// Middleware falso para inyectar usuario y rol desde cabeceras de prueba
	mwAuthPrueba := func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			uidStr := r.Header.Get("X-Test-User-ID")
			if uidStr == "" {
				utils.EscribirError(w, http.StatusUnauthorized, "no autorizado")
				return
			}
			uid, _ := strconv.ParseInt(uidStr, 10, 64)
			rol := r.Header.Get("X-Test-User-Role")
			if rol == "" {
				rol = "user"
			}
			ctx := middleware.ConContextoUsuario(r.Context(), uid, "test@ejemplo.com", rol)
			siguiente.ServeHTTP(w, r.WithContext(ctx))
		})
	}

	r := chi.NewRouter()
	handler.RegistrarRutas(r, mwAuthPrueba, middleware.RequiereAdmin)

	// 1. POST /orders -> 201 y verificamos las claves JSON exactas
	cuerpo, _ := json.Marshal(SolicitudCrearOrden{DireccionEnvio: "Av. 9 de Octubre"})
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(cuerpo))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201, llegó %d: %s", rec.Code, rec.Body.String())
	}

	var mapaJSON map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &mapaJSON); err != nil {
		t.Fatalf("decodificar json como mapa: %v", err)
	}
	for _, clave := range []string{"id", "user_id", "status", "total", "shipping_address", "items", "created_at", "updated_at"} {
		if _, existe := mapaJSON[clave]; !existe {
			t.Fatalf("falta la clave JSON %q en la orden", clave)
		}
	}

	var creada Orden
	if err := json.Unmarshal(rec.Body.Bytes(), &creada); err != nil {
		t.Fatalf("decodificar orden creada: %v", err)
	}

	// 2. GET /orders -> 200
	req = httptest.NewRequest(http.MethodGet, "/orders", nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en GET /orders, llegó %d", rec.Code)
	}

	// 3. GET /orders/{id} como otro usuario -> 403
	req = httptest.NewRequest(http.MethodGet, "/orders/"+strconv.FormatInt(creada.ID, 10), nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(otroID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403, llegó %d", rec.Code)
	}

	// 4. PUT /orders/{id}/status como usuario normal -> 403
	cuerpoEstado, _ := json.Marshal(SolicitudActualizarEstado{Estado: "confirmed"})
	req = httptest.NewRequest(http.MethodPut, "/orders/"+strconv.FormatInt(creada.ID, 10)+"/status", bytes.NewReader(cuerpoEstado))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 para cambio de estado sin admin, llegó %d", rec.Code)
	}

	// 5. PUT /orders/{id}/status como admin -> 200
	req = httptest.NewRequest(http.MethodPut, "/orders/"+strconv.FormatInt(creada.ID, 10)+"/status", bytes.NewReader(cuerpoEstado))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 para cambio de estado como admin, llegó %d: %s", rec.Code, rec.Body.String())
	}

	// 6. POST /orders/{id}/cancel como dueño -> 200 y stock devuelto
	req = httptest.NewRequest(http.MethodPost, "/orders/"+strconv.FormatInt(creada.ID, 10)+"/cancel", nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 al cancelar, llegó %d: %s", rec.Code, rec.Body.String())
	}
	if stock := obtenerStockProducto(t, bd, p1); stock != 3 {
		t.Fatalf("se esperaba stock devuelto a 3, llegó %d", stock)
	}
}

func TestCancelarRestauraStockYNoSePuedeResucitarOrdenCancelada(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	ctx := context.Background()

	usuarioID := crearUsuarioPrueba(t, bd, "resucitar@ejemplo.com", "user")
	catID := crearCategoriaPrueba(t, bd, "Accesorios")
	p1 := crearProductoPrueba(t, bd, catID, "Cable USB-C", 15.00, 10)
	p2 := crearProductoPrueba(t, bd, catID, "Cargador", 30.00, 5)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)

	agregarAlCarritoPrueba(t, bd, usuarioID, p1, 3)
	agregarAlCarritoPrueba(t, bd, usuarioID, p2, 2)
	orden, err := srv.CrearOrden(ctx, usuarioID, "Calle Prueba 100")
	if err != nil {
		t.Fatalf("CrearOrden falló: %v", err)
	}

	if stock := obtenerStockProducto(t, bd, p1); stock != 7 {
		t.Fatalf("se esperaba stock 7 para p1, llegó %d", stock)
	}
	if stock := obtenerStockProducto(t, bd, p2); stock != 3 {
		t.Fatalf("se esperaba stock 3 para p2, llegó %d", stock)
	}

	// Cancelar debe restaurar el stock de todos los productos de la orden
	cancelada, err := srv.CancelarOrden(ctx, usuarioID, "user", orden.ID)
	if err != nil {
		t.Fatalf("CancelarOrden falló: %v", err)
	}
	if cancelada.Estado != EstadoCancelada {
		t.Fatalf("se esperaba estado %q, llegó %q", EstadoCancelada, cancelada.Estado)
	}
	if stock := obtenerStockProducto(t, bd, p1); stock != 10 {
		t.Fatalf("se esperaba stock restaurado a 10 para p1, llegó %d", stock)
	}
	if stock := obtenerStockProducto(t, bd, p2); stock != 5 {
		t.Fatalf("se esperaba stock restaurado a 5 para p2, llegó %d", stock)
	}

	// No se puede resucitar una orden cancelada mediante ActualizarEstado del servicio
	for _, estado := range []EstadoOrden{EstadoPendiente, EstadoConfirmada, EstadoEnviada, EstadoEntregada} {
		if _, err := srv.ActualizarEstado(ctx, orden.ID, string(estado)); !errors.Is(err, utils.ErrConflicto) {
			t.Fatalf("se esperaba ErrConflicto al intentar pasar de cancelada a %q, llegó %v", estado, err)
		}
	}

	// Tampoco se puede resucitar si el repositorio recibe el estado previo desactualizado (protección TOCTOU)
	if err := repo.ActualizarEstado(ctx, orden.ID, EstadoPendiente, EstadoConfirmada); !errors.Is(err, utils.ErrConflicto) {
		t.Fatalf("se esperaba ErrConflicto en repo.ActualizarEstado por estado previo obsoleto, llegó %v", err)
	}

	actual, err := srv.ObtenerOrdenPorID(ctx, usuarioID, "user", orden.ID)
	if err != nil {
		t.Fatalf("ObtenerOrdenPorID falló: %v", err)
	}
	if actual.Estado != EstadoCancelada {
		t.Fatalf("la orden debía seguir en estado %q, llegó %q", EstadoCancelada, actual.Estado)
	}
}

func TestAdminActualizarEstadoACanceladaRestauraStock(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	ctx := context.Background()

	usuarioID := crearUsuarioPrueba(t, bd, "admincancel@ejemplo.com", "user")
	catID := crearCategoriaPrueba(t, bd, "Almacenamiento")
	p1 := crearProductoPrueba(t, bd, catID, "NVMe 1TB", 110.00, 4)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)

	agregarAlCarritoPrueba(t, bd, usuarioID, p1, 3)
	orden, err := srv.CrearOrden(ctx, usuarioID, "Av. Patria 500")
	if err != nil {
		t.Fatalf("CrearOrden falló: %v", err)
	}
	if stock := obtenerStockProducto(t, bd, p1); stock != 1 {
		t.Fatalf("se esperaba stock 1 tras crear orden, llegó %d", stock)
	}

	// Admin pasa la orden a confirmada
	confirmada, err := srv.ActualizarEstado(ctx, orden.ID, string(EstadoConfirmada))
	if err != nil {
		t.Fatalf("ActualizarEstado a confirmada falló: %v", err)
	}
	if confirmada.Estado != EstadoConfirmada {
		t.Fatalf("se esperaba estado %q, llegó %q", EstadoConfirmada, confirmada.Estado)
	}

	// Admin cancela la orden mediante ActualizarEstado(..., EstadoCancelada) y debe restaurarse el stock
	cancelada, err := srv.ActualizarEstado(ctx, orden.ID, string(EstadoCancelada))
	if err != nil {
		t.Fatalf("ActualizarEstado a cancelada falló: %v", err)
	}
	if cancelada.Estado != EstadoCancelada {
		t.Fatalf("se esperaba estado %q, llegó %q", EstadoCancelada, cancelada.Estado)
	}
	if stock := obtenerStockProducto(t, bd, p1); stock != 4 {
		t.Fatalf("se esperaba stock restaurado a 4, llegó %d", stock)
	}

	// Repetir cancelación por admin no debe duplicar el stock y debe devolver ErrConflicto
	if _, err := srv.ActualizarEstado(ctx, orden.ID, string(EstadoCancelada)); !errors.Is(err, utils.ErrConflicto) {
		t.Fatalf("se esperaba ErrConflicto al cancelar por segunda vez, llegó %v", err)
	}
	if stock := obtenerStockProducto(t, bd, p1); stock != 4 {
		t.Fatalf("el stock no debía cambiar tras segundo intento de cancelación, llegó %d", stock)
	}
}
