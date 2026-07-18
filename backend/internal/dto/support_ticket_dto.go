package dto

// CreateSupportTicketRequest is the payload for creating a support ticket.
type CreateSupportTicketRequest struct {
	Category string `json:"category" binding:"required,oneof=platform_issue payment_issue organizer_issue"`
	Subject  string `json:"subject" binding:"required,min=3,max=200"`
	Message  string `json:"message" binding:"required,min=10"`
}

// UpdateSupportTicketRequest is the payload for updating a support ticket's status.
type UpdateSupportTicketRequest struct {
	Status string `json:"status" binding:"required,oneof=open in_progress resolved closed"`
}

// SupportTicketResponse represents a support ticket in API responses.
type SupportTicketResponse struct {
	UUID      string `json:"uuid"`
	Category  string `json:"category"`
	Subject   string `json:"subject"`
	Message   string `json:"message"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
