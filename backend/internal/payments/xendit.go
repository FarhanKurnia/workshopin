package payments

import (
	"fmt"

	"github.com/workshopin/backend/internal/constants"
)

// XenditProvider implements the PaymentProvider interface for Xendit.
type XenditProvider struct {
	apiKey        string
	webhookSecret string
}

// NewXenditProvider creates a new XenditProvider instance.
func NewXenditProvider(apiKey, webhookSecret string) *XenditProvider {
	return &XenditProvider{
		apiKey:        apiKey,
		webhookSecret: webhookSecret,
	}
}

// CreateCharge creates a charge via the Xendit API.
// When API key is empty (local dev), returns a simulated charge result.
func (p *XenditProvider) CreateCharge(params CreateChargeParams) (*ChargeResult, error) {
	if p.apiKey == "" {
		return p.simulateCharge(params)
	}
	// TODO: Integrate with Xendit invoice API when keys are configured.
	return p.simulateCharge(params)
}

func (p *XenditProvider) simulateCharge(params CreateChargeParams) (*ChargeResult, error) {
	result := &ChargeResult{
		ExternalRef: params.ExternalRef,
		Status:      constants.PaymentPending,
	}

	switch params.PaymentMethod {
	case constants.PaymentQRIS:
		result.QRCodeString = fmt.Sprintf("QRIS-%s", params.ExternalRef)
	case constants.PaymentVA:
		result.VirtualAccount = fmt.Sprintf("8860%010d", hashTo10Digits(params.ExternalRef))
	case constants.PaymentEWallet:
		result.PaymentURL = fmt.Sprintf("https://ewallet.simulate.local/pay/%s", params.ExternalRef)
	case constants.PaymentCreditCard:
		result.PaymentURL = fmt.Sprintf("https://cc.simulate.local/pay/%s", params.ExternalRef)
	default:
		return nil, fmt.Errorf("unsupported payment method: %s", params.PaymentMethod)
	}

	return result, nil
}

// HandleWebhook parses and validates an incoming Xendit webhook callback.
func (p *XenditProvider) HandleWebhook(payload []byte) (*WebhookResult, error) {
	return nil, fmt.Errorf("xendit HandleWebhook not implemented")
}

// CheckStatus queries the Xendit API for the current charge status.
func (p *XenditProvider) CheckStatus(externalRef string) (*ChargeResult, error) {
	return nil, fmt.Errorf("xendit CheckStatus not implemented: ref=%s", externalRef)
}

// CancelCharge requests Xendit to expire or cancel a pending charge.
func (p *XenditProvider) CancelCharge(externalRef string) error {
	return fmt.Errorf("xendit CancelCharge not implemented: ref=%s", externalRef)
}
