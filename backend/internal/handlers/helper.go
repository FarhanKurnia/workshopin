package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/pkg/response"
)

// handleError maps service-layer errors to appropriate HTTP status codes.
// It inspects the error message string to determine the correct response.
func handleError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	msg := err.Error()

	switch {
	case strings.Contains(msg, "not found"):
		response.NotFound(c, msg)
	case strings.Contains(msg, "already registered"),
		strings.Contains(msg, "already has"),
		strings.Contains(msg, "already approved"),
		strings.Contains(msg, "already rejected"),
		strings.Contains(msg, "already cancelled"),
		strings.Contains(msg, "already checked in"),
		strings.Contains(msg, "already held"),
		strings.Contains(msg, "record already exists"),
		strings.Contains(msg, "email already"):
		response.BadRequest(c, msg, nil)
	case strings.Contains(msg, "invalid"),
		strings.Contains(msg, "only draft"),
		strings.Contains(msg, "only published"),
		strings.Contains(msg, "only pending"),
		strings.Contains(msg, "only processing"),
		strings.Contains(msg, "only paid"),
		strings.Contains(msg, "cannot cancel"),
		strings.Contains(msg, "cannot check in"),
		strings.Contains(msg, "cannot create"),
		strings.Contains(msg, "completed events cannot"),
		strings.Contains(msg, "sold out"),
		strings.Contains(msg, "not available"),
		strings.Contains(msg, "unknown payment status"):
		response.BadRequest(c, msg, nil)
	case strings.Contains(msg, "permission"),
		strings.Contains(msg, "not approved"),
		strings.Contains(msg, "do not have"):
		response.Forbidden(c, msg)
	case strings.Contains(msg, "unauthorized"),
		strings.Contains(msg, "expired token"),
		strings.Contains(msg, "invalid email or password"):
		response.Unauthorized(c, msg)
	default:
		response.InternalError(c, msg)
	}
}

// parseFilters extracts filter parameters from the query string.
// It skips pagination parameters (page, page_size, sort, order, search).
func parseFilters(c *gin.Context) map[string]string {
	filters := make(map[string]string)
	skipKeys := map[string]bool{
		"page":      true,
		"page_size": true,
		"sort":      true,
		"order":     true,
		"search":    true,
	}

	for key, values := range c.Request.URL.Query() {
		if skipKeys[key] {
			continue
		}
		if len(values) > 0 && values[0] != "" {
			filters[key] = values[0]
		}
	}

	return filters
}

// getAuthUserID extracts the authenticated user ID from context.
// Returns the user ID and true on success, or 0 and false if not found.
func getAuthUserID(c *gin.Context) (uint64, bool) {
	val, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "user not authenticated")
		return 0, false
	}
	uid, ok := val.(uint64)
	if !ok {
		response.Unauthorized(c, "invalid user context")
		return 0, false
	}
	return uid, true
}

// getAuthUserRole extracts the authenticated user role from context.
// Returns the role and true on success, or empty string and false if not found.
func getAuthUserRole(c *gin.Context) (string, bool) {
	val, exists := c.Get("user_role")
	if !exists {
		response.Unauthorized(c, "user not authenticated")
		return "", false
	}
	role, ok := val.(string)
	if !ok {
		response.Unauthorized(c, "invalid user context")
		return "", false
	}
	return role, true
}

// isRole checks if the authenticated user has the specified role.
func isRole(c *gin.Context, role string) bool {
	r, ok := getAuthUserRole(c)
	return ok && r == role
}

// userIDOrAbort extracts the user ID or sends 401 and returns false.
func userIDOrAbort(c *gin.Context) (uint64, bool) {
	uid, ok := getAuthUserID(c)
	if !ok {
		return 0, false
	}
	return uid, true
}

// respondOrError sends a success response with data, or handles the error.
func respondOrError(c *gin.Context, status int, data interface{}, err error) {
	if err != nil {
		handleError(c, err)
		return
	}
	response.Success(c, status, data)
}

// respondPaginatedOrError sends a paginated success response, or handles the error.
func respondPaginatedOrError(c *gin.Context, data interface{}, total int64, page int, pageSize int, err error) {
	if err != nil {
		handleError(c, err)
		return
	}
	response.Paginated(c, http.StatusOK, data, total, page, pageSize)
}

// responseBadRequest formats a Gin binding validation error into a 400 response.
func responseBadRequest(c *gin.Context, err error) {
	response.BadRequest(c, "validation error", err.Error())
}
