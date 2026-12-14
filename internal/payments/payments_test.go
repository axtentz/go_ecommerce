package payments

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/axtentz/go_ecommerce/pkg/database"
	"github.com/axtentz/go_ecommerce/pkg/middleware"
	"github.com/axtentz/go_ecommerce/pkg/utils"
	"github.com/go-chi/chi/v5"
)

const secretoWebhookPrueba = "secreto-webhook-prueba"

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

func crearProductoPrueba(t *testing.T, bd *sql.DB, nombre string, precio float64, stock int) int64 {
	t.Helper()

	resCat, err := bd.Exec(`INSERT OR IGNORE INTO categories (name) VALUES ('General')`)
	if err != nil {
		t.Fatalf("crear categoría prueba: %v", err)
	}
	catID, _ := resCat.LastInsertId()
	if catID == 0 {
		if err := bd.QueryRow(`SELECT id FROM categories WHERE name = 'General'`).Scan(&catID); err != nil {
			t.Fatalf("consultar categoría prueba: %v", err)
		}
	}

	res, err := bd.Exec(`
		INSERT INTO products (category_id, name, price, stock, active)
		VALUES (?, ?, ?, ?, 1)
	`, catID, nombre, precio, stock)
	if err != nil {
		t.Fatalf("crear producto prueba: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id producto: %v", err)
	}
	return id
}

func crearOrdenPendientePrueba(t *testing.T, bd *sql.DB, usuarioID, productoID int64, cantidad int, precioUnitario float64) int64 {
	t.Helper()

	total := float64(cantidad) * precioUnitario
	resOrden, err := bd.Exec(`
		INSERT INTO orders (user_id, status, total, shipping_address)
		VALUES (?, 'pending', ?, 'Av. Principal 100')
	`, usuarioID, total)
	if err != nil {
		t.Fatalf("crear orden prueba: %v", err)
	}
	ordenID, err := resOrden.LastInsertId()
	if err != nil {
		t.Fatalf("id orden: %v", err)
	}

	if _, err := bd.Exec(`
		INSERT INTO order_items (order_id, product_id, product_name, quantity, unit_price)
		VALUES (?, ?, 'Producto Prueba', ?, ?)
	`, ordenID, productoID, cantidad, precioUnitario); err != nil {
		t.Fatalf("crear item orden prueba: %v", err)
	}

	// Simulamos que el stock ya fue reservado al crear la orden
	if _, err := bd.Exec(`UPDATE products SET stock = stock - ? WHERE id = ?`, cantidad, productoID); err != nil {
		t.Fatalf("descontar stock prueba: %v", err)
	}

	return ordenID
}

func obtenerEstadoOrden(t *testing.T, bd *sql.DB, ordenID int64) string {
	t.Helper()

	var estado string
	if err := bd.QueryRow(`SELECT status FROM orders WHERE id = ?`, ordenID).Scan(&estado); err != nil {
		t.Fatalf("consultar estado orden: %v", err)
	}
	return estado
}

func obtenerStockProducto(t *testing.T, bd *sql.DB, productoID int64) int {
	t.Helper()

	var stock int
	if err := bd.QueryRow(`SELECT stock FROM products WHERE id = ?`, productoID).Scan(&stock); err != nil {
		t.Fatalf("consultar stock producto: %v", err)
	}
	return stock
}

func configurarRouterPagos(bd *sql.DB) (chi.Router, PasarelaTarjeta) {
	repo := NuevoRepositorio(bd)
	tarjeta := PasarelaTarjeta{SecretoWebhook: secretoWebhookPrueba}
	transferencia := PasarelaTransferencia{}
	srv := NuevoServicio(repo, secretoWebhookPrueba, tarjeta, transferencia)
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
	return r, tarjeta
}

