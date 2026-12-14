package auth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/axtentz/go_ecommerce/pkg/database"
	"github.com/axtentz/go_ecommerce/pkg/middleware"
	"github.com/axtentz/go_ecommerce/pkg/utils"
	"github.com/go-chi/chi/v5"
)

const (
	secretoPrueba   = "secreto-jwt-de-prueba-con-32-caracteres"
	emisorPrueba    = "go_ecommerce_test"
	audienciaPrueba = "go_ecommerce_test_users"
)

func prepararAuthPrueba(t *testing.T) (*sql.DB, *Repositorio, *Servicio, *Handler, chi.Router) {
	t.Helper()

	bd, err := database.Abrir(":memory:")
	if err != nil {
		t.Fatalf("error abriendo bd en memoria: %v", err)
	}
	t.Cleanup(func() { _ = bd.Close() })

	if err := database.EjecutarMigraciones(bd, "../../migrations"); err != nil {
		t.Fatalf("error ejecutando migraciones: %v", err)
	}

	repo := NuevoRepositorio(bd)
	servicio := NuevoServicio(repo, secretoPrueba, emisorPrueba, audienciaPrueba)
	handler := NuevoHandler(servicio)

	r := chi.NewRouter()
	handler.RegistrarRutas(r, middleware.RequiereAuth(secretoPrueba, emisorPrueba, audienciaPrueba))

	return bd, repo, servicio, handler, r
}

func TestServicioRegistroYLogin(t *testing.T) {
	bd, _, servicio, _, _ := prepararAuthPrueba(t)
	ctx := context.Background()

	resp, err := servicio.Registrar(ctx, SolicitudRegistro{
		Nombre: "Alice",
		Correo: "  Alice@Example.com ",
		Clave:  "password123",
	})
	if err != nil {
		t.Fatalf("error en Registrar: %v", err)
	}
	if resp.TokenAcceso == "" || resp.TokenRefresco == "" {
		t.Fatal("se esperaban tokens no vacíos")
	}
	if resp.Usuario.Correo != "alice@example.com" {
		t.Errorf("se esperaba correo normalizado alice@example.com, llegó %s", resp.Usuario.Correo)
	}
	if resp.Usuario.Rol != "user" {
		t.Errorf("se esperaba rol user, llegó %s", resp.Usuario.Rol)
	}
	if !resp.Usuario.Activo {
		t.Error("el usuario nuevo debería estar activo")
	}

	datos, err := utils.ValidarTokenAcceso(resp.TokenAcceso, secretoPrueba, emisorPrueba, audienciaPrueba)
	if err != nil {
		t.Fatalf("error validando token de acceso: %v", err)
	}
	if datos.UsuarioID != resp.Usuario.ID || datos.Rol != "user" {
		t.Errorf("datos inesperados en JWT: %+v", datos)
	}

	// Correo repetido debe devolver ErrConflicto
	_, err = servicio.Registrar(ctx, SolicitudRegistro{
		Nombre: "Alice 2",
		Correo: "alice@example.com",
		Clave:  "password123",
	})
	if !errors.Is(err, utils.ErrConflicto) {
		t.Errorf("se esperaba ErrConflicto por correo duplicado, llegó %v", err)
	}

	// Validaciones de entrada
	if _, err := servicio.Registrar(ctx, SolicitudRegistro{Nombre: "", Correo: "b@example.com", Clave: "password123"}); !errors.Is(err, utils.ErrValidacion) {
		t.Errorf("se esperaba ErrValidacion por nombre vacío, llegó %v", err)
	}
	if _, err := servicio.Registrar(ctx, SolicitudRegistro{Nombre: "Bob", Correo: "correo-malo", Clave: "password123"}); !errors.Is(err, utils.ErrValidacion) {
		t.Errorf("se esperaba ErrValidacion por correo inválido, llegó %v", err)
	}
	if _, err := servicio.Registrar(ctx, SolicitudRegistro{Nombre: "Bob", Correo: "bob@example.com", Clave: "123"}); !errors.Is(err, utils.ErrValidacion) {
		t.Errorf("se esperaba ErrValidacion por clave corta, llegó %v", err)
	}

	// Login con credenciales válidas
	respLogin, err := servicio.IniciarSesion(ctx, SolicitudLogin{
		Correo: "ALICE@example.com",
		Clave:  "password123",
	})
	if err != nil {
		t.Fatalf("error en IniciarSesion: %v", err)
	}
	if respLogin.Usuario.ID != resp.Usuario.ID {
		t.Errorf("se esperaba usuario ID %d, llegó %d", resp.Usuario.ID, respLogin.Usuario.ID)
	}

	// Login con clave mala o correo inexistente
	if _, err := servicio.IniciarSesion(ctx, SolicitudLogin{Correo: "alice@example.com", Clave: "incorrecta"}); !errors.Is(err, utils.ErrNoAutorizado) {
		t.Errorf("se esperaba ErrNoAutorizado con clave incorrecta, llegó %v", err)
	}
	if _, err := servicio.IniciarSesion(ctx, SolicitudLogin{Correo: "noexiste@example.com", Clave: "password123"}); !errors.Is(err, utils.ErrNoAutorizado) {
		t.Errorf("se esperaba ErrNoAutorizado con usuario inexistente, llegó %v", err)
	}

	// Desactivar usuario bloquea el login
	if _, err := bd.Exec(`UPDATE users SET active = 0 WHERE id = ?`, resp.Usuario.ID); err != nil {
		t.Fatalf("error desactivando usuario: %v", err)
	}
	if _, err := servicio.IniciarSesion(ctx, SolicitudLogin{Correo: "alice@example.com", Clave: "password123"}); !errors.Is(err, utils.ErrNoAutorizado) {
		t.Errorf("se esperaba ErrNoAutorizado para usuario inactivo, llegó %v", err)
	}
}

