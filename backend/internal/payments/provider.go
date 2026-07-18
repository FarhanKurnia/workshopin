package payments

// PaymentProvider defines the abstraction layer for payment gateway integrations.
// All payment providers (Xendit, Midtrans, etc.) must implement this interface
// so the transaction service remains decoupled from any specific gateway.
type PaymentProvider interface {
	// CreateCharge initiates a new payment charge with the gateway and returns
	// the charge result containing payment instructions (URL, QR code, VA number, etc.).
	CreateCharge(params CreateChargeParams) (*ChargeResult, error)

	// HandleWebhook parses and validates an incoming webhook payload from the
	// payment gateway, returning a normalized result with the external reference
	// and updated status.
	HandleWebhook(payload []byte) (*WebhookResult, error)

	// CheckStatus queries the gateway for the current status of a charge
	// identified by its external reference.
	CheckStatus(externalRef string) (*ChargeResult, error)

	// CancelCharge requests the gateway to cancel or expire a pending charge.
	CancelCharge(externalRef string) error
}

// CreateChargeParams contains the parameters required to initiate a payment charge.
type CreateChargeParams struct {
	ExternalRef   string  `json:"external_ref"`
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
	CustomerEmail string  `json:"customer_email"`
	CustomerName  string  `json:"customer_name"`
	Description   string  `json:"description"`
}

// ChargeResult contains the normalized result from a charge creation or status check.
type ChargeResult struct {
	ExternalRef    string `json:"external_ref"`
	PaymentURL     string `json:"payment_url,omitempty"`
	QRCodeString   string `json:"qr_code_string,omitempty"`
	VirtualAccount string `json:"virtual_account,omitempty"`
	Status         string `json:"status"`
}

// WebhookResult contains the normalized result parsed from a gateway webhook payload.
type WebhookResult struct {
	ExternalRef string  `json:"external_ref"`
	Status      string  `json:"status"`
	Amount      float64 `json:"amount"`
}
