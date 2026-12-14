package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

const (
	ttlAccesoPorDefecto   = 15 * time.Minute
	ttlRefrescoPorDefecto = 7 * 24 * time.Hour
	longitudMinClave      = 6
	longitudMaxClave      = 72
)

type RepositorioAuth interface {
	CrearUsuario(ctx context.Context, usuario *Usuario) error
	BuscarUsuarioPorCorreo(ctx context.Context, correo string) (*Usuario, error)
	BuscarUsuarioPorID(ctx context.Context, id int64) (*Usuario, error)
	GuardarTokenRefresco(ctx context.Context, usuarioID int64, tokenHash string, expiraEn time.Time) error
	BuscarTokenRefresco(ctx context.Context, tokenHash string) (*TokenRefresco, error)
	RevocarTokenRefresco(ctx context.Context, tokenHash string) error
	RevocarTokensUsuario(ctx context.Context, usuarioID int64) error
	RotarTokenRefresco(ctx context.Context, hashActual, nuevoHash string, usuarioID int64, expiraEn time.Time) error
}

type Servicio struct {
	repo         RepositorioAuth
	secretoJWT   string
	emisorJWT    string
	audienciaJWT string
	ttlAcceso    time.Duration
	ttlRefresco  time.Duration
}

func NuevoServicio(repo RepositorioAuth, secretoJWT, emisorJWT, audienciaJWT string) *Servicio {
	return &Servicio{
		repo:         repo,
		secretoJWT:   secretoJWT,
		emisorJWT:    emisorJWT,
		audienciaJWT: audienciaJWT,
		ttlAcceso:    ttlAccesoPorDefecto,
		ttlRefresco:  ttlRefrescoPorDefecto,
	}
}

func (s *Servicio) Registrar(ctx context.Context, sol SolicitudRegistro) (*RespuestaToken, error) {
	nombre := strings.TrimSpace(sol.Nombre)
	correo := strings.ToLower(strings.TrimSpace(sol.Correo))

	if err := utils.ValidarObligatorio(nombre, "nombre"); err != nil {
		return nil, err
	}
	if err := utils.ValidarCorreo(correo); err != nil {
		return nil, err
	}
	if err := validarClave(sol.Clave); err != nil {
		return nil, err
	}

	if _, err := s.repo.BuscarUsuarioPorCorreo(ctx, correo); err == nil {
		return nil, fmt.Errorf("%w: el correo ya está registrado", utils.ErrConflicto)
	} else if !errors.Is(err, utils.ErrNoEncontrado) {
		return nil, err
	}

	hash, err := utils.EncriptarClave(sol.Clave)
	if err != nil {
		return nil, err
	}

	usuario := &Usuario{
		Nombre:    nombre,
		Correo:    correo,
		ClaveHash: hash,
		Rol:       "user",
		Activo:    true,
	}
	if err := s.repo.CrearUsuario(ctx, usuario); err != nil {
		return nil, err
	}

	return s.emitirTokens(ctx, usuario)
}

func (s *Servicio) IniciarSesion(ctx context.Context, sol SolicitudLogin) (*RespuestaToken, error) {
	correo := strings.ToLower(strings.TrimSpace(sol.Correo))
	if err := utils.ValidarCorreo(correo); err != nil {
		return nil, err
	}
	if err := utils.ValidarObligatorio(sol.Clave, "contraseña"); err != nil {
		return nil, err
	}

	usuario, err := s.repo.BuscarUsuarioPorCorreo(ctx, correo)
	if err != nil {
		if errors.Is(err, utils.ErrNoEncontrado) {
			return nil, fmt.Errorf("%w: credenciales inválidas", utils.ErrNoAutorizado)
		}
		return nil, err
	}

	if !usuario.Activo {
		return nil, fmt.Errorf("%w: la cuenta está inactiva", utils.ErrNoAutorizado)
	}

	if err := utils.VerificarClave(usuario.ClaveHash, sol.Clave); err != nil {
		return nil, fmt.Errorf("%w: credenciales inválidas", utils.ErrNoAutorizado)
	}

	return s.emitirTokens(ctx, usuario)
}

func (s *Servicio) Refrescar(ctx context.Context, sol SolicitudRefresco) (*RespuestaToken, error) {
	tokenPlano := strings.TrimSpace(sol.TokenRefresco)
	if err := utils.ValidarObligatorio(tokenPlano, "refresh_token"); err != nil {
		return nil, err
	}

	tokenHash := utils.HashearToken(tokenPlano)
	tr, err := s.repo.BuscarTokenRefresco(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, utils.ErrNoEncontrado) {
			return nil, fmt.Errorf("%w: refresh token inválido", utils.ErrNoAutorizado)
		}
		return nil, err
	}

	if tr.Revocado || time.Now().UTC().After(tr.ExpiraEn) {
		return nil, fmt.Errorf("%w: refresh token expirado o revocado", utils.ErrNoAutorizado)
	}

	usuario, err := s.repo.BuscarUsuarioPorID(ctx, tr.UsuarioID)
	if err != nil {
		if errors.Is(err, utils.ErrNoEncontrado) {
			return nil, fmt.Errorf("%w: usuario no encontrado", utils.ErrNoAutorizado)
		}
		return nil, err
	}
	if !usuario.Activo {
		return nil, fmt.Errorf("%w: la cuenta está inactiva", utils.ErrNoAutorizado)
	}

	tokenAcceso, tokenPlano, nuevoHash, expiraEn, err := s.prepararTokens(usuario)
	if err != nil {
		return nil, err
	}

	// Rotamos el refresh token de forma atómica para que el anterior no pueda volver a usarse
	if err := s.repo.RotarTokenRefresco(ctx, tokenHash, nuevoHash, usuario.ID, expiraEn); err != nil {
		return nil, err
	}

	return &RespuestaToken{
		TokenAcceso:   tokenAcceso,
		TokenRefresco: tokenPlano,
		Usuario:       *usuario,
	}, nil
}