func TestServicioRefrescoYCerrarSesion(t *testing.T) {
	bd, repo, servicio, _, _ := prepararAuthPrueba(t)
	ctx := context.Background()

	respReg, err := servicio.Registrar(ctx, SolicitudRegistro{
		Nombre: "Bob",
		Correo: "bob@example.com",
		Clave:  "password123",
	})
	if err != nil {
		t.Fatalf("error registrando Bob: %v", err)
	}

	// Refrescar rota el token
	respRef, err := servicio.Refrescar(ctx, SolicitudRefresco{TokenRefresco: respReg.TokenRefresco})
	if err != nil {
		t.Fatalf("error en Refrescar: %v", err)
	}
	if respRef.TokenRefresco == respReg.TokenRefresco {
		t.Error("el token rotado debería ser distinto al original")
	}

	// Reusar el token anterior falla
	if _, err := servicio.Refrescar(ctx, SolicitudRefresco{TokenRefresco: respReg.TokenRefresco}); !errors.Is(err, utils.ErrNoAutorizado) {
		t.Errorf("se esperaba ErrNoAutorizado al reusar token rotado, llegó %v", err)
	}

	// Token expirado falla
	planoExp, hashExp, err := utils.GenerarTokenRefresco()
	if err != nil {
		t.Fatalf("error generando token expirado: %v", err)
	}
	if err := repo.GuardarTokenRefresco(ctx, respReg.Usuario.ID, hashExp, time.Now().UTC().Add(-1*time.Hour)); err != nil {
		t.Fatalf("error guardando token expirado: %v", err)
	}
	if _, err := servicio.Refrescar(ctx, SolicitudRefresco{TokenRefresco: planoExp}); !errors.Is(err, utils.ErrNoAutorizado) {
		t.Errorf("se esperaba ErrNoAutorizado con token expirado, llegó %v", err)
	}

	// Otro usuario no puede revocar el token de Bob
	respOtro, err := servicio.Registrar(ctx, SolicitudRegistro{
		Nombre: "Carol",
		Correo: "carol@example.com",
		Clave:  "password123",
	})
	if err != nil {
		t.Fatalf("error registrando Carol: %v", err)
	}
	if err := servicio.CerrarSesion(ctx, respOtro.Usuario.ID, SolicitudLogout{TokenRefresco: respRef.TokenRefresco}); !errors.Is(err, utils.ErrProhibido) {
		t.Errorf("se esperaba ErrProhibido al revocar token ajeno, llegó %v", err)
	}

	// Bob cierra sesión con su token específico
	if err := servicio.CerrarSesion(ctx, respReg.Usuario.ID, SolicitudLogout{TokenRefresco: respRef.TokenRefresco}); err != nil {
		t.Fatalf("error en CerrarSesion: %v", err)
	}
	if _, err := servicio.Refrescar(ctx, SolicitudRefresco{TokenRefresco: respRef.TokenRefresco}); !errors.Is(err, utils.ErrNoAutorizado) {
		t.Errorf("se esperaba ErrNoAutorizado tras cerrar sesión, llegó %v", err)
	}

	// Logout sin refresh_token revoca todas las sesiones de Carol
	respLogin, err := servicio.IniciarSesion(ctx, SolicitudLogin{Correo: "carol@example.com", Clave: "password123"})
	if err != nil {
		t.Fatalf("error iniciando sesión con Carol: %v", err)
	}
	if err := servicio.CerrarSesion(ctx, respOtro.Usuario.ID, SolicitudLogout{}); err != nil {
		t.Fatalf("error cerrando todas las sesiones: %v", err)
	}

	var activos int
	if err := bd.QueryRow(`SELECT COUNT(*) FROM refresh_tokens WHERE user_id = ? AND revoked = 0`, respOtro.Usuario.ID).Scan(&activos); err != nil {
		t.Fatalf("error contando tokens activos: %v", err)
	}
	if activos != 0 {
		t.Errorf("se esperaban 0 tokens activos para Carol, quedaron %d", activos)
	}
	if _, err := servicio.Refrescar(ctx, SolicitudRefresco{TokenRefresco: respLogin.TokenRefresco}); !errors.Is(err, utils.ErrNoAutorizado) {
		t.Errorf("se esperaba ErrNoAutorizado tras revocar todos los tokens, llegó %v", err)
	}
}

