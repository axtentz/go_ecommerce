package admin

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

func crearUsuarioPrueba(t *testing.T, bd *sql.DB, nombre, correo, rol string, activo int) int64 {
	t.Helper()

	res, err := bd.Exec(`
		INSERT INTO users (name, email, password_hash, role, active)
		VALUES (?, ?, 'hash', ?, ?)
	`, nombre, correo, rol, activo)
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

func crearProductoPrueba(t *testing.T, bd *sql.DB, categoriaID int64, nombre string, precio float64, stock, activo int) int64 {
	t.Helper()

	res, err := bd.Exec(`
		INSERT INTO products (category_id, name, price, stock, active)
		VALUES (?, ?, ?, ?, ?)
	`, categoriaID, nombre, precio, stock, activo)
	if err != nil {
		t.Fatalf("crear producto prueba: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id producto: %v", err)
	}
	return id
}

func crearOrdenPrueba(t *testing.T, bd *sql.DB, usuarioID int64, estado string, total float64, direccion string) int64 {
	t.Helper()

	res, err := bd.Exec(`
		INSERT INTO orders (user_id, status, total, shipping_address)
		VALUES (?, ?, ?, ?)
	`, usuarioID, estado, total, direccion)
	if err != nil {
		t.Fatalf("crear orden prueba: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id orden: %v", err)
	}
	return id
}

func nuevoRouterPrueba(t *testing.T, bd *sql.DB) chi.Router {
	t.Helper()

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)
	handler := NuevoHandler(srv)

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
	return r
}

func TestDashboardYListadosServicio(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	ctx := context.Background()

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)

	// Base vacía debe devolver ceros y slices vacíos sin errores
	vacio, err := srv.ObtenerDashboard(ctx)
	if err != nil {
		t.Fatalf("ObtenerDashboard vacío falló: %v", err)
	}
	if vacio.TotalUsuarios != 0 || vacio.TotalProductos != 0 || vacio.TotalOrdenes != 0 || vacio.IngresosTotales != 0 || vacio.ProductosBajoStock != 0 {
		t.Fatalf("se esperaban métricas en cero, llegó %+v", vacio)
	}

	adminID := crearUsuarioPrueba(t, bd, "Admin", "admin@ejemplo.com", "admin", 1)
	userID := crearUsuarioPrueba(t, bd, "Ana", "ana@ejemplo.com", "user", 1)
	_ = crearUsuarioPrueba(t, bd, "Inactivo", "inactivo@ejemplo.com", "user", 0)

	catID := crearCategoriaPrueba(t, bd, "Tecnología")
	_ = crearProductoPrueba(t, bd, catID, "Mouse", 25.00, 10, 1)
	_ = crearProductoPrueba(t, bd, catID, "Teclado", 50.00, 3, 1)
	_ = crearProductoPrueba(t, bd, catID, "Oculto", 99.00, 1, 0)

	_ = crearOrdenPrueba(t, bd, userID, "confirmed", 120.50, "Av. Patria 100")
	_ = crearOrdenPrueba(t, bd, userID, "pending", 40.00, "Av. Colón 200")
	_ = crearOrdenPrueba(t, bd, userID, "cancelled", 300.00, "Av. 10 de Agosto")

	resumen, err := srv.ObtenerDashboard(ctx)
	if err != nil {
		t.Fatalf("ObtenerDashboard falló: %v", err)
	}
	if resumen.TotalUsuarios != 2 {
		t.Fatalf("se esperaban 2 usuarios activos, llegó %d", resumen.TotalUsuarios)
	}
	if resumen.TotalProductos != 2 {
		t.Fatalf("se esperaban 2 productos activos, llegó %d", resumen.TotalProductos)
	}
	if resumen.ProductosBajoStock != 1 {
		t.Fatalf("se esperaba 1 producto con bajo stock, llegó %d", resumen.ProductosBajoStock)
	}
	if resumen.TotalOrdenes != 3 {
		t.Fatalf("se esperaban 3 órdenes, llegó %d", resumen.TotalOrdenes)
	}
	if resumen.IngresosTotales != 160.50 {
		t.Fatalf("se esperaban ingresos 160.50 (sin canceladas), llegó %.2f", resumen.IngresosTotales)
	}

	usuarios, err := srv.ListarUsuarios(ctx)
	if err != nil {
		t.Fatalf("ListarUsuarios falló: %v", err)
	}
	if len(usuarios) != 3 {
		t.Fatalf("se esperaban 3 usuarios en total, llegaron %d", len(usuarios))
	}
	if usuarios[0].ID != adminID || !usuarios[0].Activo || usuarios[2].Activo {
		t.Fatalf("estado de usuarios inesperado: %+v", usuarios)
	}

	ordenes, err := srv.ListarOrdenes(ctx)
	if err != nil {
		t.Fatalf("ListarOrdenes falló: %v", err)
	}
	if len(ordenes) != 3 {
		t.Fatalf("se esperaban 3 órdenes, llegaron %d", len(ordenes))
	}
	if ordenes[0].CorreoUsuario != "ana@ejemplo.com" {
		t.Fatalf("se esperaba correo ana@ejemplo.com, llegó %q", ordenes[0].CorreoUsuario)
	}
}

