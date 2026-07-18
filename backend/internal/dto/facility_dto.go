package dto

// CreateFacilityRequest is the payload for creating a new facility.
type CreateFacilityRequest struct {
	FacilityName string `json:"facility_name" binding:"required,min=2,max=100"`
}

// FacilityResponse represents a facility in API responses.
type FacilityResponse struct {
	UUID         string `json:"uuid"`
	FacilityName string `json:"facility_name"`
	CreatedAt    string `json:"created_at"`
}