func TestCheckoutPolimorfismoTarjetaYTransferencia(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	r, _ := configurarRouterPagos(bd)

	usuarioID := crearUsuarioPrueba(t, bd, "cliente@ejemplo.com", "user")
	otroID := crearUsuarioPrueba(t, bd, "otro@ejemplo.com", "user")
	prodID := crearProductoPrueba(t, bd, "Teclado", 50.00, 10)

	ordenTarjetaID := crearOrdenPendientePrueba(t, bd, usuarioID, prodID, 2, 50.00)
	ordenTransfID := crearOrdenPendientePrueba(t, bd, usuarioID, prodID, 1, 50.00)

	// 1. Checkout con tarjeta ("card")
	cuerpoTarjeta, _ := json.Marshal(SolicitudCheckout{OrdenID: ordenTarjetaID, MetodoPago: "card"})
	req := httptest.NewRequest(http.MethodPost, "/payments/checkout", bytes.NewReader(cuerpoTarjeta))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 en checkout con tarjeta, llegó %d: %s", rec.Code, rec.Body.String())
	}

	var mapaJSON map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &mapaJSON); err != nil {
		t.Fatalf("decodificar json como mapa: %v", err)
	}
	for _, clave := range []string{"id", "order_id", "amount", "status", "provider_ref", "event_id", "created_at", "updated_at"} {
		if _, existe := mapaJSON[clave]; !existe {
			t.Fatalf("falta la clave JSON %q en el pago", clave)
		}
	}

	var pagoTarjeta Pago
	if err := json.Unmarshal(rec.Body.Bytes(), &pagoTarjeta); err != nil {
		t.Fatalf("decodificar pago tarjeta: %v", err)
	}
	if !strings.HasPrefix(pagoTarjeta.Referencia, "card_") {
		t.Fatalf("se esperaba referencia con prefijo card_, llegó %q", pagoTarjeta.Referencia)
	}
	if pagoTarjeta.Estado != "completed" || pagoTarjeta.Monto != 100.00 {
		t.Fatalf("estado o monto inesperado: %+v", pagoTarjeta)
	}
	if estado := obtenerEstadoOrden(t, bd, ordenTarjetaID); estado != "confirmed" {
		t.Fatalf("se esperaba orden confirmada, llegó %q", estado)
	}

	// 2. Reintentar checkout sobre la misma orden ya confirmada -> 409
	req = httptest.NewRequest(http.MethodPost, "/payments/checkout", bytes.NewReader(cuerpoTarjeta))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("se esperaba 409 al pagar orden ya confirmada, llegó %d", rec.Code)
	}

	// 3. Checkout de orden ajena -> 403
	cuerpoAjena, _ := json.Marshal(SolicitudCheckout{OrdenID: ordenTransfID, MetodoPago: "transfer"})
	req = httptest.NewRequest(http.MethodPost, "/payments/checkout", bytes.NewReader(cuerpoAjena))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(otroID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 al pagar orden ajena, llegó %d", rec.Code)
	}

	// 4. Checkout con transferencia ("transfer") probando polimorfismo
	req = httptest.NewRequest(http.MethodPost, "/payments/checkout", bytes.NewReader(cuerpoAjena))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 en checkout con transferencia, llegó %d: %s", rec.Code, rec.Body.String())
	}

	var pagoTransf Pago
	if err := json.Unmarshal(rec.Body.Bytes(), &pagoTransf); err != nil {
		t.Fatalf("decodificar pago transferencia: %v", err)
	}
	if !strings.HasPrefix(pagoTransf.Referencia, "bank_") {
		t.Fatalf("se esperaba referencia con prefijo bank_, llegó %q", pagoTransf.Referencia)
	}
	if estado := obtenerEstadoOrden(t, bd, ordenTransfID); estado != "confirmed" {
		t.Fatalf("se esperaba orden transferencia confirmada, llegó %q", estado)
	}

	// 5. GET /payments/{id} dueño vs otro usuario
	req = httptest.NewRequest(http.MethodGet, "/payments/"+strconv.FormatInt(pagoTarjeta.ID, 10), nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 al consultar pago propio, llegó %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/payments/"+strconv.FormatInt(pagoTarjeta.ID, 10), nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(otroID, 10))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 al consultar pago ajeno, llegó %d", rec.Code)
	}
}

