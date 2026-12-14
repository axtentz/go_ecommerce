package products

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/axtentz/go_ecommerce/pkg/database"
	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type Repositorio struct {
	bd *sql.DB
}

func NuevoRepositorio(bd *sql.DB) *Repositorio {
	return &Repositorio{bd: bd}
}

func (r *Repositorio) ListarCategorias(ctx context.Context) ([]Categoria, error) {
	filas, err := r.bd.QueryContext(ctx, `
		SELECT id, name, description, created_at
		FROM categories
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	// Slice inicializado para devolver [] en JSON cuando no hay filas
	categorias := []Categoria{}
	for filas.Next() {
		var cat Categoria
		if err := filas.Scan(&cat.ID, &cat.Nombre, &cat.Descripcion, &cat.CreadoEn); err != nil {
			return nil, err
		}
		categorias = append(categorias, cat)
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}
	return categorias, nil
}

func (r *Repositorio) CrearCategoria(ctx context.Context, nombre, descripcion string) (*Categoria, error) {
	res, err := r.bd.ExecContext(ctx, `
		INSERT INTO categories (name, description)
		VALUES (?, ?)
	`, nombre, descripcion)
	if err != nil {
		if esErrorUnicidad(err) {
			return nil, fmt.Errorf("%w: la categoría ya existe", utils.ErrConflicto)
		}
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	var cat Categoria
	err = r.bd.QueryRowContext(ctx, `
		SELECT id, name, description, created_at
		FROM categories
		WHERE id = ?
	`, id).Scan(&cat.ID, &cat.Nombre, &cat.Descripcion, &cat.CreadoEn)
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *Repositorio) Listar(ctx context.Context, filtro FiltroProducto) (*PaginaProductos, error) {
	pagina := filtro.Pagina
	if pagina < 1 {
		pagina = 1
	}
	limite := filtro.Limite
	if limite < 1 {
		limite = 12
	}

	// Solo mostramos productos activos; los eliminados lógicamente quedan ocultos
	condiciones := []string{"p.active = 1"}
	argumentos := []any{}

	if buscar := strings.TrimSpace(filtro.Buscar); buscar != "" {
		patron := "%" + buscar + "%"
		condiciones = append(condiciones, "(LOWER(p.name) LIKE LOWER(?) OR LOWER(p.description) LIKE LOWER(?))")
		argumentos = append(argumentos, patron, patron)
	}
	if filtro.CategoriaID > 0 {
		condiciones = append(condiciones, "p.category_id = ?")
		argumentos = append(argumentos, filtro.CategoriaID)
	}

	clausulaWhere := strings.Join(condiciones, " AND ")

	var total int
	consultaTotal := fmt.Sprintf("SELECT COUNT(*) FROM products p WHERE %s", clausulaWhere)
	if err := r.bd.QueryRowContext(ctx, consultaTotal, argumentos...).Scan(&total); err != nil {
		return nil, err
	}

	desplazamiento := (pagina - 1) * limite
	consultaDatos := fmt.Sprintf(`
		SELECT p.id, p.category_id, COALESCE(c.name, ''), p.name, p.description, p.price, p.stock, p.image_url, p.active, p.created_at, p.updated_at
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		WHERE %s
		ORDER BY p.id DESC
		LIMIT ? OFFSET ?
	`, clausulaWhere)

	// Copiamos los argumentos del filtro para no mutar el slice base
	argsDatos := append(append([]any{}, argumentos...), limite, desplazamiento)
	filas, err := r.bd.QueryContext(ctx, consultaDatos, argsDatos...)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	items := []Producto{}
	for filas.Next() {
		prod, err := escanearProducto(filas.Scan)
		if err != nil {
			return nil, err
		}
		items = append(items, *prod)
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}

	return &PaginaProductos{
		Items:  items,
		Total:  total,
		Pagina: pagina,
		Limite: limite,
	}, nil
}

func (r *Repositorio) ObtenerPorID(ctx context.Context, id int64) (*Producto, error) {
	fila := r.bd.QueryRowContext(ctx, `
		SELECT p.id, p.category_id, COALESCE(c.name, ''), p.name, p.description, p.price, p.stock, p.image_url, p.active, p.created_at, p.updated_at
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		WHERE p.id = ? AND p.active = 1
	`, id)

	prod, err := escanearProducto(fila.Scan)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: producto no encontrado", utils.ErrNoEncontrado)
		}
		return nil, err
	}
	return prod, nil
}

func (r *Repositorio) Crear(ctx context.Context, sol SolicitudCrearProducto) (*Producto, error) {
	res, err := r.bd.ExecContext(ctx, `
		INSERT INTO products (category_id, name, description, price, stock, image_url)
		VALUES (?, ?, ?, ?, ?, ?)
	`, sol.CategoriaID, sol.Nombre, sol.Descripcion, sol.Precio, sol.Stock, sol.ImagenURL)
	if err != nil {
		if esErrorLlaveForanea(err) {
			return nil, fmt.Errorf("%w: categoría no encontrada", utils.ErrValidacion)
		}
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.ObtenerPorID(ctx, id)
}

func (r *Repositorio) Actualizar(ctx context.Context, id int64, sol SolicitudActualizarProducto) (*Producto, error) {
	res, err := r.bd.ExecContext(ctx, `
		UPDATE products
		SET category_id = ?, name = ?, description = ?, price = ?, stock = ?, image_url = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND active = 1
	`, sol.CategoriaID, sol.Nombre, sol.Descripcion, sol.Precio, sol.Stock, sol.ImagenURL, id)
	if err != nil {
		if esErrorLlaveForanea(err) {
			return nil, fmt.Errorf("%w: categoría no encontrada", utils.ErrValidacion)
		}
		return nil, err
	}

	afectadas, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if afectadas == 0 {
		return nil, fmt.Errorf("%w: producto no encontrado", utils.ErrNoEncontrado)
	}

	return r.ObtenerPorID(ctx, id)
}

func (r *Repositorio) EliminarLogico(ctx context.Context, id int64) error {
	return database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE products
			SET active = 0, updated_at = CURRENT_TIMESTAMP
			WHERE id = ? AND active = 1
		`, id)
		if err != nil {
			return err
		}

		afectadas, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if afectadas == 0 {
			return fmt.Errorf("%w: producto no encontrado", utils.ErrNoEncontrado)
		}

		// Quitamos el producto eliminado de los carritos activos
		_, err = tx.ExecContext(ctx, `DELETE FROM cart_items WHERE product_id = ?`, id)
		return err
	})
}

func escanearProducto(escanear func(dest ...any) error) (*Producto, error) {
	var prod Producto
	var activoInt int
	err := escanear(
		&prod.ID,
		&prod.CategoriaID,
		&prod.NombreCategoria,
		&prod.Nombre,
		&prod.Descripcion,
		&prod.Precio,
		&prod.Stock,
		&prod.ImagenURL,
		&activoInt,
		&prod.CreadoEn,
		&prod.ActualizadoEn,
	)
	if err != nil {
		return nil, err
	}
	prod.Activo = activoInt == 1
	return &prod, nil
}

func esErrorUnicidad(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "unique constraint failed")
}

func esErrorLlaveForanea(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "foreign key constraint failed")
}
