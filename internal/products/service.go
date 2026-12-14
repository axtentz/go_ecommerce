package products

import (
	"context"
	"fmt"
	"strings"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type RepositorioProductos interface {
	ListarCategorias(ctx context.Context) ([]Categoria, error)
	CrearCategoria(ctx context.Context, nombre, descripcion string) (*Categoria, error)
	Listar(ctx context.Context, filtro FiltroProducto) (*PaginaProductos, error)
	ObtenerPorID(ctx context.Context, id int64) (*Producto, error)
	Crear(ctx context.Context, sol SolicitudCrearProducto) (*Producto, error)
	Actualizar(ctx context.Context, id int64, sol SolicitudActualizarProducto) (*Producto, error)
	EliminarLogico(ctx context.Context, id int64) error
}

type Servicio struct {
	repo RepositorioProductos
}

func NuevoServicio(repo RepositorioProductos) *Servicio {
	return &Servicio{repo: repo}
}

func (s *Servicio) ListarCategorias(ctx context.Context) ([]Categoria, error) {
	return s.repo.ListarCategorias(ctx)
}

func (s *Servicio) CrearCategoria(ctx context.Context, sol SolicitudCrearCategoria) (*Categoria, error) {
	sol.Nombre = strings.TrimSpace(sol.Nombre)
	sol.Descripcion = strings.TrimSpace(sol.Descripcion)

	if err := utils.ValidarObligatorio(sol.Nombre, "name"); err != nil {
		return nil, err
	}

	return s.repo.CrearCategoria(ctx, sol.Nombre, sol.Descripcion)
}

func (s *Servicio) ListarProductos(ctx context.Context, filtro FiltroProducto) (*PaginaProductos, error) {
	if filtro.Pagina < 1 {
		filtro.Pagina = 1
	}
	if filtro.Limite < 1 {
		filtro.Limite = 12
	}
	// Tope máximo por página para evitar consultas demasiado pesadas
	if filtro.Limite > 100 {
		filtro.Limite = 100
	}
	filtro.Buscar = strings.TrimSpace(filtro.Buscar)

	return s.repo.Listar(ctx, filtro)
}

func (s *Servicio) ObtenerProducto(ctx context.Context, id int64) (*Producto, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id de producto inválido", utils.ErrValidacion)
	}
	return s.repo.ObtenerPorID(ctx, id)
}

func (s *Servicio) CrearProducto(ctx context.Context, sol SolicitudCrearProducto) (*Producto, error) {
	sol.Nombre = strings.TrimSpace(sol.Nombre)
	sol.Descripcion = strings.TrimSpace(sol.Descripcion)
	sol.ImagenURL = strings.TrimSpace(sol.ImagenURL)

	if err := validarCamposProducto(sol.CategoriaID, sol.Nombre, sol.Precio, sol.Stock); err != nil {
		return nil, err
	}

	return s.repo.Crear(ctx, sol)
}

func (s *Servicio) ActualizarProducto(ctx context.Context, id int64, sol SolicitudActualizarProducto) (*Producto, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id de producto inválido", utils.ErrValidacion)
	}

	sol.Nombre = strings.TrimSpace(sol.Nombre)
	sol.Descripcion = strings.TrimSpace(sol.Descripcion)
	sol.ImagenURL = strings.TrimSpace(sol.ImagenURL)

	if err := validarCamposProducto(sol.CategoriaID, sol.Nombre, sol.Precio, sol.Stock); err != nil {
		return nil, err
	}

	return s.repo.Actualizar(ctx, id, sol)
}

func (s *Servicio) EliminarProducto(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id de producto inválido", utils.ErrValidacion)
	}
	return s.repo.EliminarLogico(ctx, id)
}

func validarCamposProducto(categoriaID int64, nombre string, precio float64, stock int) error {
	if categoriaID <= 0 {
		return fmt.Errorf("%w: category_id es obligatorio", utils.ErrValidacion)
	}
	if err := utils.ValidarObligatorio(nombre, "name"); err != nil {
		return err
	}
	if err := utils.ValidarPrecio(precio); err != nil {
		return err
	}
	if err := utils.ValidarStock(stock); err != nil {
		return err
	}
	return nil
}
