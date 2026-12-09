package products

import "time"

type Categoria struct {
	ID          int64     `json:"id"`
	Nombre      string    `json:"name"`
	Descripcion string    `json:"description"`
	CreadoEn    time.Time `json:"created_at"`
}

type Producto struct {
	ID              int64     `json:"id"`
	CategoriaID     int64     `json:"category_id"`
	NombreCategoria string    `json:"category_name,omitempty"`
	Nombre          string    `json:"name"`
	Descripcion     string    `json:"description"`
	Precio          float64   `json:"price"`
	Stock           int       `json:"stock"`
	ImagenURL       string    `json:"image_url"`
	Activo          bool      `json:"active"`
	CreadoEn        time.Time `json:"created_at"`
	ActualizadoEn   time.Time `json:"updated_at"`
}

type FiltroProducto struct {
	Buscar      string
	CategoriaID int64
	Pagina      int
	Limite      int
}

type PaginaProductos struct {
	Items  []Producto `json:"items"`
	Total  int        `json:"total"`
	Pagina int        `json:"page"`
	Limite int        `json:"limit"`
}

type SolicitudCrearCategoria struct {
	Nombre      string `json:"name"`
	Descripcion string `json:"description"`
}

type SolicitudCrearProducto struct {
	CategoriaID int64   `json:"category_id"`
	Nombre      string  `json:"name"`
	Descripcion string  `json:"description"`
	Precio      float64 `json:"price"`
	Stock       int     `json:"stock"`
	ImagenURL   string  `json:"image_url"`
}

type SolicitudActualizarProducto struct {
	CategoriaID int64   `json:"category_id"`
	Nombre      string  `json:"name"`
	Descripcion string  `json:"description"`
	Precio      float64 `json:"price"`
	Stock       int     `json:"stock"`
	ImagenURL   string  `json:"image_url"`
}
