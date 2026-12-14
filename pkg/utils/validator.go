package utils

import (
	"fmt"
	"math"
	"net/mail"
	"strings"
)

func ValidarCorreo(correo string) error {
	correo = strings.TrimSpace(correo)
	if correo == "" {
		return fmt.Errorf("%w: el correo es obligatorio", ErrValidacion)
	}
	addr, err := mail.ParseAddress(correo)
	if err != nil || addr.Address != correo {
		return fmt.Errorf("%w: formato de correo inválido", ErrValidacion)
	}
	return nil
}

func ValidarPrecio(precio float64) error {
	if math.IsNaN(precio) || math.IsInf(precio, 0) || precio < 0 {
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
