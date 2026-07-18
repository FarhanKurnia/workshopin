package dto

// BankResponse represents a bank in API responses.
type BankResponse struct {
	UUID     string `json:"uuid"`
	BankName string `json:"bank_name"`
	KdBank   string `json:"kd_bank"`
}
