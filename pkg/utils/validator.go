package utils

import (
	"fmt"
	"net/mail"
	"strings"
)

func ValidarCorreo(correo string) error {
	correo = strings.TrimSpace(correo)
	if correo == "" {
		return fmt.Errorf("%w: el correo es obligatorio", ErrValidacion)
	}
	if _, err := mail.ParseAddress(correo); err != nil {
		return fmt.Errorf("%w: formato de correo inválido", ErrValidacion)
	}
	return nil
}

func ValidarPrecio(precio float64) error {
	if precio < 0 {
		return fmt.Errorf("%w: el precio no puede ser negativo", ErrValidacion)
	}
	return nil
}

func ValidarStock(stock int) error {
	if stock < 0 {
		return fmt.Errorf("%w: el stock no puede ser negativo", ErrValidacion)
	}
	return nil
}

func ValidarObligatorio(valor, campo string) error {
	if strings.TrimSpace(valor) == "" {
		return fmt.Errorf("%w: %s es obligatorio", ErrValidacion, campo)
	}
	return nil
}
