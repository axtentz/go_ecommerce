package admin

import (
	"context"
	"fmt"
	"strings"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type RepositorioAdmin interface {
	ObtenerDashboard(ctx context.Context) (*ResumenDashboard, error)
	ListarUsuarios(ctx context.Context) ([]UsuarioResumen, error)
	ActualizarRolUsuario(ctx context.Context, usuarioID int64, rol string) error
	DesactivarUsuario(ctx context.Context, usuarioID int64) error
	ListarOrdenes(ctx context.Context) ([]OrdenResumen, error)
}

type Servicio struct {
	repo RepositorioAdmin
}

func NuevoServicio(repo RepositorioAdmin) *Servicio {
	return &Servicio{repo: repo}
}

func (s *Servicio) ObtenerDashboard(ctx context.Context) (*ResumenDashboard, error) {
	return s.repo.ObtenerDashboard(ctx)
}

func (s *Servicio) ListarUsuarios(ctx context.Context) ([]UsuarioResumen, error) {
	return s.repo.ListarUsuarios(ctx)
}

func (s *Servicio) ActualizarRolUsuario(ctx context.Context, adminID, usuarioID int64, rol string) error {
	if usuarioID <= 0 {
		return fmt.Errorf("%w: id de usuario inválido", utils.ErrValidacion)
	}

	rol = strings.TrimSpace(rol)
	if rol != "user" && rol != "admin" {
		return fmt.Errorf("%w: rol inválido, debe ser 'user' o 'admin'", utils.ErrValidacion)
	}

	// Evita que un administrador se quite sus propios permisos por accidente
	if adminID == usuarioID && rol != "admin" {
		return fmt.Errorf("%w: no puedes degradar tu propio rol de administrador", utils.ErrValidacion)
	}

	return s.repo.ActualizarRolUsuario(ctx, usuarioID, rol)
}

func (s *Servicio) DesactivarUsuario(ctx context.Context, adminID, usuarioID int64) error {
	if usuarioID <= 0 {
		return fmt.Errorf("%w: id de usuario inválido", utils.ErrValidacion)
	}
	if adminID == usuarioID {
		return fmt.Errorf("%w: no puedes desactivar tu propia cuenta", utils.ErrValidacion)
	}

	return s.repo.DesactivarUsuario(ctx, usuarioID)
}

func (s *Servicio) ListarOrdenes(ctx context.Context) ([]OrdenResumen, error) {
	return s.repo.ListarOrdenes(ctx)
}
