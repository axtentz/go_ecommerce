package orders

import "time"

type EstadoOrden string

const (
	EstadoPendiente  EstadoOrden = "pending"
	EstadoConfirmada EstadoOrden = "confirmed"
	EstadoEnviada    EstadoOrden = "shipped"
	EstadoEntregada  EstadoOrden = "delivered"
	EstadoCancelada  EstadoOrden = "cancelled"
)

// Flujo permitido entre estados de una orden
var transicionesValidas = map[EstadoOrden][]EstadoOrden{
	EstadoPendiente:  {EstadoConfirmada, EstadoCancelada},
	EstadoConfirmada: {EstadoEnviada, EstadoCancelada},
	EstadoEnviada:    {EstadoEntregada},
}

func (e EstadoOrden) EsValido() bool {
	switch e {
	case EstadoPendiente, EstadoConfirmada, EstadoEnviada, EstadoEntregada, EstadoCancelada:
		return true
	default:
		return false
	}
}

func (e EstadoOrden) PuedePasarA(siguiente EstadoOrden) bool {
	permitidos, ok := transicionesValidas[e]
	if !ok {
		return false
	}
	for _, candidato := range permitidos {
		if candidato == siguiente {
			return true
		}
	}
	return false
}

type Orden struct {
	ID             int64       `json:"id"`
	UsuarioID      int64       `json:"user_id"`
	Estado         EstadoOrden `json:"status"`
	Total          float64     `json:"total"`
	DireccionEnvio string      `json:"shipping_address"`
	Items          []ItemOrden `json:"items"`
	CreadoEn       time.Time   `json:"created_at"`
	ActualizadoEn  time.Time   `json:"updated_at"`
}

type ItemOrden struct {
	ID             int64   `json:"id"`
	OrdenID        int64   `json:"order_id"`
	ProductoID     int64   `json:"product_id"`
	NombreProducto string  `json:"product_name"`
	Cantidad       int     `json:"quantity"`
	PrecioUnitario float64 `json:"unit_price"`
}

type SolicitudCrearOrden struct {
	DireccionEnvio string `json:"shipping_address"`
}

type SolicitudActualizarEstado struct {
	Estado string `json:"status"`
}
