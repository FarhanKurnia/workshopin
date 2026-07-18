package dto

// RegisterParticipantRequest is the payload for registering a participant to a ticket.
type RegisterParticipantRequest struct {
	TicketUUID       string `json:"ticket_uuid" binding:"required"`
	ParticipantName  string `json:"participant_name" binding:"required,min=2,max=100"`
	ParticipantEmail string `json:"participant_email" binding:"required,email"`
	ParticipantPhone string `json:"participant_phone" binding:"required,min=8,max=20"`
}

// ParticipantResponse represents a participant in API responses.
type ParticipantResponse struct {
	UUID             string `json:"uuid"`
	ParticipantName  string `json:"participant_name"`
	ParticipantEmail string `json:"participant_email"`
	ParticipantPhone string `json:"participant_phone"`
	AttendanceStatus string `json:"attendance_status"`
	EventTitle       string `json:"event_title,omitempty"`
	TicketName       string `json:"ticket_name,omitempty"`
	CreatedAt        string `json:"created_at"`
}

// MyEventResponse represents an event the user is participating in.
type MyEventResponse struct {
	UUID             string  `json:"uuid"`
	Title            string  `json:"title"`
	Slug             string  `json:"slug"`
	Description      string  `json:"description"`
	EventType        string  `json:"event_type"`
	BannerURL        string  `json:"banner_url"`
	Location         string  `json:"location"`
	StartDate        string  `json:"start_date"`
	EndDate          string  `json:"end_date"`
	Quota            int     `json:"quota"`
	Visibility       string  `json:"visibility"`
	OrganizerName    string  `json:"organizer_name,omitempty"`
	CategoryName     string  `json:"category_name,omitempty"`
	AttendanceStatus string  `json:"attendance_status"`
	TicketName       string  `json:"ticket_name"`
	TicketPrice      float64 `json:"ticket_price"`
	RegisteredAt     string  `json:"registered_at"`
}
