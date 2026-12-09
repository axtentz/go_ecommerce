package cart

type ItemCarrito struct {
	ID             int64   `json:"id"`
	UsuarioID      int64   `json:"user_id"`
	ProductoID     int64   `json:"product_id"`
	NombreProducto string  `json:"product_name"`
	PrecioUnitario float64 `json:"unit_price"`
	Stock          int     `json:"stock"`
	URLImagen      string  `json:"image_url"`
	Cantidad       int     `json:"quantity"`
	Subtotal       float64 `json:"subtotal"`
}

type Carrito struct {
	Items         []ItemCarrito `json:"items"`
	Total         float64       `json:"total"`
	CantidadItems int           `json:"item_count"`
}

type SolicitudAgregarItem struct {
	ProductoID int64 `json:"product_id"`
	Cantidad   int   `json:"quantity"`
}

type SolicitudActualizarItem struct {
	Cantidad int `json:"quantity"`
}
