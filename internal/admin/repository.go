package admin

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

const umbralBajoStock = 5

type Repositorio struct {
	bd *sql.DB
}

func NuevoRepositorio(bd *sql.DB) *Repositorio {
	return &Repositorio{bd: bd}
}

func (r *Repositorio) ObtenerDashboard(ctx context.Context) (*ResumenDashboard, error) {
	var resumen ResumenDashboard

	// Consultas secuenciales para respetar la conexión única de SQLite
	if err := r.bd.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE active = 1`).Scan(&resumen.TotalUsuarios); err != nil {
		return nil, fmt.Errorf("contar usuarios: %w", err)
	}
	if err := r.bd.QueryRowContext(ctx, `SELECT COUNT(*) FROM products WHERE active = 1`).Scan(&resumen.TotalProductos); err != nil {
		return nil, fmt.Errorf("contar productos: %w", err)
	}
	if err := r.bd.QueryRowContext(ctx, `SELECT COUNT(*) FROM products WHERE active = 1 AND stock <= ?`, umbralBajoStock).Scan(&resumen.ProductosBajoStock); err != nil {
		return nil, fmt.Errorf("contar productos con bajo stock: %w", err)
	}
	if err := r.bd.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders`).Scan(&resumen.TotalOrdenes); err != nil {
		return nil, fmt.Errorf("contar órdenes: %w", err)
	}
	if err := r.bd.QueryRowContext(ctx, `SELECT COALESCE(SUM(total), 0) FROM orders WHERE status != 'cancelled'`).Scan(&resumen.IngresosTotales); err != nil {
		return nil, fmt.Errorf("sumar ingresos: %w", err)
	}

	return &resumen, nil
}

func (r *Repositorio) ListarUsuarios(ctx context.Context) ([]UsuarioResumen, error) {
	filas, err := r.bd.QueryContext(ctx, `
		SELECT id, name, email, role, active, created_at
		FROM users
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("consultar usuarios: %w", err)
	}
	defer func() { _ = filas.Close() }()

	usuarios := make([]UsuarioResumen, 0)
	for filas.Next() {
		var u UsuarioResumen
		var activoInt int
		if err := filas.Scan(&u.ID, &u.Nombre, &u.Correo, &u.Rol, &activoInt, &u.CreadoEn); err != nil {
			return nil, fmt.Errorf("leer usuario: %w", err)
		}
		u.Activo = activoInt != 0
		usuarios = append(usuarios, u)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("recorrer usuarios: %w", err)
	}
	return usuarios, nil
}

func (r *Repositorio) ActualizarRolUsuario(ctx context.Context, usuarioID int64, rol string) error {
	res, err := r.bd.ExecContext(ctx, `
		UPDATE users
		SET role = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, rol, usuarioID)
	if err != nil {
		return fmt.Errorf("actualizar rol de usuario: %w", err)
	}

	afectadas, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificar usuario actualizado: %w", err)
	}
	if afectadas == 0 {
		return fmt.Errorf("%w: usuario no encontrado", utils.ErrNoEncontrado)
	}
	return nil
}

func (r *Repositorio) DesactivarUsuario(ctx context.Context, usuarioID int64) error {
	res, err := r.bd.ExecContext(ctx, `
		UPDATE users
		SET active = 0, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, usuarioID)
	if err != nil {
		return fmt.Errorf("desactivar usuario: %w", err)
	}

	afectadas, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificar usuario desactivado: %w", err)
	}
	if afectadas == 0 {
		return fmt.Errorf("%w: usuario no encontrado", utils.ErrNoEncontrado)
	}
	return nil
}

func (r *Repositorio) ListarOrdenes(ctx context.Context) ([]OrdenResumen, error) {
	filas, err := r.bd.QueryContext(ctx, `
		SELECT o.id, o.user_id, u.email, o.status, o.total, o.shipping_address, o.created_at
		FROM orders o
		JOIN users u ON u.id = o.user_id
		ORDER BY o.id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("consultar órdenes: %w", err)
	}
	defer func() { _ = filas.Close() }()

	ordenes := make([]OrdenResumen, 0)
	for filas.Next() {
		var o OrdenResumen
		if err := filas.Scan(
			&o.ID,
			&o.UsuarioID,
			&o.CorreoUsuario,
			&o.Estado,
			&o.Total,
			&o.DireccionEnvio,
			&o.CreadoEn,
		); err != nil {
			return nil, fmt.Errorf("leer orden: %w", err)
		}
		ordenes = append(ordenes, o)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("recorrer órdenes: %w", err)
	}
	return ordenes, nil
}