func TestServicioAsegurarAdminYPerfil(t *testing.T) {
	_, repo, servicio, _, _ := prepararAuthPrueba(t)
	ctx := context.Background()

	if err := servicio.AsegurarAdmin(ctx, "Admin", "admin@ecommerce.local", "admin123456"); err != nil {
		t.Fatalf("error en AsegurarAdmin: %v", err)
	}
	// Segunda llamada debe ser idempotente
	if err := servicio.AsegurarAdmin(ctx, "Admin", "admin@ecommerce.local", "admin123456"); err != nil {
		t.Fatalf("error en segunda llamada a AsegurarAdmin: %v", err)
	}

	admin, err := repo.BuscarUsuarioPorCorreo(ctx, "admin@ecommerce.local")
	if err != nil {
		t.Fatalf("error buscando admin: %v", err)
	}
	if admin.Rol != "admin" {
		t.Errorf("se esperaba rol admin, llegó %s", admin.Rol)
	}

	perfil, err := servicio.ObtenerPerfil(ctx, admin.ID)
	if err != nil {
		t.Fatalf("error en ObtenerPerfil: %v", err)
	}
	if perfil.Correo != "admin@ecommerce.local" {
		t.Errorf("se esperaba admin@ecommerce.local, llegó %s", perfil.Correo)
	}

	if _, err := servicio.ObtenerPerfil(ctx, 99999); !errors.Is(err, utils.ErrNoEncontrado) {
		t.Errorf("se esperaba ErrNoEncontrado para usuario inexistente, llegó %v", err)
	}
}

