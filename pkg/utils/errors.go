package utils

import "errors"

var (
	ErrNoEncontrado = errors.New("no encontrado")
	ErrConflicto    = errors.New("conflicto")
	ErrNoAutorizado = errors.New("no autorizado")
	ErrProhibido    = errors.New("prohibido")
	ErrValidacion   = errors.New("error de validación")
	ErrSinStock     = errors.New("stock insuficiente")
)
