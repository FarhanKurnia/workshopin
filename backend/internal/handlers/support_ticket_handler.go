package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// SupportTicketHandler handles HTTP requests for support ticket operations.
type SupportTicketHandler struct {
	supportTicketService services.SupportTicketService
}

// NewSupportTicketHandler creates a new SupportTicketHandler instance.
func NewSupportTicketHandler(supportTicketService services.SupportTicketService) *SupportTicketHandler {
	return &SupportTicketHandler{
		supportTicketService: supportTicketService,
	}
}

// Create godoc
// @Summary Create a support ticket
// @Description Create a new support ticket with category, subject, and message.
// @Tags SupportTickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.CreateSupportTicketRequest true "Create support ticket request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/support-tickets [post]
func (h *SupportTicketHandler) Create(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	var req dto.CreateSupportTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.supportTicketService.Create(userID, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, result)
}

// GetByUUID godoc
// @Summary Get support ticket by UUID
// @Description Returns a support ticket by UUID.
// @Tags SupportTickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Support ticket UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/support-tickets/{uuid} [get]
func (h *SupportTicketHandler) GetByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing support ticket uuid", nil)
		return
	}

	result, err := h.supportTicketService.GetByUUID(uuid)
	respondOrError(c, http.StatusOK, result, err)
}

// List godoc
// @Summary List support tickets
// @Description Returns a paginated list of support tickets with optional filters.
// @Tags SupportTickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param category query string false "Filter by category (platform_issue, payment_issue, organizer_issue)"
// @Param status query string false "Filter by status (open, in_progress, resolved, closed)"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/support-tickets [get]
func (h *SupportTicketHandler) List(c *gin.Context) {
	p := pagination.Parse(c)
	filters := parseFilters(c)

	results, total, err := h.supportTicketService.List(p, filters)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}

// UpdateStatus godoc
// @Summary Update support ticket status
// @Description Update a support ticket's status.
// @Tags SupportTickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Support ticket UUID"
// @Param body body dto.UpdateSupportTicketRequest true "Update support ticket request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/support-tickets/{uuid} [put]
func (h *SupportTicketHandler) UpdateStatus(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing support ticket uuid", nil)
		return
	}

	var req dto.UpdateSupportTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	if err := h.supportTicketService.UpdateStatus(uuid, req); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "support ticket status updated"})
}
