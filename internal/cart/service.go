package cart

import (
	"context"
	"fmt"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type Servicio struct {
	repo *Repositorio
}

func NuevoServicio(repo *Repositorio) *Servicio {
	return &Servicio{repo: repo}
}

func (s *Servicio) ObtenerCarrito(ctx context.Context, usuarioID int64) (*Carrito, error) {
	return s.repo.ObtenerCarrito(ctx, usuarioID)
}

func (s *Servicio) AgregarItem(ctx context.Context, usuarioID int64, req SolicitudAgregarItem) (*Carrito, error) {
	if req.ProductoID <= 0 {
		return nil, fmt.Errorf("%w: product_id debe ser positivo", utils.ErrValidacion)
	}
	if req.Cantidad <= 0 {
		return nil, fmt.Errorf("%w: la cantidad debe ser positiva", utils.ErrValidacion)
	}

	if err := s.repo.AgregarOIncrementarItem(ctx, usuarioID, req.ProductoID, req.Cantidad); err != nil {
		return nil, err
	}
	// Devolvemos el carrito actualizado para evitar otra petición del cliente
	return s.repo.ObtenerCarrito(ctx, usuarioID)
}

func (s *Servicio) ActualizarCantidad(ctx context.Context, usuarioID, itemID int64, req SolicitudActualizarItem) (*Carrito, error) {
	if itemID <= 0 {
		return nil, fmt.Errorf("%w: id de item inválido", utils.ErrValidacion)
	}
	if req.Cantidad <= 0 {
		return nil, fmt.Errorf("%w: la cantidad debe ser positiva", utils.ErrValidacion)
	}

	if err := s.repo.ActualizarCantidadItem(ctx, usuarioID, itemID, req.Cantidad); err != nil {
		return nil, err
	}
	return s.repo.ObtenerCarrito(ctx, usuarioID)
}

func (s *Servicio) EliminarItem(ctx context.Context, usuarioID, itemID int64) error {
	if itemID <= 0 {
		return fmt.Errorf("%w: id de item inválido", utils.ErrValidacion)
	}
	return s.repo.EliminarItem(ctx, usuarioID, itemID)
}

func (s *Servicio) Vaciar(ctx context.Context, usuarioID int64) error {
	return s.repo.Vaciar(ctx, usuarioID)
}
