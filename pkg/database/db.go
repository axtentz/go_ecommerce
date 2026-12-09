package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

func Abrir(rutaBD string) (*sql.DB, error) {
	if rutaBD != ":memory:" && !strings.HasPrefix(rutaBD, "file:") {
		carpeta := filepath.Dir(rutaBD)
		if carpeta != "" && carpeta != "." {
			if err := os.MkdirAll(carpeta, 0755); err != nil {
				return nil, err
			}
		}
	}

	bd, err := sql.Open("sqlite", rutaBD)
	if err != nil {
		return nil, err
	}

	// SQLite evita bloqueos de escritura usando una sola conexión abierta
	bd.SetMaxOpenConns(1)

	if _, err := bd.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL; PRAGMA busy_timeout = 5000;`); err != nil {
		_ = bd.Close()
		return nil, err
	}

	if err := bd.Ping(); err != nil {
		_ = bd.Close()
		return nil, err
	}

	return bd, nil
}
