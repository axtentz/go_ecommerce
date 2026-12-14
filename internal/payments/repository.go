package payments

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/axtentz/go_ecommerce/pkg/database"
	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type Repositorio struct {
	bd *sql.DB
}

func NuevoRepositorio(bd *sql.DB) *Repositorio {
	return &Repositorio{bd: bd}
}

func (r *Repositorio) ObtenerOrdenParaPago(ctx context.Context, ordenID int64) (usuarioID int64, total float64, estado string, err error) {
	err = r.bd.QueryRowContext(ctx, `
		SELECT user_id, total, status
		FROM orders
		WHERE id = ?
	`, ordenID).Scan(&usuarioID, &total, &estado)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, "", fmt.Errorf("%w: orden no encontrada", utils.ErrNoEncontrado)
		}
		return 0, 0, "", fmt.Errorf("consultar orden para pago: %w", err)
	}
	return usuarioID, total, estado, nil
}

func (r *Repositorio) CrearPagoYConfirmarOrden(ctx context.Context, ordenID int64, monto float64, estado, referencia string) (*Pago, error) {
	var creado *Pago

	err := database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		resOrden, err := tx.ExecContext(ctx, `
			UPDATE orders
			SET status = 'confirmed', updated_at = CURRENT_TIMESTAMP
			WHERE id = ? AND status = 'pending'
		`, ordenID)
		if err != nil {
			return fmt.Errorf("confirmar orden: %w", err)
		}
		afectadas, err := resOrden.RowsAffected()
		if err != nil {
			return fmt.Errorf("verificar orden confirmada: %w", err)
		}
		if afectadas == 0 {
			var existe int
			err := tx.QueryRowContext(ctx, `SELECT 1 FROM orders WHERE id = ?`, ordenID).Scan(&existe)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: orden no encontrada", utils.ErrNoEncontrado)
			}
			if err != nil {
				return fmt.Errorf("verificar existencia de orden: %w", err)
			}
			return fmt.Errorf("%w: la orden no está en estado pendiente", utils.ErrConflicto)
		}

		resPago, err := tx.ExecContext(ctx, `
			INSERT INTO payments (order_id, amount, status, provider_ref)
			VALUES (?, ?, ?, ?)
		`, ordenID, monto, estado, referencia)
		if err != nil {
			return fmt.Errorf("insertar pago: %w", err)
		}

		pagoID, err := resPago.LastInsertId()
		if err != nil {
			return fmt.Errorf("obtener id de pago: %w", err)
		}

		pago, err := consultarPagoEnTx(ctx, tx, pagoID)
		if err != nil {
			return err
		}
		creado = pago
		return nil
	})
	if err != nil {
		return nil, err
	}

	return creado, nil
}

func (r *Repositorio) ObtenerPorID(ctx context.Context, pagoID int64) (*Pago, int64, error) {
	var pago Pago
	var eventID sql.NullString
	var usuarioID int64

	err := r.bd.QueryRowContext(ctx, `
		SELECT p.id, p.order_id, p.amount, p.status, p.provider_ref, p.event_id, p.created_at, p.updated_at, o.user_id
		FROM payments p
		JOIN orders o ON o.id = p.order_id
		WHERE p.id = ?
	`, pagoID).Scan(
		&pago.ID,
		&pago.OrdenID,
		&pago.Monto,
		&pago.Estado,
		&pago.Referencia,
		&eventID,
		&pago.CreadoEn,
		&pago.ActualizadoEn,
		&usuarioID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, fmt.Errorf("%w: pago no encontrado", utils.ErrNoEncontrado)
		}
		return nil, 0, fmt.Errorf("consultar pago: %w", err)
	}
	pago.EventoID = eventID.String

	return &pago, usuarioID, nil
}

