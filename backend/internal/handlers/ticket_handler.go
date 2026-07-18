package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// TicketHandler handles HTTP requests for ticket operations.
type TicketHandler struct {
	ticketService services.TicketService
}

// NewTicketHandler creates a new TicketHandler instance.
func NewTicketHandler(ticketService services.TicketService) *TicketHandler {
	return &TicketHandler{
		ticketService: ticketService,
	}
}

// Create godoc
// @Summary Create a ticket tier for an event
// @Description Create a new ticket tier for an event. Organizer only.
// @Tags Tickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Event UUID"
// @Param body body dto.CreateTicketRequest true "Create ticket request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid}/tickets [post]
func (h *TicketHandler) Create(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	var req dto.CreateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.ticketService.Create(eventUUID, userID, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, result)
}

// GetByUUID godoc
// @Summary Get ticket by UUID
// @Description Returns a ticket by UUID. Public endpoint.
// @Tags Tickets
// @Accept json
// @Produce json
// @Param uuid path string true "Ticket UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/tickets/{uuid} [get]
func (h *TicketHandler) GetByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing ticket uuid", nil)
		return
	}

	result, err := h.ticketService.GetByUUID(uuid)
	respondOrError(c, http.StatusOK, result, err)
}

// ListByEvent godoc
// @Summary List tickets for an event
// @Description Returns a paginated list of tickets for an event. Public endpoint.
// @Tags Tickets
// @Accept json
// @Produce json
// @Param uuid path string true "Event UUID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid}/tickets [get]
func (h *TicketHandler) ListByEvent(c *gin.Context) {
	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	p := pagination.Parse(c)

	results, total, err := h.ticketService.ListByEvent(eventUUID, p)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}

// Update godoc
// @Summary Update a ticket
// @Description Update ticket fields. Organizer only, must be the ticket owner.
// @Tags Tickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Ticket UUID"
// @Param body body dto.UpdateTicketRequest true "Update ticket request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/tickets/{uuid} [put]
func (h *TicketHandler) Update(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing ticket uuid", nil)
		return
	}

	var req dto.UpdateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.ticketService.Update(uuid, userID, req)
	respondOrError(c, http.StatusOK, result, err)
}
