package orders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"github.com/axtentz/go_ecommerce/pkg/database"
	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type Repositorio struct {
	bd *sql.DB
}

func NuevoRepositorio(bd *sql.DB) *Repositorio {
	return &Repositorio{bd: bd}
}

type filaCarrito struct {
	productoID     int64
	cantidad       int
	nombreProducto string
	precioUnitario float64
	stock          int
	activo         int
}

func (r *Repositorio) CrearDesdeCarrito(ctx context.Context, usuarioID int64, direccionEnvio string) (*Orden, error) {
	var creada *Orden

	err := database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		filas, err := tx.QueryContext(ctx, `
			SELECT ci.product_id, ci.quantity, p.name, p.price, p.stock, p.active
			FROM cart_items ci
			JOIN products p ON p.id = ci.product_id
			WHERE ci.user_id = ?
			ORDER BY ci.id ASC
		`, usuarioID)
		if err != nil {
			return fmt.Errorf("consultar carrito: %w", err)
		}

		var itemsCarrito []filaCarrito
		for filas.Next() {
			var fila filaCarrito
			if err := filas.Scan(&fila.productoID, &fila.cantidad, &fila.nombreProducto, &fila.precioUnitario, &fila.stock, &fila.activo); err != nil {
				_ = filas.Close()
				return fmt.Errorf("leer item del carrito: %w", err)
			}
			itemsCarrito = append(itemsCarrito, fila)
		}
		if err := filas.Err(); err != nil {
			_ = filas.Close()
			return fmt.Errorf("recorrer carrito: %w", err)
		}
		// Cerramos antes de escribir para no trabar la única conexión de SQLite
		_ = filas.Close()

		if len(itemsCarrito) == 0 {
			return fmt.Errorf("%w: el carrito está vacío", utils.ErrValidacion)
		}

		var total float64
		for _, item := range itemsCarrito {
			if item.activo == 0 {
				return fmt.Errorf("%w: el producto %q no está disponible", utils.ErrValidacion, item.nombreProducto)
			}
			if item.stock < item.cantidad {
				return fmt.Errorf("%w: stock insuficiente para %q", utils.ErrSinStock, item.nombreProducto)
			}
			total += item.precioUnitario * float64(item.cantidad)
		}
		total = math.Round(total*100) / 100

		res, err := tx.ExecContext(ctx, `
			INSERT INTO orders (user_id, status, total, shipping_address)
			VALUES (?, ?, ?, ?)
		`, usuarioID, string(EstadoPendiente), total, direccionEnvio)
		if err != nil {
			return fmt.Errorf("insertar orden: %w", err)
		}

		ordenID, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("obtener id de orden: %w", err)
		}

		items := make([]ItemOrden, 0, len(itemsCarrito))
		for _, item := range itemsCarrito {
			resItem, err := tx.ExecContext(ctx, `
				INSERT INTO order_items (order_id, product_id, product_name, quantity, unit_price)
				VALUES (?, ?, ?, ?, ?)
			`, ordenID, item.productoID, item.nombreProducto, item.cantidad, item.precioUnitario)
			if err != nil {
				return fmt.Errorf("insertar item de orden: %w", err)
			}

			itemID, err := resItem.LastInsertId()
			if err != nil {
				return fmt.Errorf("obtener id de item: %w", err)
			}

			// Descuento atómico validando que siga alcanzando el stock
			resAct, err := tx.ExecContext(ctx, `
				UPDATE products
				SET stock = stock - ?, updated_at = CURRENT_TIMESTAMP
				WHERE id = ? AND stock >= ?
			`, item.cantidad, item.productoID, item.cantidad)
			if err != nil {
				return fmt.Errorf("descontar stock: %w", err)
			}
			afectadas, err := resAct.RowsAffected()
			if err != nil {
				return fmt.Errorf("verificar stock actualizado: %w", err)
			}
			if afectadas == 0 {
				return fmt.Errorf("%w: stock insuficiente para %q", utils.ErrSinStock, item.nombreProducto)
			}

			items = append(items, ItemOrden{
				ID:             itemID,
				OrdenID:        ordenID,
				ProductoID:     item.productoID,
				NombreProducto: item.nombreProducto,
				Cantidad:       item.cantidad,
				PrecioUnitario: item.precioUnitario,
			})
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM cart_items WHERE user_id = ?`, usuarioID); err != nil {
			return fmt.Errorf("vaciar carrito: %w", err)
		}

		orden := &Orden{Items: items}
		var estadoStr string
		err = tx.QueryRowContext(ctx, `
			SELECT id, user_id, status, total, shipping_address, created_at, updated_at
			FROM orders
			WHERE id = ?
		`, ordenID).Scan(
			&orden.ID,
			&orden.UsuarioID,
			&estadoStr,
			&orden.Total,
			&orden.DireccionEnvio,
			&orden.CreadoEn,
			&orden.ActualizadoEn,
		)
		if err != nil {
			return fmt.Errorf("cargar orden creada: %w", err)
		}
		orden.Estado = EstadoOrden(estadoStr)
		creada = orden
		return nil
	})
	if err != nil {
		return nil, err
	}

	return creada, nil
}

func (r *Repositorio) ListarPorUsuario(ctx context.Context, usuarioID int64) ([]Orden, error) {
	filas, err := r.bd.QueryContext(ctx, `
		SELECT id, user_id, status, total, shipping_address, created_at, updated_at
		FROM orders
		WHERE user_id = ?
		ORDER BY id DESC
	`, usuarioID)
	if err != nil {
		return nil, fmt.Errorf("consultar órdenes: %w", err)
	}

	ordenes := make([]Orden, 0)
	for filas.Next() {
		var orden Orden
		var estadoStr string
		if err := filas.Scan(
			&orden.ID,
			&orden.UsuarioID,
			&estadoStr,
			&orden.Total,
			&orden.DireccionEnvio,
			&orden.CreadoEn,
			&orden.ActualizadoEn,
		); err != nil {
			_ = filas.Close()
			return nil, fmt.Errorf("leer orden: %w", err)
		}
		orden.Estado = EstadoOrden(estadoStr)
		ordenes = append(ordenes, orden)
	}
	if err := filas.Err(); err != nil {
		_ = filas.Close()
		return nil, fmt.Errorf("recorrer órdenes: %w", err)
	}
	_ = filas.Close()

	// Cargamos los items después de cerrar filas para liberar la conexión de SQLite
	for i := range ordenes {
		items, err := r.obtenerItemsOrden(ctx, ordenes[i].ID)
		if err != nil {
			return nil, err
		}
		ordenes[i].Items = items
	}

	return ordenes, nil
}

func (r *Repositorio) ObtenerPorID(ctx context.Context, ordenID int64) (*Orden, error) {
	var orden Orden
	var estadoStr string
	err := r.bd.QueryRowContext(ctx, `
		SELECT id, user_id, status, total, shipping_address, created_at, updated_at
		FROM orders
		WHERE id = ?
	`, ordenID).Scan(
		&orden.ID,
		&orden.UsuarioID,
		&estadoStr,
		&orden.Total,
		&orden.DireccionEnvio,
		&orden.CreadoEn,
		&orden.ActualizadoEn,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: orden no encontrada", utils.ErrNoEncontrado)
		}
		return nil, fmt.Errorf("consultar orden: %w", err)
	}
	orden.Estado = EstadoOrden(estadoStr)

	items, err := r.obtenerItemsOrden(ctx, orden.ID)
	if err != nil {
		return nil, err
	}
	orden.Items = items

	return &orden, nil
}

func (r *Repositorio) Cancelar(ctx context.Context, ordenID int64) error {
	return database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		var estadoStr string
		err := tx.QueryRowContext(ctx, `SELECT status FROM orders WHERE id = ?`, ordenID).Scan(&estadoStr)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: orden no encontrada", utils.ErrNoEncontrado)
			}
			return fmt.Errorf("consultar estado de orden: %w", err)
		}

		estado := EstadoOrden(estadoStr)
		if estado != EstadoPendiente && estado != EstadoConfirmada {
			return fmt.Errorf("%w: no se puede cancelar una orden en estado %q", utils.ErrConflicto, estado)
		}

		// Condición atómica para evitar doble devolución de stock ante cancelaciones concurrentes
		res, err := tx.ExecContext(ctx, `
			UPDATE orders
			SET status = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ? AND status IN ('pending', 'confirmed')
		`, string(EstadoCancelada), ordenID)
		if err != nil {
			return fmt.Errorf("actualizar orden a cancelada: %w", err)
		}
		afectadas, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("verificar orden cancelada: %w", err)
		}
		if afectadas != 1 {
			return fmt.Errorf("%w: la orden ya no se puede cancelar", utils.ErrConflicto)
		}

		filas, err := tx.QueryContext(ctx, `
			SELECT product_id, quantity
			FROM order_items
			WHERE order_id = ?
		`, ordenID)
		if err != nil {
			return fmt.Errorf("consultar items para devolver stock: %w", err)
		}

		type ajusteStock struct {
			productoID int64
			cantidad   int
		}
		var ajustes []ajusteStock
		for filas.Next() {
			var item ajusteStock
			if err := filas.Scan(&item.productoID, &item.cantidad); err != nil {
				_ = filas.Close()
				return fmt.Errorf("leer item para devolver stock: %w", err)
			}
			ajustes = append(ajustes, item)
		}
		if err := filas.Err(); err != nil {
			_ = filas.Close()
			return fmt.Errorf("recorrer items para devolver stock: %w", err)
		}
		_ = filas.Close()

		for _, item := range ajustes {
			if _, err := tx.ExecContext(ctx, `
				UPDATE products
				SET stock = stock + ?, updated_at = CURRENT_TIMESTAMP
				WHERE id = ?
			`, item.cantidad, item.productoID); err != nil {
				return fmt.Errorf("devolver stock: %w", err)
			}
		}

		return nil
	})
}

func (r *Repositorio) ActualizarEstado(ctx context.Context, ordenID int64, estadoActual, nuevoEstado EstadoOrden) error {
	if !estadoActual.PuedePasarA(nuevoEstado) {
		return fmt.Errorf("%w: no se puede pasar de %q a %q", utils.ErrConflicto, estadoActual, nuevoEstado)
	}

	return database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		var existe int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM orders WHERE id = ?`, ordenID).Scan(&existe)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: orden no encontrada", utils.ErrNoEncontrado)
		}
		if err != nil {
			return fmt.Errorf("consultar orden: %w", err)
		}

		// Validamos el estado actual en el WHERE para evitar pisar cambios concurrentes
		res, err := tx.ExecContext(ctx, `
			UPDATE orders
			SET status = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ? AND status = ?
		`, string(nuevoEstado), ordenID, string(estadoActual))
		if err != nil {
			return fmt.Errorf("actualizar estado de orden: %w", err)
		}

		afectadas, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("verificar filas actualizadas: %w", err)
		}
		if afectadas != 1 {
			return fmt.Errorf("%w: el estado de la orden cambió concurrentemente", utils.ErrConflicto)
		}
		return nil
	})
}

func (r *Repositorio) obtenerItemsOrden(ctx context.Context, ordenID int64) ([]ItemOrden, error) {
	filas, err := r.bd.QueryContext(ctx, `
		SELECT id, order_id, product_id, product_name, quantity, unit_price
		FROM order_items
		WHERE order_id = ?
		ORDER BY id ASC
	`, ordenID)
	if err != nil {
		return nil, fmt.Errorf("consultar items de orden: %w", err)
	}
	defer func() { _ = filas.Close() }()

	items := make([]ItemOrden, 0)
	for filas.Next() {
		var item ItemOrden
		if err := filas.Scan(
			&item.ID,
			&item.OrdenID,
			&item.ProductoID,
			&item.NombreProducto,
			&item.Cantidad,
			&item.PrecioUnitario,
		); err != nil {
			return nil, fmt.Errorf("leer item de orden: %w", err)
		}
		items = append(items, item)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("recorrer items de orden: %w", err)
	}
	return items, nil
}
