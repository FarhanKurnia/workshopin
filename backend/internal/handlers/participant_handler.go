package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// ParticipantHandler handles HTTP requests for participant registration operations.
type ParticipantHandler struct {
	participantService services.ParticipantService
}

// NewParticipantHandler creates a new ParticipantHandler instance.
func NewParticipantHandler(participantService services.ParticipantService) *ParticipantHandler {
	return &ParticipantHandler{
		participantService: participantService,
	}
}

// Register godoc
// @Summary Register as participant for an event
// @Description Register the authenticated user as a participant for an event. Participant role only.
// @Tags Participants
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Event UUID"
// @Param body body dto.RegisterParticipantRequest true "Register participant request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid}/register [post]
func (h *ParticipantHandler) Register(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	var req dto.RegisterParticipantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.participantService.Register(userID, eventUUID, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, result)
}

// GetByUUID godoc
// @Summary Get participant by UUID
// @Description Returns a participant's registration details by UUID.
// @Tags Participants
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Participant UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/participants/{uuid} [get]
func (h *ParticipantHandler) GetByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing participant uuid", nil)
		return
	}

	result, err := h.participantService.GetByUUID(uuid)
	respondOrError(c, http.StatusOK, result, err)
}

// ListByEvent godoc
// @Summary List participants for an event
// @Description Returns a paginated list of participants for an event. Organizer only.
// @Tags Participants
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Event UUID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid}/participants [get]
func (h *ParticipantHandler) ListByEvent(c *gin.Context) {
	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	p := pagination.Parse(c)

	results, total, err := h.participantService.ListByEvent(eventUUID, p)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}

// Cancel godoc
// @Summary Cancel participant registration
// @Description Cancel the authenticated user's registration. Participant role only.
// @Tags Participants
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Participant UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/participants/{uuid}/cancel [put]
func (h *ParticipantHandler) Cancel(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing participant uuid", nil)
		return
	}

	if err := h.participantService.Cancel(uuid, userID); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "registration cancelled successfully"})
}

// ListMyEvents godoc
// @Summary List events the authenticated user is participating in
// @Description Returns a paginated list of events the current user has registered for.
// @Tags Participants
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/users/me/events [get]
func (h *ParticipantHandler) ListMyEvents(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	p := pagination.Parse(c)

	results, total, err := h.participantService.ListMyEvents(userID, p)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}
