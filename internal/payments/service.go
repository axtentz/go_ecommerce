package payments

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

type RepositorioPagos interface {
	ObtenerOrdenParaPago(ctx context.Context, ordenID int64) (usuarioID int64, total float64, estado string, err error)
	CrearPagoYConfirmarOrden(ctx context.Context, ordenID int64, monto float64, estado, referencia string) (*Pago, error)
	ObtenerPorID(ctx context.Context, pagoID int64) (*Pago, int64, error)
	AplicarWebhook(ctx context.Context, evento EventoWebhook) (*Pago, error)
	MarcarReembolsado(ctx context.Context, pagoID int64) (*Pago, error)
}

type Servicio struct {
	repo           RepositorioPagos
	pasarelas      map[string]PasarelaPago
	secretoWebhook string
}

func NuevoServicio(repo RepositorioPagos, secretoWebhook string, pasarelas ...PasarelaPago) *Servicio {
	mapaPasarelas := make(map[string]PasarelaPago, len(pasarelas))
	for _, p := range pasarelas {
		if p == nil {
			continue
		}
		mapaPasarelas[p.Nombre()] = p
	}
	return &Servicio{
		repo:           repo,
		pasarelas:      mapaPasarelas,
		secretoWebhook: secretoWebhook,
	}
}

func (s *Servicio) Checkout(ctx context.Context, usuarioID int64, rol string, sol SolicitudCheckout) (*Pago, error) {
	if sol.OrdenID <= 0 {
		return nil, fmt.Errorf("%w: order_id debe ser mayor a cero", utils.ErrValidacion)
	}

	metodo := strings.ToLower(strings.TrimSpace(sol.MetodoPago))
	if metodo == "" {
		metodo = "card"
	}

	pasarela, ok := s.pasarelas[metodo]
	if !ok {
		return nil, fmt.Errorf("%w: método de pago no soportado %q", utils.ErrValidacion, metodo)
	}

	duenoID, total, estado, err := s.repo.ObtenerOrdenParaPago(ctx, sol.OrdenID)
	if err != nil {
		return nil, err
	}
	if rol != "admin" && duenoID != usuarioID {
		return nil, fmt.Errorf("%w: no tienes acceso a esta orden", utils.ErrProhibido)
	}
	if estado != "pending" {
		return nil, fmt.Errorf("%w: la orden no está en estado pendiente", utils.ErrConflicto)
	}

	referencia, err := pasarela.ProcesarPago(total, "USD")
	if err != nil {
		return nil, err
	}

	return s.repo.CrearPagoYConfirmarOrden(ctx, sol.OrdenID, total, "completed", referencia)
}

func (s *Servicio) ObtenerPago(ctx context.Context, usuarioID int64, rol string, pagoID int64) (*Pago, error) {
	if pagoID <= 0 {
		return nil, fmt.Errorf("%w: id de pago inválido", utils.ErrValidacion)
	}

	pago, duenoID, err := s.repo.ObtenerPorID(ctx, pagoID)
	if err != nil {
		return nil, err
	}
	if rol != "admin" && duenoID != usuarioID {
		return nil, fmt.Errorf("%w: no tienes acceso a este pago", utils.ErrProhibido)
	}
	return pago, nil
}

func (s *Servicio) ProcesarWebhook(ctx context.Context, cuerpo []byte, firma string) (*Pago, error) {
	verificador := PasarelaTarjeta{SecretoWebhook: s.secretoWebhook}
	if !verificador.VerificarFirma(cuerpo, firma) {
		return nil, fmt.Errorf("%w: firma de webhook inválida", utils.ErrNoAutorizado)
	}

	var evento EventoWebhook
	if err := json.Unmarshal(cuerpo, &evento); err != nil {
		return nil, fmt.Errorf("%w: cuerpo de webhook inválido", utils.ErrValidacion)
	}

	evento.EventID = strings.TrimSpace(evento.EventID)
	evento.ProviderRef = strings.TrimSpace(evento.ProviderRef)
	evento.Status = strings.TrimSpace(evento.Status)

	if evento.EventID == "" {
		return nil, fmt.Errorf("%w: event_id es obligatorio", utils.ErrValidacion)
	}
	if evento.ProviderRef == "" {
		return nil, fmt.Errorf("%w: provider_ref es obligatorio", utils.ErrValidacion)
	}
	if evento.Status == "" {
		return nil, fmt.Errorf("%w: status es obligatorio", utils.ErrValidacion)
	}

	return s.repo.AplicarWebhook(ctx, evento)
}

func (s *Servicio) Reembolsar(ctx context.Context, pagoID int64) (*Pago, error) {
	if pagoID <= 0 {
		return nil, fmt.Errorf("%w: id de pago inválido", utils.ErrValidacion)
	}

	pago, _, err := s.repo.ObtenerPorID(ctx, pagoID)
	if err != nil {
		return nil, err
	}
	if pago.Estado != "completed" {
		return nil, fmt.Errorf("%w: solo se puede reembolsar un pago en estado completed", utils.ErrConflicto)
	}

	var nombrePasarela string
	switch {
	case strings.HasPrefix(pago.Referencia, "card_"):
		nombrePasarela = "card"
	case strings.HasPrefix(pago.Referencia, "bank_"):
		nombrePasarela = "transfer"
	default:
		return nil, fmt.Errorf("%w: no se pudo determinar la pasarela para la referencia %q", utils.ErrValidacion, pago.Referencia)
	}

	pasarela, ok := s.pasarelas[nombrePasarela]
	if !ok {
		return nil, fmt.Errorf("%w: pasarela %q no registrada", utils.ErrValidacion, nombrePasarela)
	}

	if err := pasarela.Reembolsar(pago.Referencia, pago.Monto); err != nil {
		return nil, err
	}

	return s.repo.MarcarReembolsado(ctx, pagoID)
}
