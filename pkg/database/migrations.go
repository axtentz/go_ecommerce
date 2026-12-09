package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func EjecutarMigraciones(bd *sql.DB, carpeta string) error {
	entradas, err := os.ReadDir(carpeta)
	if err != nil {
		return fmt.Errorf("leer carpeta de migraciones %s: %w", carpeta, err)
	}

	var archivos []string
	for _, entrada := range entradas {
		if !entrada.IsDir() && strings.HasSuffix(entrada.Name(), ".sql") {
			archivos = append(archivos, entrada.Name())
		}
	}
	sort.Strings(archivos)

	for _, nombre := range archivos {
		ruta := filepath.Join(carpeta, nombre)
		contenido, err := os.ReadFile(ruta)
		if err != nil {
			return fmt.Errorf("leer migración %s: %w", nombre, err)
		}
		if _, err := bd.Exec(string(contenido)); err != nil {
			return fmt.Errorf("ejecutar migración %s: %w", nombre, err)
		}
	}

	return nil
}
