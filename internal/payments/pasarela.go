package payments

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/axtentz/go_ecommerce/pkg/utils"
)

// PasarelaPago define el contrato polimórfico para procesar y reembolsar pagos
type PasarelaPago interface {
	Nombre() string
	ProcesarPago(monto float64, moneda string) (string, error)
	Reembolsar(referencia string, monto float64) error
}

type PasarelaTarjeta struct {
	SecretoWebhook string
}

func (p PasarelaTarjeta) Nombre() string {
	return "card"
}

func (p PasarelaTarjeta) ProcesarPago(monto float64, moneda string) (string, error) {
	return generarReferenciaPago("card_", monto)
}

func (p PasarelaTarjeta) Reembolsar(referencia string, monto float64) error {
	return validarDatosReembolso(referencia, monto)
}

// FirmarWebhook genera la firma HMAC-SHA256 en hexadecimal para el cuerpo del webhook
func (p PasarelaTarjeta) FirmarWebhook(cuerpo []byte) string {
	mac := hmac.New(sha256.New, []byte(p.SecretoWebhook))
	mac.Write(cuerpo)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerificarFirma valida de forma segura la firma HMAC-SHA256 recibida en el webhook
func (p PasarelaTarjeta) VerificarFirma(cuerpo []byte, firma string) bool {
	if p.SecretoWebhook == "" || strings.TrimSpace(firma) == "" {
		return false
	}

	limpia := strings.TrimPrefix(strings.TrimSpace(firma), "sha256=")
	firmaBytes, err := hex.DecodeString(limpia)
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, []byte(p.SecretoWebhook))
	mac.Write(cuerpo)
	esperada := mac.Sum(nil)

	return hmac.Equal(firmaBytes, esperada)
}

type PasarelaTransferencia struct{}

func (p PasarelaTransferencia) Nombre() string {
	return "transfer"
}

func (p PasarelaTransferencia) ProcesarPago(monto float64, moneda string) (string, error) {
	return generarReferenciaPago("bank_", monto)
}

func (p PasarelaTransferencia) Reembolsar(referencia string, monto float64) error {
	return validarDatosReembolso(referencia, monto)
}

func generarReferenciaPago(prefijo string, monto float64) (string, error) {
	if monto <= 0 {
		return "", fmt.Errorf("%w: el monto debe ser mayor a cero", utils.ErrValidacion)
	}
	aleatorio := make([]byte, 8)
	if _, err := rand.Read(aleatorio); err != nil {
		return "", fmt.Errorf("generar referencia de pago: %w", err)
	}
	return prefijo + hex.EncodeToString(aleatorio), nil
}

func validarDatosReembolso(referencia string, monto float64) error {
	if strings.TrimSpace(referencia) == "" {
		return fmt.Errorf("%w: la referencia del proveedor es obligatoria", utils.ErrValidacion)
	}
	if monto <= 0 {
		return fmt.Errorf("%w: el monto a reembolsar debe ser mayor a cero", utils.ErrValidacion)
	}
	return nil
}
