package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// OrganizerHandler handles HTTP requests for organizer operations.
type OrganizerHandler struct {
	organizerService services.OrganizerService
}

// NewOrganizerHandler creates a new OrganizerHandler instance.
func NewOrganizerHandler(organizerService services.OrganizerService) *OrganizerHandler {
	return &OrganizerHandler{
		organizerService: organizerService,
	}
}

// Onboard godoc
// @Summary Onboard a new organizer
// @Description Create a new organizer profile with pending verification status. Authenticated users can submit onboarding details including bank account info.
// @Tags Organizers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.OrganizerOnboardingRequest true "Organizer onboarding request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/organizers [post]
func (h *OrganizerHandler) Onboard(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	var req dto.OrganizerOnboardingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.organizerService.Onboard(userID, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, result)
}

// GetByUUID godoc
// @Summary Get organizer by UUID
// @Description Returns an organizer's public profile by UUID.
// @Tags Organizers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Organizer UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/organizers/{uuid} [get]
func (h *OrganizerHandler) GetByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing organizer uuid", nil)
		return
	}

	result, err := h.organizerService.GetByUUID(uuid)
	respondOrError(c, http.StatusOK, result, err)
}

// GetMyOrganizer godoc
// @Summary Get authenticated user's organizer profile
// @Description Returns the authenticated user's own organizer profile.
// @Tags Organizers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/organizers/me [get]
func (h *OrganizerHandler) GetMyOrganizer(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	result, err := h.organizerService.GetByUserID(userID)
	respondOrError(c, http.StatusOK, result, err)
}

// Update godoc
// @Summary Update organizer profile
// @Description Update the authenticated organizer's profile fields such as organization name, description, and social links.
// @Tags Organizers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Organizer UUID"
// @Param body body dto.OrganizerUpdateRequest true "Update organizer request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/organizers/{uuid} [put]
func (h *OrganizerHandler) Update(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	var req dto.OrganizerUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.organizerService.Update(userID, req)
	respondOrError(c, http.StatusOK, result, err)
}

// List godoc
// @Summary List organizers
// @Description Returns a paginated list of organizers with optional filters. Admin only.
// @Tags Organizers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param verification_status query string false "Filter by verification status"
// @Param fraud_status query string false "Filter by fraud status"
// @Param search query string false "Search by organization name"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/organizers [get]
func (h *OrganizerHandler) List(c *gin.Context) {
	p := pagination.Parse(c)
	filters := parseFilters(c)

	results, total, err := h.organizerService.List(p, filters)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}

// Approve godoc
// @Summary Approve organizer verification
// @Description Approve an organizer's verification status. Admin only.
// @Tags Organizers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Organizer UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/organizers/{uuid}/approve [put]
func (h *OrganizerHandler) Approve(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing organizer uuid", nil)
		return
	}

	if err := h.organizerService.Approve(uuid); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "organizer approved successfully"})
}

// Reject godoc
// @Summary Reject organizer verification
// @Description Reject an organizer's verification status. Admin only.
// @Tags Organizers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Organizer UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/organizers/{uuid}/reject [put]
func (h *OrganizerHandler) Reject(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing organizer uuid", nil)
		return
	}

	if err := h.organizerService.Reject(uuid); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "organizer rejected successfully"})
}
