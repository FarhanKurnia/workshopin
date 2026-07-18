package dto

// UserResponse represents a user in API responses. Exposes UUID, never internal ID.
type UserResponse struct {
	UUID            string  `json:"uuid"`
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	Role            string  `json:"role"`
	EmailVerifiedAt *string `json:"email_verified_at,omitempty"`
	CreatedAt       string  `json:"created_at"`
}

// UserUpdateRequest is the payload for updating user profile fields.
type UserUpdateRequest struct {
	Name string `json:"name" binding:"omitempty,min=2,max=100"`
}
