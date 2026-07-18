package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// successResponse is the standard success API response body.
type successResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// errorResponse is the standard error API response body.
type errorResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Errors  interface{} `json:"errors"`
}

// paginatedResponse is the success response with pagination metadata.
type paginatedResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Meta    pagination  `json:"meta"`
}

type pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Success sends a standard success JSON response.
func Success(c *gin.Context, httpStatus int, data interface{}) {
	c.JSON(httpStatus, successResponse{
		Success: true,
		Message: "Success",
		Data:    data,
	})
}

// Error sends a standard error JSON response.
func Error(c *gin.Context, httpStatus int, message string, errors interface{}) {
	c.JSON(httpStatus, errorResponse{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}

// Paginated sends a success JSON response with pagination metadata.
func Paginated(c *gin.Context, httpStatus int, data interface{}, total int64, page int, pageSize int) {
	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	c.JSON(httpStatus, paginatedResponse{
		Success: true,
		Message: "Success",
		Data:    data,
		Meta: pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// BadRequest is a convenience wrapper for 400 responses.
func BadRequest(c *gin.Context, message string, errors interface{}) {
	Error(c, http.StatusBadRequest, message, errors)
}

// Unauthorized is a convenience wrapper for 401 responses.
func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, message, nil)
}

// Forbidden is a convenience wrapper for 403 responses.
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, message, nil)
}

// NotFound is a convenience wrapper for 404 responses.
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message, nil)
}

// InternalError is a convenience wrapper for 500 responses.
func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, message, nil)
}
