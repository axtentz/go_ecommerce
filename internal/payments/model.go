package payments

import "time"

type Pago struct {
	ID            int64     `json:"id"`
	OrdenID       int64     `json:"order_id"`
	Monto         float64   `json:"amount"`
	Estado        string    `json:"status"`
	Referencia    string    `json:"provider_ref"`
	EventoID      string    `json:"event_id"`
	CreadoEn      time.Time `json:"created_at"`
	ActualizadoEn time.Time `json:"updated_at"`
}

type SolicitudCheckout struct {
	OrdenID    int64  `json:"order_id"`
	MetodoPago string `json:"payment_method"`
}

type EventoWebhook struct {
	EventID     string `json:"event_id"`
	ProviderRef string `json:"provider_ref"`
	Status      string `json:"status"`
}
