package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
)

// UserHandler handles HTTP requests for user profile operations.
type UserHandler struct {
	userService services.UserService
}

// NewUserHandler creates a new UserHandler instance.
func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetProfile godoc
// @Summary Get authenticated user profile
// @Description Returns the authenticated user's profile information.
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/users/me [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	result, err := h.userService.GetProfile(userID)
	respondOrError(c, http.StatusOK, result, err)
}

// UpdateProfile godoc
// @Summary Update authenticated user profile
// @Description Update the authenticated user's profile fields such as name.
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.UserUpdateRequest true "Update profile request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/users/me [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	var req dto.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.userService.UpdateProfile(userID, req)
	respondOrError(c, http.StatusOK, result, err)
}
