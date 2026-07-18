package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// SettlementHandler handles HTTP requests for settlement operations.
type SettlementHandler struct {
	settlementService services.SettlementService
}

// NewSettlementHandler creates a new SettlementHandler instance.
func NewSettlementHandler(settlementService services.SettlementService) *SettlementHandler {
	return &SettlementHandler{
		settlementService: settlementService,
	}
}

// GetByUUID godoc
// @Summary Get settlement by UUID
// @Description Returns a settlement by UUID. Admin only.
// @Tags Settlements
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Settlement UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/settlements/{uuid} [get]
func (h *SettlementHandler) GetByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing settlement uuid", nil)
		return
	}

	result, err := h.settlementService.GetByUUID(uuid)
	respondOrError(c, http.StatusOK, result, err)
}

// List godoc
// @Summary List settlements
// @Description Returns a paginated list of settlements with optional filters. Admin only.
// @Tags Settlements
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param status query string false "Filter by settlement status"
// @Param organizer_uuid query string false "Filter by organizer UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/settlements [get]
func (h *SettlementHandler) List(c *gin.Context) {
	p := pagination.Parse(c)
	filters := parseFilters(c)

	results, total, err := h.settlementService.List(p, filters)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}

// Process godoc
// @Summary Start processing a settlement
// @Description Transition a pending settlement to processing status. Admin only.
// @Tags Settlements
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Settlement UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/settlements/{uuid}/process [post]
func (h *SettlementHandler) Process(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing settlement uuid", nil)
		return
	}

	if err := h.settlementService.Process(uuid); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "settlement processing started"})
}

// Complete godoc
// @Summary Complete a settlement
// @Description Mark a processing settlement as completed. Admin only.
// @Tags Settlements
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Settlement UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/settlements/{uuid}/complete [post]
func (h *SettlementHandler) Complete(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing settlement uuid", nil)
		return
	}

	if err := h.settlementService.Complete(uuid); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "settlement completed successfully"})
}

// Hold godoc
// @Summary Place a settlement on hold
// @Description Place a settlement on hold for manual review. Admin only.
// @Tags Settlements
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Settlement UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/settlements/{uuid}/hold [post]
func (h *SettlementHandler) Hold(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing settlement uuid", nil)
		return
	}

	if err := h.settlementService.Hold(uuid); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "settlement placed on hold"})
}
