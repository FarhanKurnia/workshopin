package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// RefundHandler handles HTTP requests for refund operations.
type RefundHandler struct {
	refundService services.RefundService
}

// NewRefundHandler creates a new RefundHandler instance.
func NewRefundHandler(refundService services.RefundService) *RefundHandler {
	return &RefundHandler{
		refundService: refundService,
	}
}

// Request godoc
// @Summary Request a refund
// @Description Create a new refund request for a transaction. Participant only.
// @Tags Refunds
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.RefundRequest true "Refund request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/refunds [post]
func (h *RefundHandler) Request(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	var req dto.RefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.refundService.Request(userID, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, result)
}

// GetByUUID godoc
// @Summary Get refund by UUID
// @Description Returns a refund by UUID.
// @Tags Refunds
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Refund UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/refunds/{uuid} [get]
func (h *RefundHandler) GetByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing refund uuid", nil)
		return
	}

	result, err := h.refundService.GetByUUID(uuid)
	respondOrError(c, http.StatusOK, result, err)
}

// List godoc
// @Summary List refunds
// @Description Returns a paginated list of refunds with optional filters.
// @Tags Refunds
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param refund_status query string false "Filter by refund status"
// @Param transaction_uuid query string false "Filter by transaction UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/refunds [get]
func (h *RefundHandler) List(c *gin.Context) {
	p := pagination.Parse(c)
	filters := parseFilters(c)

	results, total, err := h.refundService.List(p, filters)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}

// Approve godoc
// @Summary Approve a refund
// @Description Approve a pending refund request. Admin only.
// @Tags Refunds
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Refund UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/refunds/{uuid}/approve [put]
func (h *RefundHandler) Approve(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing refund uuid", nil)
		return
	}

	if err := h.refundService.Approve(uuid); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "refund approved successfully"})
}

// Reject godoc
// @Summary Reject a refund
// @Description Reject a pending refund request. Admin only.
// @Tags Refunds
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Refund UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/refunds/{uuid}/reject [put]
func (h *RefundHandler) Reject(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing refund uuid", nil)
		return
	}

	if err := h.refundService.Reject(uuid); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "refund rejected successfully"})
}