func TestCambioRolDesactivarYAutoproteccion(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	ctx := context.Background()

	adminID := crearUsuarioPrueba(t, bd, "Admin", "admin@ejemplo.com", "admin", 1)
	userID := crearUsuarioPrueba(t, bd, "Carlos", "carlos@ejemplo.com", "user", 1)

	repo := NuevoRepositorio(bd)
	srv := NuevoServicio(repo)

	// Validación de rol inválido
	if err := srv.ActualizarRolUsuario(ctx, adminID, userID, "superadmin"); !errors.Is(err, utils.ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion por rol inválido, llegó %v", err)
	}

	// Autoprotección: un admin no puede degradarse ni desactivarse a sí mismo
	if err := srv.ActualizarRolUsuario(ctx, adminID, adminID, "user"); !errors.Is(err, utils.ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion al intentar degradarse a sí mismo, llegó %v", err)
	}
	if err := srv.DesactivarUsuario(ctx, adminID, adminID); !errors.Is(err, utils.ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion al intentar desactivarse a sí mismo, llegó %v", err)
	}

	// Cambio de rol válido a otro usuario
	if err := srv.ActualizarRolUsuario(ctx, adminID, userID, "admin"); err != nil {
		t.Fatalf("ActualizarRolUsuario a admin falló: %v", err)
	}
	var rolActual string
	if err := bd.QueryRow(`SELECT role FROM users WHERE id = ?`, userID).Scan(&rolActual); err != nil {
		t.Fatalf("consultar rol actualizado: %v", err)
	}
	if rolActual != "admin" {
		t.Fatalf("se esperaba rol 'admin', llegó %q", rolActual)
	}

	// Soft-delete de otro usuario
	if err := srv.DesactivarUsuario(ctx, adminID, userID); err != nil {
		t.Fatalf("DesactivarUsuario falló: %v", err)
	}
	var activo int
	if err := bd.QueryRow(`SELECT active FROM users WHERE id = ?`, userID).Scan(&activo); err != nil {
		t.Fatalf("consultar estado activo: %v", err)
	}
	if activo != 0 {
		t.Fatalf("se esperaba active = 0 tras desactivar, llegó %d", activo)
	}

	// Usuario inexistente -> ErrNoEncontrado
	if err := srv.ActualizarRolUsuario(ctx, adminID, 9999, "user"); !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado al cambiar rol inexistente, llegó %v", err)
	}
	if err := srv.DesactivarUsuario(ctx, adminID, 9999); !errors.Is(err, utils.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado al desactivar inexistente, llegó %v", err)
	}
}

