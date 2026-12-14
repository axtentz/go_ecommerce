package orders

import (
	"context"
	"fmt"
	"strings"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

// RepositorioOrdenes define las operaciones de persistencia que necesita el servicio de órdenes.
type RepositorioOrdenes interface {
	CrearDesdeCarrito(ctx context.Context, usuarioID int64, direccionEnvio string) (*Orden, error)
	ListarPorUsuario(ctx context.Context, usuarioID int64) ([]Orden, error)
	ObtenerPorID(ctx context.Context, ordenID int64) (*Orden, error)
	Cancelar(ctx context.Context, ordenID int64) error
	ActualizarEstado(ctx context.Context, ordenID int64, estadoActual, nuevoEstado EstadoOrden) error
}

type Servicio struct {
	repo RepositorioOrdenes
}

func NuevoServicio(repo RepositorioOrdenes) *Servicio {
	return &Servicio{repo: repo}
}

func (s *Servicio) CrearOrden(ctx context.Context, usuarioID int64, direccionEnvio string) (*Orden, error) {
	if err := utils.ValidarObligatorio(direccionEnvio, "shipping_address"); err != nil {
		return nil, err
	}
	return s.repo.CrearDesdeCarrito(ctx, usuarioID, strings.TrimSpace(direccionEnvio))
}

func (s *Servicio) ListarOrdenes(ctx context.Context, usuarioID int64) ([]Orden, error) {
	return s.repo.ListarPorUsuario(ctx, usuarioID)
}

func (s *Servicio) ObtenerOrdenPorID(ctx context.Context, usuarioID int64, rol string, ordenID int64) (*Orden, error) {
	orden, err := s.repo.ObtenerPorID(ctx, ordenID)
	if err != nil {
		return nil, err
	}
	// Solo el dueño de la orden o un admin puede verla
	if rol != "admin" && orden.UsuarioID != usuarioID {
		return nil, fmt.Errorf("%w: no tienes acceso a esta orden", utils.ErrProhibido)
	}
	return orden, nil
}

func (s *Servicio) CancelarOrden(ctx context.Context, usuarioID int64, rol string, ordenID int64) (*Orden, error) {
	orden, err := s.repo.ObtenerPorID(ctx, ordenID)
	if err != nil {
		return nil, err
	}
	if rol != "admin" && orden.UsuarioID != usuarioID {
		return nil, fmt.Errorf("%w: no tienes acceso a esta orden", utils.ErrProhibido)
	}
	if err := s.repo.Cancelar(ctx, ordenID); err != nil {
		return nil, err
	}
	return s.repo.ObtenerPorID(ctx, ordenID)
}

func (s *Servicio) ActualizarEstado(ctx context.Context, ordenID int64, estado string) (*Orden, error) {
	siguiente := EstadoOrden(strings.TrimSpace(estado))
	if !siguiente.EsValido() {
		return nil, fmt.Errorf("%w: estado inválido %q", utils.ErrValidacion, estado)
	}

	orden, err := s.repo.ObtenerPorID(ctx, ordenID)
	if err != nil {
		return nil, err
	}
	if !orden.Estado.PuedePasarA(siguiente) {
		return nil, fmt.Errorf("%w: no se puede pasar de %q a %q", utils.ErrConflicto, orden.Estado, siguiente)
	}

	// Si el admin cancela, reutilizamos la lógica que devuelve el stock
	if siguiente == EstadoCancelada {
		if err := s.repo.Cancelar(ctx, ordenID); err != nil {
			return nil, err
		}
	} else {
		if err := s.repo.ActualizarEstado(ctx, ordenID, orden.Estado, siguiente); err != nil {
			return nil, err
		}
	}

	return s.repo.ObtenerPorID(ctx, ordenID)
}
