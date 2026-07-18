package dto

// SettlementResponse represents a settlement in API responses.
type SettlementResponse struct {
	UUID             string  `json:"uuid"`
	Amount           float64 `json:"amount"`
	SettlementStatus string  `json:"settlement_status"`
	RequestedAt      string  `json:"requested_at,omitempty"`
	SettledAt        string  `json:"settled_at,omitempty"`
	OrganizerName    string  `json:"organizer_name,omitempty"`
	CreatedAt        string  `json:"created_at"`
}

// SettlementItemResponse represents an individual item within a settlement.
type SettlementItemResponse struct {
	UUID            string  `json:"uuid"`
	Amount          float64 `json:"amount"`
	TransactionUUID string  `json:"transaction_uuid,omitempty"`
}
