package dto

// CreateTransactionRequest is the payload for initiating a payment transaction.
type CreateTransactionRequest struct {
	ParticipantUUID string `json:"participant_uuid" binding:"required"`
	PaymentMethod   string `json:"payment_method" binding:"required,oneof=qris va ewallet credit_card"`
}

// TransactionResponse represents a transaction in API responses.
type TransactionResponse struct {
	UUID              string  `json:"uuid"`
	PaymentMethod     string  `json:"payment_method"`
	PaymentGateway    string  `json:"payment_gateway"`
	ExternalReference string  `json:"external_reference,omitempty"`
	GrossAmount       float64 `json:"gross_amount"`
	PlatformFee       float64 `json:"platform_fee"`
	OrganizerAmount   float64 `json:"organizer_amount"`
	PaymentStatus     string  `json:"payment_status"`
	PaymentURL        string  `json:"payment_url,omitempty"`
	QRCodeString      string  `json:"qr_code_string,omitempty"`
	VirtualAccount    string  `json:"virtual_account,omitempty"`
	PaidAt            string  `json:"paid_at,omitempty"`
	CreatedAt         string  `json:"created_at"`
}
