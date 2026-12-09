package auth

import "time"

type Usuario struct {
	ID            int64     `json:"id"`
	Nombre        string    `json:"name"`
	Correo        string    `json:"email"`
	ClaveHash     string    `json:"-"`
	Rol           string    `json:"role"`
	Activo        bool      `json:"active"`
	CreadoEn      time.Time `json:"created_at"`
	ActualizadoEn time.Time `json:"updated_at"`
}

type TokenRefresco struct {
	ID        int64     `json:"id"`
	UsuarioID int64     `json:"user_id"`
	TokenHash string    `json:"-"`
	ExpiraEn  time.Time `json:"expires_at"`
	Revocado  bool      `json:"revoked"`
	CreadoEn  time.Time `json:"created_at"`
}

type SolicitudRegistro struct {
	Nombre string `json:"name"`
	Correo string `json:"email"`
	Clave  string `json:"password"`
}

type SolicitudLogin struct {
	Correo string `json:"email"`
	Clave  string `json:"password"`
}

type SolicitudRefresco struct {
	TokenRefresco string `json:"refresh_token"`
}

type SolicitudLogout struct {
	TokenRefresco string `json:"refresh_token"`
}

type RespuestaToken struct {
	TokenAcceso   string  `json:"access_token"`
	TokenRefresco string  `json:"refresh_token"`
	Usuario       Usuario `json:"user"`
}
