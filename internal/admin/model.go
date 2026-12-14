package admin

import "time"

// ResumenDashboard agrupa las métricas principales del panel administrativo.
type ResumenDashboard struct {
	TotalUsuarios      int     `json:"total_users"`
	TotalProductos     int     `json:"total_products"`
	TotalOrdenes       int     `json:"total_orders"`
	IngresosTotales    float64 `json:"total_revenue"`
	ProductosBajoStock int     `json:"low_stock_products"`
}

// UsuarioResumen representa los datos visibles de un usuario para administración.
type UsuarioResumen struct {
	ID       int64     `json:"id"`
	Nombre   string    `json:"name"`
	Correo   string    `json:"email"`
	Rol      string    `json:"role"`
	Activo   bool      `json:"active"`
	CreadoEn time.Time `json:"created_at"`
}

// OrdenResumen representa una orden junto al correo del comprador.
type OrdenResumen struct {
	ID             int64     `json:"id"`
	UsuarioID      int64     `json:"user_id"`
	CorreoUsuario  string    `json:"user_email"`
	Estado         string    `json:"status"`
	Total          float64   `json:"total"`
	DireccionEnvio string    `json:"shipping_address"`
	CreadoEn       time.Time `json:"created_at"`
}

// SolicitudRol recibe el nuevo rol asignado a un usuario.
type SolicitudRol struct {
	Rol string `json:"role"`
}
