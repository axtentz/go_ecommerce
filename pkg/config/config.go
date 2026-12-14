package config

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	RutaBD             string
	SecretoJWT         string
	Puerto             string
	CorreoAdmin        string
	ClaveAdmin         string
	EmisorJWT          string
	AudienciaJWT       string
	CarpetaMigraciones string
	CarpetaPlantillas  string
	CarpetaEstaticos   string
	SecretoWebhook     string
}

func Cargar() (*Config, error) {
	raiz := buscarRaizProyecto()

	// Si no existe .env, seguimos con los valores por defecto
	_ = godotenv.Load(filepath.Join(raiz, ".env"))

	return &Config{
		RutaBD:             resolverRuta(raiz, obtenerEnv("DB_PATH", "./data/ecommerce.db")),
		SecretoJWT:         obtenerEnv("JWT_SECRET", "dev-secret-change-me-at-least-32-chars"),
		Puerto:             obtenerEnv("PORT", "8080"),
		CorreoAdmin:        obtenerEnv("ADMIN_EMAIL", "admin@ecommerce.local"),
		ClaveAdmin:         obtenerEnv("ADMIN_PASSWORD", "admin123456"),
		EmisorJWT:          obtenerEnv("JWT_ISSUER", "go_ecommerce"),
		AudienciaJWT:       obtenerEnv("JWT_AUDIENCE", "go_ecommerce_users"),
		CarpetaMigraciones: resolverRuta(raiz, obtenerEnv("MIGRATIONS_DIR", "./migrations")),
		CarpetaPlantillas:  resolverRuta(raiz, obtenerEnv("TEMPLATES_DIR", "./web/templates")),
		CarpetaEstaticos:   resolverRuta(raiz, obtenerEnv("STATIC_DIR", "./web/static")),
		SecretoWebhook:     obtenerEnv("WEBHOOK_SECRET", "dev-webhook-secret"),
	}, nil
}

// buscarRaizProyecto sube carpetas hasta encontrar go.mod para que las rutas funcionen aunque se ejecute desde cmd/server
func buscarRaizProyecto() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		padre := filepath.Dir(dir)
		if padre == dir {
			return "."
		}
		dir = padre
	}
}

func resolverRuta(raiz, ruta string) string {
	if ruta == ":memory:" || strings.HasPrefix(ruta, "file:") || filepath.IsAbs(ruta) {
		return ruta
	}
	return filepath.Join(raiz, ruta)
}

func obtenerEnv(clave, defecto string) string {
	if valor := os.Getenv(clave); valor != "" {
		return valor
	}
	return defecto
}
