package utils

import (
	"errors"
	"testing"
	"time"
)

func TestEncriptarYVerificarClave(t *testing.T) {
	hash, err := EncriptarClave("claveSegura123")
	if err != nil {
		t.Fatalf("error encriptando clave: %v", err)
	}
	if err := VerificarClave(hash, "claveSegura123"); err != nil {
		t.Fatalf("la clave válida debería coincidir: %v", err)
	}
	if err := VerificarClave(hash, "otraClave"); err == nil {
		t.Fatalf("la clave incorrecta no debería coincidir")
	}
}

func TestGenerarYValidarTokenAcceso(t *testing.T) {
	secreto := "secreto-de-prueba-con-32-caracteres-minimo"
	emisor := "go_ecommerce"
	audiencia := "go_ecommerce_users"

	token, err := GenerarTokenAcceso(7, "axel@uide.edu", "admin", secreto, emisor, audiencia, time.Minute)
	if err != nil {
		t.Fatalf("error generando token: %v", err)
	}

	datos, err := ValidarTokenAcceso(token, secreto, emisor, audiencia)
	if err != nil {
		t.Fatalf("error validando token: %v", err)
	}
	if datos.UsuarioID != 7 || datos.Correo != "axel@uide.edu" || datos.Rol != "admin" {
		t.Fatalf("datos inesperados en token: %+v", datos)
	}

	if _, err := ValidarTokenAcceso(token, "otro-secreto", emisor, audiencia); err == nil {
		t.Fatalf("debería fallar con secreto distinto")
	}
}

func TestTokenRefresco(t *testing.T) {
	plano, hash, err := GenerarTokenRefresco()
	if err != nil {
		t.Fatalf("error generando refresh token: %v", err)
	}
	if plano == "" || hash == "" || plano == hash {
		t.Fatalf("refresh token inválido")
	}
	if HashearToken(plano) != hash {
		t.Fatalf("el hash no coincide")
	}
}

func TestValidadores(t *testing.T) {
	if err := ValidarCorreo("usuario@dominio.com"); err != nil {
		t.Fatalf("correo válido falló: %v", err)
	}
	if err := ValidarCorreo("invalido"); !errors.Is(err, ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion para correo inválido")
	}
	if err := ValidarPrecio(-1); !errors.Is(err, ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion para precio negativo")
	}
	if err := ValidarStock(-5); !errors.Is(err, ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion para stock negativo")
	}
	if err := ValidarObligatorio("  ", "nombre"); !errors.Is(err, ErrValidacion) {
		t.Fatalf("se esperaba ErrValidacion para campo vacío")
	}
}
