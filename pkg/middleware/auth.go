package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type claveContexto string

const (
	claveUsuarioID    claveContexto = "usuario_id"
	claveCorreoUsuario claveContexto = "usuario_correo"
	claveRolUsuario    claveContexto = "usuario_rol"
)

func ConContextoUsuario(ctx context.Context, usuarioID int64, correo, rol string) context.Context {
	ctx = context.WithValue(ctx, claveUsuarioID, usuarioID)
	ctx = context.WithValue(ctx, claveCorreoUsuario, correo)
	ctx = context.WithValue(ctx, claveRolUsuario, rol)
	return ctx
}

func ObtenerUsuarioID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(claveUsuarioID).(int64)
	return id, ok
}

func ObtenerCorreoUsuario(ctx context.Context) (string, bool) {
	correo, ok := ctx.Value(claveCorreoUsuario).(string)
	return correo, ok
}

func ObtenerRolUsuario(ctx context.Context) (string, bool) {
	rol, ok := ctx.Value(claveRolUsuario).(string)
	return rol, ok
}

func RequiereAuth(secreto, emisor, audiencia string) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			encabezado := r.Header.Get("Authorization")
			if encabezado == "" {
				utils.EscribirError(w, http.StatusUnauthorized, "falta el encabezado Authorization")
				return
			}

			partes := strings.SplitN(encabezado, " ", 2)
			if len(partes) != 2 || !strings.EqualFold(partes[0], "Bearer") {
				utils.EscribirError(w, http.StatusUnauthorized, "formato de Authorization inválido")
				return
			}

			datos, err := utils.ValidarTokenAcceso(strings.TrimSpace(partes[1]), secreto, emisor, audiencia)
			if err != nil {
				utils.EscribirError(w, http.StatusUnauthorized, "token inválido o expirado")
				return
			}

			ctx := ConContextoUsuario(r.Context(), datos.UsuarioID, datos.Correo, datos.Rol)
			siguiente.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequiereAdmin(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rol, ok := ObtenerRolUsuario(r.Context())
		if !ok || rol != "admin" {
			utils.EscribirError(w, http.StatusForbidden, "se requiere rol de administrador")
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}