func TestHandlerRutas(t *testing.T) {
	_, _, _, handler, router := prepararAuthPrueba(t)

	hacerJSON := func(metodo, ruta string, cuerpo any, token string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if cuerpo != nil {
			if err := json.NewEncoder(&buf).Encode(cuerpo); err != nil {
				t.Fatalf("error codificando JSON: %v", err)
			}
		}
		req := httptest.NewRequest(metodo, ruta, &buf)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// POST /register -> 201
	rec := hacerJSON(http.MethodPost, "/register", SolicitudRegistro{
		Nombre: "Dave",
		Correo: "dave@example.com",
		Clave:  "password123",
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 en /register, llegó %d: %s", rec.Code, rec.Body.String())
	}

	var respReg RespuestaToken
	if err := json.NewDecoder(rec.Body).Decode(&respReg); err != nil {
		t.Fatalf("error decodificando respuesta de registro: %v", err)
	}
	if respReg.TokenAcceso == "" || respReg.TokenRefresco == "" || respReg.Usuario.Correo != "dave@example.com" {
		t.Fatalf("respuesta de registro inesperada: %+v", respReg)
	}

	// POST /register duplicado -> 409
	rec = hacerJSON(http.MethodPost, "/register", SolicitudRegistro{
		Nombre: "Dave",
		Correo: "dave@example.com",
		Clave:  "password123",
	}, "")
	if rec.Code != http.StatusConflict {
		t.Errorf("se esperaba 409 por registro duplicado, llegó %d", rec.Code)
	}

	// POST /login -> 200
	rec = hacerJSON(http.MethodPost, "/login", SolicitudLogin{
		Correo: "dave@example.com",
		Clave:  "password123",
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en /login, llegó %d: %s", rec.Code, rec.Body.String())
	}
	var respLogin RespuestaToken
	if err := json.NewDecoder(rec.Body).Decode(&respLogin); err != nil {
		t.Fatalf("error decodificando respuesta de login: %v", err)
	}

	// GET /me sin token -> 401
	rec = hacerJSON(http.MethodGet, "/me", nil, "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("se esperaba 401 en /me sin token, llegó %d", rec.Code)
	}

	// GET /me con token -> 200
	rec = hacerJSON(http.MethodGet, "/me", nil, respLogin.TokenAcceso)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en /me, llegó %d: %s", rec.Code, rec.Body.String())
	}
	var yo Usuario
	if err := json.NewDecoder(rec.Body).Decode(&yo); err != nil {
		t.Fatalf("error decodificando /me: %v", err)
	}
	if yo.Correo != "dave@example.com" {
		t.Errorf("se esperaba dave@example.com en /me, llegó %s", yo.Correo)
	}

	// Verificamos compatibilidad directa con middleware.ConContextoUsuario
	reqDirecta := httptest.NewRequest(http.MethodGet, "/me", nil)
	ctxUsuario := middleware.ConContextoUsuario(reqDirecta.Context(), respReg.Usuario.ID, respReg.Usuario.Correo, respReg.Usuario.Rol)
	recDirecto := httptest.NewRecorder()
	handler.Perfil(recDirecto, reqDirecta.WithContext(ctxUsuario))
	if recDirecto.Code != http.StatusOK {
		t.Errorf("se esperaba 200 llamando Perfil con ConContextoUsuario, llegó %d", recDirecto.Code)
	}

	// POST /refresh -> 200
	rec = hacerJSON(http.MethodPost, "/refresh", SolicitudRefresco{TokenRefresco: respLogin.TokenRefresco}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en /refresh, llegó %d: %s", rec.Code, rec.Body.String())
	}
	var respRef RespuestaToken
	if err := json.NewDecoder(rec.Body).Decode(&respRef); err != nil {
		t.Fatalf("error decodificando /refresh: %v", err)
	}

	// POST /logout sin token -> 401
	rec = hacerJSON(http.MethodPost, "/logout", SolicitudLogout{TokenRefresco: respRef.TokenRefresco}, "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("se esperaba 401 en /logout sin token, llegó %d", rec.Code)
	}

	// POST /logout con token -> 200
	rec = hacerJSON(http.MethodPost, "/logout", SolicitudLogout{TokenRefresco: respRef.TokenRefresco}, respRef.TokenAcceso)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 en /logout, llegó %d: %s", rec.Code, rec.Body.String())
	}

	// POST /refresh con token cerrado -> 401
	rec = hacerJSON(http.MethodPost, "/refresh", SolicitudRefresco{TokenRefresco: respRef.TokenRefresco}, "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("se esperaba 401 en /refresh después de logout, llegó %d", rec.Code)
	}
}

func TestRechazarClaveSoloEspacios(t *testing.T) {
	_, _, servicio, _, _ := prepararAuthPrueba(t)
	ctx := context.Background()

	clavesInvalidas := []string{
		"      ",
		" \t\n   ",
		"ñññññ", // 10 bytes pero solo 5 runas
	}
	for _, clave := range clavesInvalidas {
		if _, err := servicio.Registrar(ctx, SolicitudRegistro{
			Nombre: "Usuario",
			Correo: "espacios@example.com",
			Clave:  clave,
		}); !errors.Is(err, utils.ErrValidacion) {
			t.Errorf("se esperaba ErrValidacion en Registrar para clave %q, llegó %v", clave, err)
		}

		if err := servicio.AsegurarAdmin(ctx, "Admin", "admin-espacios@example.com", clave); !errors.Is(err, utils.ErrValidacion) {
			t.Errorf("se esperaba ErrValidacion en AsegurarAdmin para clave %q, llegó %v", clave, err)
		}
	}

	// 6 runas válidas deben aceptarse
	if _, err := servicio.Registrar(ctx, SolicitudRegistro{
		Nombre: "Usuario Runas",
		Correo: "runas@example.com",
		Clave:  "áéíóú1",
	}); err != nil {
		t.Fatalf("no se esperaba error con clave de 6 runas: %v", err)
	}
}

func TestRechazarDobleRefresco(t *testing.T) {
	bd, repo, servicio, _, router := prepararAuthPrueba(t)
	ctx := context.Background()

	respReg, err := servicio.Registrar(ctx, SolicitudRegistro{
		Nombre: "Elena",
		Correo: "elena@example.com",
		Clave:  "password123",
	})
	if err != nil {
		t.Fatalf("error registrando usuario: %v", err)
	}

	// Primer refresco vía servicio -> éxito
	respRef, err := servicio.Refrescar(ctx, SolicitudRefresco{TokenRefresco: respReg.TokenRefresco})
	if err != nil {
		t.Fatalf("error en primer Refrescar: %v", err)
	}

	// Segundo refresco con el mismo token -> ErrNoAutorizado
	if _, err := servicio.Refrescar(ctx, SolicitudRefresco{TokenRefresco: respReg.TokenRefresco}); !errors.Is(err, utils.ErrNoAutorizado) {
		t.Errorf("se esperaba ErrNoAutorizado en segundo Refrescar, llegó %v", err)
	}

	// RotarTokenRefresco directo: la segunda rotación con el mismo hash falla y no inserta otro token
	hashActual := utils.HashearToken(respRef.TokenRefresco)
	_, nuevoHash1, err := utils.GenerarTokenRefresco()
	if err != nil {
		t.Fatalf("error generando nuevoHash1: %v", err)
	}
	_, nuevoHash2, err := utils.GenerarTokenRefresco()
	if err != nil {
		t.Fatalf("error generando nuevoHash2: %v", err)
	}
	expira := time.Now().UTC().Add(24 * time.Hour)

	if err := repo.RotarTokenRefresco(ctx, hashActual, nuevoHash1, respReg.Usuario.ID, expira); err != nil {
		t.Fatalf("error en primera rotación directa: %v", err)
	}
	if err := repo.RotarTokenRefresco(ctx, hashActual, nuevoHash2, respReg.Usuario.ID, expira); !errors.Is(err, utils.ErrNoAutorizado) {
		t.Errorf("se esperaba ErrNoAutorizado en segunda rotación directa, llegó %v", err)
	}

	var conteoNuevo2 int
	if err := bd.QueryRow(`SELECT COUNT(*) FROM refresh_tokens WHERE token_hash = ?`, nuevoHash2).Scan(&conteoNuevo2); err != nil {
		t.Fatalf("error consultando refresh_tokens: %v", err)
	}
	if conteoNuevo2 != 0 {
		t.Errorf("no debía insertarse nuevoHash2 tras rotación fallida, se encontraron %d filas", conteoNuevo2)
	}

	// Doble refresco por HTTP: primero 200, segundo 401
	respLogin, err := servicio.IniciarSesion(ctx, SolicitudLogin{Correo: "elena@example.com", Clave: "password123"})
	if err != nil {
		t.Fatalf("error iniciando sesión: %v", err)
	}

	hacerRefresh := func(token string) int {
		cuerpo, _ := json.Marshal(SolicitudRefresco{TokenRefresco: token})
		req := httptest.NewRequest(http.MethodPost, "/refresh", bytes.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	if code := hacerRefresh(respLogin.TokenRefresco); code != http.StatusOK {
		t.Fatalf("se esperaba 200 en primer POST /refresh, llegó %d", code)
	}
	if code := hacerRefresh(respLogin.TokenRefresco); code != http.StatusUnauthorized {
		t.Errorf("se esperaba 401 en segundo POST /refresh con el mismo token, llegó %d", code)
	}
}
