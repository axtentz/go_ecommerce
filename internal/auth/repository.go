package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/axtentz/go_ecommerce/pkg/database"
	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type Repositorio struct {
	bd *sql.DB
}

func NuevoRepositorio(bd *sql.DB) *Repositorio {
	return &Repositorio{bd: bd}
}

func (r *Repositorio) CrearUsuario(ctx context.Context, usuario *Usuario) error {
	activoInt := 0
	if usuario.Activo {
		activoInt = 1
	}

	res, err := r.bd.ExecContext(
		ctx,
		`INSERT INTO users (name, email, password_hash, role, active) VALUES (?, ?, ?, ?, ?)`,
		usuario.Nombre,
		usuario.Correo,
		usuario.ClaveHash,
		usuario.Rol,
		activoInt,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return fmt.Errorf("%w: el correo ya está registrado", utils.ErrConflicto)
		}
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}

	// Recargamos el registro para obtener los timestamps generados por SQLite
	creado, err := r.BuscarUsuarioPorID(ctx, id)
	if err != nil {
		return err
	}
	*usuario = *creado
	return nil
}

func (r *Repositorio) BuscarUsuarioPorCorreo(ctx context.Context, correo string) (*Usuario, error) {
	fila := r.bd.QueryRowContext(
		ctx,
		`SELECT id, name, email, password_hash, role, active, created_at, updated_at FROM users WHERE LOWER(email) = LOWER(?)`,
		correo,
	)
	return escanearUsuario(fila)
}

func (r *Repositorio) BuscarUsuarioPorID(ctx context.Context, id int64) (*Usuario, error) {
	fila := r.bd.QueryRowContext(
		ctx,
		`SELECT id, name, email, password_hash, role, active, created_at, updated_at FROM users WHERE id = ?`,
		id,
	)
	return escanearUsuario(fila)
}

func escanearUsuario(fila *sql.Row) (*Usuario, error) {
	var u Usuario
	var activoInt int
	err := fila.Scan(
		&u.ID,
		&u.Nombre,
		&u.Correo,
		&u.ClaveHash,
		&u.Rol,
		&activoInt,
		&u.CreadoEn,
		&u.ActualizadoEn,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.ErrNoEncontrado
		}
		return nil, err
	}
	u.Activo = activoInt != 0
	return &u, nil
}

func (r *Repositorio) GuardarTokenRefresco(ctx context.Context, usuarioID int64, tokenHash string, expiraEn time.Time) error {
	_, err := r.bd.ExecContext(
		ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES (?, ?, ?)`,
		usuarioID,
		tokenHash,
		expiraEn.UTC(),
	)
	return err
}

func (r *Repositorio) BuscarTokenRefresco(ctx context.Context, tokenHash string) (*TokenRefresco, error) {
	var tr TokenRefresco
	var revocadoInt int
	err := r.bd.QueryRowContext(
		ctx,
		`SELECT id, user_id, token_hash, expires_at, revoked, created_at FROM refresh_tokens WHERE token_hash = ?`,
		tokenHash,
	).Scan(
		&tr.ID,
		&tr.UsuarioID,
		&tr.TokenHash,
		&tr.ExpiraEn,
		&revocadoInt,
		&tr.CreadoEn,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.ErrNoEncontrado
		}
		return nil, err
	}
	tr.Revocado = revocadoInt != 0
	return &tr, nil
}

func (r *Repositorio) RevocarTokenRefresco(ctx context.Context, tokenHash string) error {
	res, err := r.bd.ExecContext(
		ctx,
		`UPDATE refresh_tokens SET revoked = 1 WHERE token_hash = ?`,
		tokenHash,
	)
	if err != nil {
		return err
	}
	filas, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if filas == 0 {
		return utils.ErrNoEncontrado
	}
	return nil
}

func (r *Repositorio) RevocarTokensUsuario(ctx context.Context, usuarioID int64) error {
	_, err := r.bd.ExecContext(
		ctx,
		`UPDATE refresh_tokens SET revoked = 1 WHERE user_id = ? AND revoked = 0`,
		usuarioID,
	)
	return err
}

func (r *Repositorio) RotarTokenRefresco(ctx context.Context, hashActual, nuevoHash string, usuarioID int64, expiraEn time.Time) error {
	return database.ConTransaccion(ctx, r.bd, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(
			ctx,
			`UPDATE refresh_tokens SET revoked = 1 WHERE token_hash = ? AND revoked = 0`,
			hashActual,
		)
		if err != nil {
			return err
		}
		filas, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if filas != 1 {
			return utils.ErrNoAutorizado
		}

		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES (?, ?, ?)`,
			usuarioID,
			nuevoHash,
			expiraEn.UTC(),
		)
		return err
	})
}