func (s *Servicio) CerrarSesion(ctx context.Context, usuarioID int64, sol SolicitudLogout) error {
	tokenPlano := strings.TrimSpace(sol.TokenRefresco)
	if tokenPlano == "" {
		// Si no envían token específico, cerramos todas las sesiones activas del usuario
		return s.repo.RevocarTokensUsuario(ctx, usuarioID)
	}

	tokenHash := utils.HashearToken(tokenPlano)
	tr, err := s.repo.BuscarTokenRefresco(ctx, tokenHash)
	if err != nil {
		return err
	}
	if tr.UsuarioID != usuarioID {
		return fmt.Errorf("%w: el token no pertenece al usuario", utils.ErrProhibido)
	}

	return s.repo.RevocarTokenRefresco(ctx, tokenHash)
}

func (s *Servicio) ObtenerPerfil(ctx context.Context, usuarioID int64) (*Usuario, error) {
	usuario, err := s.repo.BuscarUsuarioPorID(ctx, usuarioID)
	if err != nil {
		return nil, err
	}
	if !usuario.Activo {
		return nil, fmt.Errorf("%w: la cuenta está inactiva", utils.ErrNoAutorizado)
	}
	return usuario, nil
}

func (s *Servicio) AsegurarAdmin(ctx context.Context, nombre, correo, clave string) error {
	nombre = strings.TrimSpace(nombre)
	correo = strings.ToLower(strings.TrimSpace(correo))

	if err := utils.ValidarObligatorio(nombre, "nombre"); err != nil {
		return err
	}
	if err := utils.ValidarCorreo(correo); err != nil {
		return err
	}
	if err := validarClave(clave); err != nil {
		return err
	}

	_, err := s.repo.BuscarUsuarioPorCorreo(ctx, correo)
	if err == nil {
		return nil
	}
	if !errors.Is(err, utils.ErrNoEncontrado) {
		return err
	}

	hash, err := utils.EncriptarClave(clave)
	if err != nil {
		return err
	}

	admin := &Usuario{
		Nombre:    nombre,
		Correo:    correo,
		ClaveHash: hash,
		Rol:       "admin",
		Activo:    true,
	}
	if err := s.repo.CrearUsuario(ctx, admin); err != nil && !errors.Is(err, utils.ErrConflicto) {
		return err
	}
	return nil
}

func (s *Servicio) prepararTokens(usuario *Usuario) (string, string, string, time.Time, error) {
	tokenAcceso, err := utils.GenerarTokenAcceso(
		usuario.ID,
		usuario.Correo,
		usuario.Rol,
		s.secretoJWT,
		s.emisorJWT,
		s.audienciaJWT,
		s.ttlAcceso,
	)
	if err != nil {
		return "", "", "", time.Time{}, err
	}

	tokenPlano, tokenHash, err := utils.GenerarTokenRefresco()
	if err != nil {
		return "", "", "", time.Time{}, err
	}

	expiraEn := time.Now().UTC().Add(s.ttlRefresco)
	return tokenAcceso, tokenPlano, tokenHash, expiraEn, nil
}

func (s *Servicio) emitirTokens(ctx context.Context, usuario *Usuario) (*RespuestaToken, error) {
	tokenAcceso, tokenPlano, tokenHash, expiraEn, err := s.prepararTokens(usuario)
	if err != nil {
		return nil, err
	}

	if err := s.repo.GuardarTokenRefresco(ctx, usuario.ID, tokenHash, expiraEn); err != nil {
		return nil, err
	}

	return &RespuestaToken{
		TokenAcceso:   tokenAcceso,
		TokenRefresco: tokenPlano,
		Usuario:       *usuario,
	}, nil
}

func validarClave(clave string) error {
	if strings.TrimSpace(clave) == "" {
		return fmt.Errorf("%w: la contraseña es obligatoria", utils.ErrValidacion)
	}
	if utf8.RuneCountInString(clave) < longitudMinClave {
		return fmt.Errorf("%w: la contraseña debe tener al menos %d caracteres", utils.ErrValidacion, longitudMinClave)
	}
	// Bcrypt trunca claves mayores a 72 bytes, así que limitamos el largo desde aquí
	if len(clave) > longitudMaxClave {
		return fmt.Errorf("%w: la contraseña no puede superar %d caracteres", utils.ErrValidacion, longitudMaxClave)
	}
	return nil
}
