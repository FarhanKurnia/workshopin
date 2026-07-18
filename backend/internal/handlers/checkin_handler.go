package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// CheckinHandler handles HTTP requests for event check-in operations.
type CheckinHandler struct {
	checkinService services.EventCheckinService
}

// NewCheckinHandler creates a new CheckinHandler instance.
func NewCheckinHandler(checkinService services.EventCheckinService) *CheckinHandler {
	return &CheckinHandler{
		checkinService: checkinService,
	}
}

// CheckIn godoc
// @Summary Check in a participant
// @Description Process a participant check-in for an event. Organizer only. The participant UUID is provided in the request body.
// @Tags Checkins
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Event UUID"
// @Param body body object true "Check-in request" example({"participant_uuid": "550e8400-e29b-41d4-a716-446655440000"})
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid}/checkin [post]
func (h *CheckinHandler) CheckIn(c *gin.Context) {
	// The participant UUID is provided in the request body.
	var body struct {
		ParticipantUUID string `json:"participant_uuid" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		responseBadRequest(c, err)
		return
	}

	if err := h.checkinService.CheckIn(body.ParticipantUUID); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "participant checked in successfully"})
}

// ListByEvent godoc
// @Summary List check-ins for an event
// @Description Returns a paginated list of checked-in participants for an event. Organizer only.
// @Tags Checkins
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
// @Router /api/v1/events/{uuid}/checkins [get]
func (h *CheckinHandler) ListByEvent(c *gin.Context) {
	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	p := pagination.Parse(c)

	results, total, err := h.checkinService.ListByEvent(eventUUID, p)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}
