package dto

// CreateEventRequest is the payload for creating a new event.
type CreateEventRequest struct {
	CategoryUUID  string   `json:"category_uuid" form:"category_uuid" binding:"required"`
	Title         string   `json:"title" form:"title" binding:"required,min=3,max=200"`
	Description   string   `json:"description" form:"description" binding:"required,min=10"`
	EventType     string   `json:"event_type" form:"event_type" binding:"required,oneof=online offline hybrid"`
	BannerURL     string   `json:"banner_url" form:"banner_url" binding:"omitempty,url"`
	Location      string   `json:"location" form:"location" binding:"required_if=EventType offline"`
	StartDate     string   `json:"start_date" form:"start_date" binding:"required"`
	EndDate       string   `json:"end_date" form:"end_date" binding:"required"`
	Quota         int      `json:"quota" form:"quota" binding:"required,min=1"`
	FacilityUUIDs []string `json:"facility_uuids" form:"facility_uuids" binding:"omitempty"`
}

// UpdateEventRequest is the payload for updating event fields.
type UpdateEventRequest struct {
	CategoryUUID  string   `json:"category_uuid" binding:"omitempty"`
	Title         string   `json:"title" binding:"omitempty,min=3,max=200"`
	Description   string   `json:"description" binding:"omitempty,min=10"`
	EventType     string   `json:"event_type" binding:"omitempty,oneof=online offline hybrid"`
	BannerURL     string   `json:"banner_url" binding:"omitempty,url"`
	Location      string   `json:"location" binding:"omitempty"`
	StartDate     string   `json:"start_date" binding:"omitempty"`
	EndDate       string   `json:"end_date" binding:"omitempty"`
	Quota         *int     `json:"quota" binding:"omitempty,min=1"`
	Visibility    string   `json:"visibility" binding:"omitempty,oneof=draft published cancelled completed"`
	FacilityUUIDs []string `json:"facility_uuids" binding:"omitempty"`
}

// EventResponse represents an event in API responses.
type EventResponse struct {
	UUID        string            `json:"uuid"`
	Title       string            `json:"title"`
	Slug        string            `json:"slug"`
	Description string            `json:"description"`
	EventType   string            `json:"event_type"`
	BannerURL   string            `json:"banner_url,omitempty"`
	Location    string            `json:"location,omitempty"`
	StartDate   string            `json:"start_date"`
	EndDate     string            `json:"end_date"`
	Quota       int               `json:"quota"`
	Visibility  string            `json:"visibility"`
	Category    string            `json:"category_name,omitempty"`
	Organizer   string            `json:"organizer_name,omitempty"`
	Facilities  []string          `json:"facilities,omitempty"`
	Tickets     []EventTicketResponse `json:"tickets,omitempty"`
	CreatedAt   string            `json:"created_at"`
}

// EventTicketResponse represents a ticket in an event response.
type EventTicketResponse struct {
	UUID         string  `json:"uuid"`
	Name         string  `json:"name"`
	Description  string  `json:"description,omitempty"`
	Price        float64 `json:"price"`
	Quantity     int     `json:"quantity"`
	SoldQuantity int     `json:"sold_quantity"`
	SalesStart   string  `json:"sales_start"`
	SalesEnd     string  `json:"sales_end"`
}