func TestHandlersHTTPAdminYAutorizacion(t *testing.T) {
	bd := prepararBDParaPrueba(t)

	adminID := crearUsuarioPrueba(t, bd, "Admin", "admin@ejemplo.com", "admin", 1)
	userID := crearUsuarioPrueba(t, bd, "Usuario", "usuario@ejemplo.com", "user", 1)
	catID := crearCategoriaPrueba(t, bd, "Periféricos")
	_ = crearProductoPrueba(t, bd, catID, "Webcam", 45.00, 4, 1)
	_ = crearOrdenPrueba(t, bd, userID, "confirmed", 45.00, "Quito Centro")

	r := nuevoRouterPrueba(t, bd)

	// 1. Sin autenticación -> 401
	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 sin token, llegó %d", rec.Code)
	}

	// 2. Usuario normal -> 403 en todas las rutas admin
	rutasUsuario := []struct {
		metodo string
		ruta   string
		cuerpo []byte
	}{
		{http.MethodGet, "/admin/dashboard", nil},
		{http.MethodGet, "/admin/users", nil},
		{http.MethodPut, "/admin/users/" + strconv.FormatInt(userID, 10) + "/role", []byte(`{"role":"admin"}`)},
		{http.MethodDelete, "/admin/users/" + strconv.FormatInt(userID, 10), nil},
		{http.MethodGet, "/admin/orders", nil},
	}
	for _, caso := range rutasUsuario {
		req = httptest.NewRequest(caso.metodo, caso.ruta, bytes.NewReader(caso.cuerpo))
		req.Header.Set("X-Test-User-ID", strconv.FormatInt(userID, 10))
		req.Header.Set("X-Test-User-Role", "user")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("se esperaba 403 en %s %s para rol user, llegó %d", caso.metodo, caso.ruta, rec.Code)
		}
	}

	// 3. GET /admin/dashboard como admin -> 200 y claves JSON exactas
	req = httptest.NewRequest(http.MethodGet, "/admin/dashboard", nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en dashboard, llegó %d: %s", rec.Code, rec.Body.String())
	}
	var mapaDashboard map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &mapaDashboard); err != nil {
		t.Fatalf("decodificar dashboard: %v", err)
	}
	for _, clave := range []string{"total_users", "total_products", "total_orders", "total_revenue", "low_stock_products"} {
		if _, existe := mapaDashboard[clave]; !existe {
			t.Fatalf("falta la clave JSON %q en dashboard", clave)
		}
	}

	// 4. GET /admin/users como admin -> 200
	req = httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en users, llegó %d", rec.Code)
	}
	var usuarios []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &usuarios); err != nil {
		t.Fatalf("decodificar users: %v", err)
	}
	if len(usuarios) != 2 {
		t.Fatalf("se esperaban 2 usuarios, llegaron %d", len(usuarios))
	}
	for _, clave := range []string{"id", "name", "email", "role", "active", "created_at"} {
		if _, existe := usuarios[0][clave]; !existe {
			t.Fatalf("falta la clave JSON %q en usuario", clave)
		}
	}

	// 5. GET /admin/orders como admin -> 200
	req = httptest.NewRequest(http.MethodGet, "/admin/orders", nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en orders, llegó %d", rec.Code)
	}
	var ordenes []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &ordenes); err != nil {
		t.Fatalf("decodificar orders: %v", err)
	}
	if len(ordenes) != 1 {
		t.Fatalf("se esperaba 1 orden, llegaron %d", len(ordenes))
	}
	for _, clave := range []string{"id", "user_id", "user_email", "status", "total", "shipping_address", "created_at"} {
		if _, existe := ordenes[0][clave]; !existe {
			t.Fatalf("falta la clave JSON %q en orden", clave)
		}
	}

	// 6. PUT /admin/users/{id}/role -> 200 para otro usuario, 400 para sí mismo
	cuerpoRol, _ := json.Marshal(SolicitudRol{Rol: "admin"})
	req = httptest.NewRequest(http.MethodPut, "/admin/users/"+strconv.FormatInt(userID, 10)+"/role", bytes.NewReader(cuerpoRol))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 al actualizar rol, llegó %d: %s", rec.Code, rec.Body.String())
	}

	cuerpoDegradar, _ := json.Marshal(SolicitudRol{Rol: "user"})
	req = httptest.NewRequest(http.MethodPut, "/admin/users/"+strconv.FormatInt(adminID, 10)+"/role", bytes.NewReader(cuerpoDegradar))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 al intentar autodegradarse, llegó %d", rec.Code)
	}

	// 7. DELETE /admin/users/{id} -> 200 para otro usuario, 400 para sí mismo
	req = httptest.NewRequest(http.MethodDelete, "/admin/users/"+strconv.FormatInt(userID, 10), nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 al desactivar usuario, llegó %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodDelete, "/admin/users/"+strconv.FormatInt(adminID, 10), nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 al intentar autodesactivarse, llegó %d", rec.Code)
	}
}
