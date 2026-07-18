package dto

// RefundRequest is the payload for requesting a refund.
type RefundRequest struct {
	TransactionUUID string `json:"transaction_uuid" binding:"required"`
	RefundReason    string `json:"refund_reason" binding:"required,min=10"`
}

// RefundResponse represents a refund in API responses.
type RefundResponse struct {
	UUID           string  `json:"uuid"`
	RefundReason   string  `json:"refund_reason"`
	RefundStatus   string  `json:"refund_status"`
	RefundedAmount float64 `json:"refunded_amount"`
	RequestedAt    string  `json:"requested_at,omitempty"`
	RefundedAt     string  `json:"refunded_at,omitempty"`
	CreatedAt      string  `json:"created_at"`
}