func (r *Repositorio) AplicarWebhook(ctx context.Context, evento EventoWebhook) (*Pago, error) {
	var resultado *Pago

	err := database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		var existente Pago
		var eventID sql.NullString
		err := tx.QueryRowContext(ctx, `
			SELECT id, order_id, amount, status, provider_ref, event_id, created_at, updated_at
			FROM payments
			WHERE event_id = ?
		`, evento.EventID).Scan(
			&existente.ID,
			&existente.OrdenID,
			&existente.Monto,
			&existente.Estado,
			&existente.Referencia,
			&eventID,
			&existente.CreadoEn,
			&existente.ActualizadoEn,
		)
		if err == nil {
			existente.EventoID = eventID.String
			resultado = &existente
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("verificar idempotencia de webhook: %w", err)
		}

		res, err := tx.ExecContext(ctx, `
			UPDATE payments
			SET status = ?, event_id = ?, updated_at = CURRENT_TIMESTAMP
			WHERE provider_ref = ?
		`, evento.Status, evento.EventID, evento.ProviderRef)
		if err != nil {
			return fmt.Errorf("actualizar pago por webhook: %w", err)
		}

		afectadas, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("verificar pago actualizado por webhook: %w", err)
		}
		if afectadas == 0 {
			return fmt.Errorf("%w: pago no encontrado para la referencia %q", utils.ErrNoEncontrado, evento.ProviderRef)
		}

		var actualizado Pago
		var nuevoEventID sql.NullString
		err = tx.QueryRowContext(ctx, `
			SELECT id, order_id, amount, status, provider_ref, event_id, created_at, updated_at
			FROM payments
			WHERE event_id = ?
		`, evento.EventID).Scan(
			&actualizado.ID,
			&actualizado.OrdenID,
			&actualizado.Monto,
			&actualizado.Estado,
			&actualizado.Referencia,
			&nuevoEventID,
			&actualizado.CreadoEn,
			&actualizado.ActualizadoEn,
		)
		if err != nil {
			return fmt.Errorf("cargar pago actualizado por webhook: %w", err)
		}
		actualizado.EventoID = nuevoEventID.String
		resultado = &actualizado
		return nil
	})
	if err != nil {
		return nil, err
	}

	return resultado, nil
}

func (r *Repositorio) MarcarReembolsado(ctx context.Context, pagoID int64) (*Pago, error) {
	var reembolsado *Pago

	err := database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		pago, err := consultarPagoEnTx(ctx, tx, pagoID)
		if err != nil {
			return err
		}
		if pago.Estado != "completed" {
			return fmt.Errorf("%w: solo se puede reembolsar un pago en estado completed", utils.ErrConflicto)
		}

		res, err := tx.ExecContext(ctx, `
			UPDATE payments
			SET status = 'refunded', updated_at = CURRENT_TIMESTAMP
			WHERE id = ? AND status = 'completed'
		`, pagoID)
		if err != nil {
			return fmt.Errorf("marcar pago reembolsado: %w", err)
		}
		afectadas, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("verificar pago reembolsado: %w", err)
		}
		if afectadas == 0 {
			return fmt.Errorf("%w: el pago ya cambió de estado", utils.ErrConflicto)
		}

		var estadoOrden string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM orders WHERE id = ?`, pago.OrdenID).Scan(&estadoOrden); err != nil {
			return fmt.Errorf("consultar estado de orden para reembolso: %w", err)
		}

		if estadoOrden != "cancelled" {
			if _, err := tx.ExecContext(ctx, `
				UPDATE orders
				SET status = 'cancelled', updated_at = CURRENT_TIMESTAMP
				WHERE id = ?
			`, pago.OrdenID); err != nil {
				return fmt.Errorf("cancelar orden por reembolso: %w", err)
			}

			filas, err := tx.QueryContext(ctx, `
				SELECT product_id, quantity
				FROM order_items
				WHERE order_id = ?
			`, pago.OrdenID)
			if err != nil {
				return fmt.Errorf("consultar items de orden para restaurar stock: %w", err)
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
					return fmt.Errorf("leer item para restaurar stock: %w", err)
				}
				ajustes = append(ajustes, item)
			}
			if err := filas.Err(); err != nil {
				_ = filas.Close()
				return fmt.Errorf("recorrer items para restaurar stock: %w", err)
			}
			// Cerramos filas antes de ejecutar UPDATE para liberar la única conexión de SQLite
			_ = filas.Close()

			for _, item := range ajustes {
				if _, err := tx.ExecContext(ctx, `
					UPDATE products
					SET stock = stock + ?, updated_at = CURRENT_TIMESTAMP
					WHERE id = ?
				`, item.cantidad, item.productoID); err != nil {
					return fmt.Errorf("restaurar stock de producto: %w", err)
				}
			}
		}

		actualizado, err := consultarPagoEnTx(ctx, tx, pagoID)
		if err != nil {
			return err
		}
		reembolsado = actualizado
		return nil
	})
	if err != nil {
		return nil, err
	}

	return reembolsado, nil
}

func consultarPagoEnTx(ctx context.Context, tx *sql.Tx, pagoID int64) (*Pago, error) {
	var pago Pago
	var eventID sql.NullString

	err := tx.QueryRowContext(ctx, `
		SELECT id, order_id, amount, status, provider_ref, event_id, created_at, updated_at
		FROM payments
		WHERE id = ?
	`, pagoID).Scan(
		&pago.ID,
		&pago.OrdenID,
		&pago.Monto,
		&pago.Estado,
		&pago.Referencia,
		&eventID,
		&pago.CreadoEn,
		&pago.ActualizadoEn,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: pago no encontrado", utils.ErrNoEncontrado)
		}
		return nil, fmt.Errorf("consultar pago en transacción: %w", err)
	}
	pago.EventoID = eventID.String
	return &pago, nil
}
