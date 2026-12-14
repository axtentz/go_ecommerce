package database

import (
	"context"
	"database/sql"
)

func ConTransaccion(ctx context.Context, bd *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := bd.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
