package cart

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

func (r *Repositorio) ObtenerCarrito(ctx context.Context, usuarioID int64) (*Carrito, error) {
	// Solo traemos productos activos para no mostrar artículos dados de baja
	const consulta = `
		SELECT ci.id, ci.user_id, ci.product_id, p.name, p.price, p.stock, p.image_url, ci.quantity
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.user_id = ? AND p.active = 1
		ORDER BY ci.id ASC
	`

	filas, err := r.bd.QueryContext(ctx, consulta, usuarioID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	carrito := &Carrito{Items: []ItemCarrito{}}
	for filas.Next() {
		var item ItemCarrito
		if err := filas.Scan(
			&item.ID,
			&item.UsuarioID,
			&item.ProductoID,
			&item.NombreProducto,
			&item.PrecioUnitario,
			&item.Stock,
			&item.URLImagen,
			&item.Cantidad,
		); err != nil {
			return nil, err
		}
		// Sumamos sin redondear para coincidir con el cálculo del total en órdenes
		subtotal := item.PrecioUnitario * float64(item.Cantidad)
		item.Subtotal = redondearDosDecimales(subtotal)
		carrito.Items = append(carrito.Items, item)
		carrito.Total += subtotal
		carrito.CantidadItems += item.Cantidad
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}

	carrito.Total = redondearDosDecimales(carrito.Total)
	return carrito, nil
}

func (r *Repositorio) AgregarOIncrementarItem(ctx context.Context, usuarioID, productoID int64, cantidad int) error {
	return database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		var stock int
		err := tx.QueryRowContext(
			ctx,
			`SELECT stock FROM products WHERE id = ? AND active = 1`,
			productoID,
		).Scan(&stock)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: producto no encontrado", utils.ErrNoEncontrado)
		}
		if err != nil {
			return err
		}

		var itemID int64
		var cantidadActual int
		err = tx.QueryRowContext(
			ctx,
			`SELECT id, quantity FROM cart_items WHERE user_id = ? AND product_id = ?`,
			usuarioID, productoID,
		).Scan(&itemID, &cantidadActual)

		// Si no existe en el carrito, lo insertamos validando el stock disponible
		if errors.Is(err, sql.ErrNoRows) {
			if stock < cantidad {
				return fmt.Errorf("%w: stock disponible %d, solicitado %d", utils.ErrSinStock, stock, cantidad)
			}
			_, err = tx.ExecContext(
				ctx,
				`INSERT INTO cart_items (user_id, product_id, quantity) VALUES (?, ?, ?)`,
				usuarioID, productoID, cantidad,
			)
			return err
		}
		if err != nil {
			return err
		}

		// Si ya estaba en el carrito, sumamos la cantidad nueva
		nuevaCantidad := cantidadActual + cantidad
		if stock < nuevaCantidad {
			return fmt.Errorf("%w: stock disponible %d, solicitado %d", utils.ErrSinStock, stock, nuevaCantidad)
		}

		_, err = tx.ExecContext(
			ctx,
			`UPDATE cart_items SET quantity = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND user_id = ?`,
			nuevaCantidad, itemID, usuarioID,
		)
		return err
	})
}

func (r *Repositorio) ActualizarCantidadItem(ctx context.Context, usuarioID, itemID int64, cantidad int) error {
	return database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		var stock int
		var activo int
		err := tx.QueryRowContext(
			ctx,
			`SELECT p.stock, p.active
			 FROM cart_items ci
			 JOIN products p ON p.id = ci.product_id
			 WHERE ci.id = ? AND ci.user_id = ?`,
			itemID, usuarioID,
		).Scan(&stock, &activo)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: item del carrito no encontrado", utils.ErrNoEncontrado)
		}
		if err != nil {
			return err
		}
		if activo != 1 {
			return fmt.Errorf("%w: producto no encontrado", utils.ErrNoEncontrado)
		}
		if stock < cantidad {
			return fmt.Errorf("%w: stock disponible %d, solicitado %d", utils.ErrSinStock, stock, cantidad)
		}

		_, err = tx.ExecContext(
			ctx,
			`UPDATE cart_items SET quantity = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND user_id = ?`,
			cantidad, itemID, usuarioID,
		)
		return err
	})
}

func (r *Repositorio) EliminarItem(ctx context.Context, usuarioID, itemID int64) error {
	res, err := r.bd.ExecContext(ctx, `DELETE FROM cart_items WHERE id = ? AND user_id = ?`, itemID, usuarioID)
	if err != nil {
		return err
	}
	filas, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if filas == 0 {
		return fmt.Errorf("%w: item del carrito no encontrado", utils.ErrNoEncontrado)
	}
	return nil
}

func (r *Repositorio) Vaciar(ctx context.Context, usuarioID int64) error {
	_, err := r.bd.ExecContext(ctx, `DELETE FROM cart_items WHERE user_id = ?`, usuarioID)
	return err
}

func redondearDosDecimales(valor float64) float64 {
	return math.Round(valor*100) / 100
}
