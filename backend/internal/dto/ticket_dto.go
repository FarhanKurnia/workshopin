package dto

// CreateTicketRequest is the payload for creating a ticket tier.
type CreateTicketRequest struct {
	Name        string  `json:"name" binding:"required,min=2,max=100"`
	Description string  `json:"description" binding:"omitempty"`
	Price       float64 `json:"price" binding:"gte=0"`
	Quantity    int     `json:"quantity" binding:"required,min=1"`
	SalesStart  string  `json:"sales_start" binding:"required"`
	SalesEnd    string  `json:"sales_end" binding:"required"`
}

// UpdateTicketRequest is the payload for updating ticket fields.
type UpdateTicketRequest struct {
	Name        string   `json:"name" binding:"omitempty,min=2,max=100"`
	Description string   `json:"description" binding:"omitempty"`
	Price       *float64 `json:"price" binding:"omitempty,min=0"`
	Quantity    *int     `json:"quantity" binding:"omitempty,min=1"`
	SalesStart  string   `json:"sales_start" binding:"omitempty"`
	SalesEnd    string   `json:"sales_end" binding:"omitempty"`
}

// TicketResponse represents a ticket in API responses.
type TicketResponse struct {
	UUID         string  `json:"uuid"`
	Name         string  `json:"name"`
	Description  string  `json:"description,omitempty"`
	Price        float64 `json:"price"`
	Quantity     int     `json:"quantity"`
	SoldQuantity int     `json:"sold_quantity"`
	SalesStart   string  `json:"sales_start"`
	SalesEnd     string  `json:"sales_end"`
}