func TestWebhookHMACValidoInvalidoEIdempotencia(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	r, pasarelaTarjeta := configurarRouterPagos(bd)

	usuarioID := crearUsuarioPrueba(t, bd, "webhook@ejemplo.com", "user")
	prodID := crearProductoPrueba(t, bd, "Monitor", 200.00, 5)
	ordenID := crearOrdenPendientePrueba(t, bd, usuarioID, prodID, 1, 200.00)

	// Creamos el pago inicial por checkout
	cuerpoCheckout, _ := json.Marshal(SolicitudCheckout{OrdenID: ordenID, MetodoPago: "card"})
	req := httptest.NewRequest(http.MethodPost, "/payments/checkout", bytes.NewReader(cuerpoCheckout))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("checkout falló: %d %s", rec.Code, rec.Body.String())
	}

	var pago Pago
	if err := json.Unmarshal(rec.Body.Bytes(), &pago); err != nil {
		t.Fatalf("decodificar pago: %v", err)
	}

	evento := EventoWebhook{
		EventID:     "evt_12345",
		ProviderRef: pago.Referencia,
		Status:      "failed",
	}
	cuerpoWebhook, _ := json.Marshal(evento)

	// 1. Firma inválida -> 401
	req = httptest.NewRequest(http.MethodPost, "/payments/webhook", bytes.NewReader(cuerpoWebhook))
	req.Header.Set("X-Webhook-Signature", "firma-invalida")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 por firma inválida, llegó %d", rec.Code)
	}

	// 2. Firma válida -> 200 y actualiza status y event_id
	firmaValida := pasarelaTarjeta.FirmarWebhook(cuerpoWebhook)
	req = httptest.NewRequest(http.MethodPost, "/payments/webhook", bytes.NewReader(cuerpoWebhook))
	req.Header.Set("X-Webhook-Signature", firmaValida)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 con firma válida, llegó %d: %s", rec.Code, rec.Body.String())
	}

	var actualizado Pago
	if err := json.Unmarshal(rec.Body.Bytes(), &actualizado); err != nil {
		t.Fatalf("decodificar pago actualizado: %v", err)
	}
	if actualizado.EventoID != "evt_12345" || actualizado.Estado != "failed" {
		t.Fatalf("se esperaba event_id evt_12345 y estado failed, llegó %+v", actualizado)
	}

	// 3. Reenvío con mismo event_id pero distinto status -> idempotente, mantiene estado original
	eventoDuplicado := EventoWebhook{
		EventID:     "evt_12345",
		ProviderRef: pago.Referencia,
		Status:      "completed",
	}
	cuerpoDuplicado, _ := json.Marshal(eventoDuplicado)
	firmaDuplicada := pasarelaTarjeta.FirmarWebhook(cuerpoDuplicado)

	req = httptest.NewRequest(http.MethodPost, "/payments/webhook", bytes.NewReader(cuerpoDuplicado))
	req.Header.Set("X-Webhook-Signature", firmaDuplicada)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en webhook idempotente, llegó %d: %s", rec.Code, rec.Body.String())
	}

	var idempotente Pago
	if err := json.Unmarshal(rec.Body.Bytes(), &idempotente); err != nil {
		t.Fatalf("decodificar respuesta idempotente: %v", err)
	}
	if idempotente.Estado != "failed" || idempotente.ID != actualizado.ID {
		t.Fatalf("la idempotencia falló, se esperaba estado failed, llegó %+v", idempotente)
	}
}

func TestReembolsoAdminYNoAdminProhibido(t *testing.T) {
	bd := prepararBDParaPrueba(t)
	r, _ := configurarRouterPagos(bd)

	usuarioID := crearUsuarioPrueba(t, bd, "comprador@ejemplo.com", "user")
	adminID := crearUsuarioPrueba(t, bd, "admin@ejemplo.com", "admin")
	prodID := crearProductoPrueba(t, bd, "Audífonos", 80.00, 10)
	ordenID := crearOrdenPendientePrueba(t, bd, usuarioID, prodID, 3, 80.00)

	if stock := obtenerStockProducto(t, bd, prodID); stock != 7 {
		t.Fatalf("se esperaba stock inicial reservado en 7, llegó %d", stock)
	}

	// Checkout
	cuerpoCheckout, _ := json.Marshal(SolicitudCheckout{OrdenID: ordenID, MetodoPago: "transfer"})
	req := httptest.NewRequest(http.MethodPost, "/payments/checkout", bytes.NewReader(cuerpoCheckout))
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("checkout falló: %d %s", rec.Code, rec.Body.String())
	}

	var pago Pago
	if err := json.Unmarshal(rec.Body.Bytes(), &pago); err != nil {
		t.Fatalf("decodificar pago: %v", err)
	}

	rutaReembolso := "/payments/" + strconv.FormatInt(pago.ID, 10) + "/refund"

	// 1. Usuario normal intenta reembolsar -> 403
	req = httptest.NewRequest(http.MethodPost, rutaReembolso, nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(usuarioID, 10))
	req.Header.Set("X-Test-User-Role", "user")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 para usuario no admin, llegó %d", rec.Code)
	}

	// 2. Admin reembolsa -> 200, orden cancelada y stock restaurado
	req = httptest.NewRequest(http.MethodPost, rutaReembolso, nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 al reembolsar como admin, llegó %d: %s", rec.Code, rec.Body.String())
	}

	var reembolsado Pago
	if err := json.Unmarshal(rec.Body.Bytes(), &reembolsado); err != nil {
		t.Fatalf("decodificar pago reembolsado: %v", err)
	}
	if reembolsado.Estado != "refunded" {
		t.Fatalf("se esperaba estado refunded, llegó %q", reembolsado.Estado)
	}
	if estado := obtenerEstadoOrden(t, bd, ordenID); estado != "cancelled" {
		t.Fatalf("se esperaba orden cancelled tras reembolso, llegó %q", estado)
	}
	if stock := obtenerStockProducto(t, bd, prodID); stock != 10 {
		t.Fatalf("se esperaba stock restaurado a 10, llegó %d", stock)
	}

	// 3. Reembolsar por segunda vez -> 409
	req = httptest.NewRequest(http.MethodPost, rutaReembolso, nil)
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(adminID, 10))
	req.Header.Set("X-Test-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("se esperaba 409 al reembolsar dos veces, llegó %d", rec.Code)
	}
}
