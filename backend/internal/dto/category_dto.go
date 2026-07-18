package dto

// CreateCategoryRequest is the payload for creating a new event category.
type CreateCategoryRequest struct {
	CategoryName string `json:"category_name" binding:"required,min=2,max=100"`
}

// CategoryResponse represents a category in API responses.
type CategoryResponse struct {
	UUID         string `json:"uuid"`
	CategoryName string `json:"category_name"`
	CreatedAt    string `json:"created_at"`
}
