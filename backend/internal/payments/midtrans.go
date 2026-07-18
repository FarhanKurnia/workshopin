package payments

import (
	"fmt"

	"github.com/workshopin/backend/internal/constants"
)

// MidtransProvider implements the PaymentProvider interface for Midtrans.
type MidtransProvider struct {
	serverKey      string
	webhookSecret  string
}

// NewMidtransProvider creates a new MidtransProvider instance.
func NewMidtransProvider(serverKey, webhookSecret string) *MidtransProvider {
	return &MidtransProvider{
		serverKey:     serverKey,
		webhookSecret: webhookSecret,
	}
}

// CreateCharge creates a transaction via the Midtrans API.
// When server key is empty (local dev), returns a simulated charge result.
func (p *MidtransProvider) CreateCharge(params CreateChargeParams) (*ChargeResult, error) {
	if p.serverKey == "" {
		return p.simulateCharge(params)
	}
	// TODO: Integrate with Midtrans Snap or Core API when keys are configured.
	return p.simulateCharge(params)
}

func (p *MidtransProvider) simulateCharge(params CreateChargeParams) (*ChargeResult, error) {
	result := &ChargeResult{
		ExternalRef: params.ExternalRef,
		Status:      constants.PaymentPending,
	}

	switch params.PaymentMethod {
	case constants.PaymentQRIS:
		result.QRCodeString = fmt.Sprintf("QRIS-MT-%s", params.ExternalRef)
	case constants.PaymentVA:
		result.VirtualAccount = fmt.Sprintf("7001%010d", hashTo10Digits(params.ExternalRef))
	case constants.PaymentEWallet:
		result.PaymentURL = fmt.Sprintf("https://ewallet.simulate.local/midtrans/pay/%s", params.ExternalRef)
	case constants.PaymentCreditCard:
		result.PaymentURL = fmt.Sprintf("https://cc.simulate.local/midtrans/pay/%s", params.ExternalRef)
	default:
		return nil, fmt.Errorf("unsupported payment method: %s", params.PaymentMethod)
	}

	return result, nil
}

// HandleWebhook parses and validates an incoming Midtrans webhook notification.
func (p *MidtransProvider) HandleWebhook(payload []byte) (*WebhookResult, error) {
	return nil, fmt.Errorf("midtrans HandleWebhook not implemented")
}

// CheckStatus queries the Midtrans API for the current transaction status.
func (p *MidtransProvider) CheckStatus(externalRef string) (*ChargeResult, error) {
	return nil, fmt.Errorf("midtrans CheckStatus not implemented: ref=%s", externalRef)
}

// CancelCharge requests Midtrans to cancel or expire a pending transaction.
func (p *MidtransProvider) CancelCharge(externalRef string) error {
	return fmt.Errorf("midtrans CancelCharge not implemented: ref=%s", externalRef)
}
