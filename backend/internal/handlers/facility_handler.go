package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// FacilityHandler handles HTTP requests for facility operations.
type FacilityHandler struct {
	facilityService services.FacilityService
}

// NewFacilityHandler creates a new FacilityHandler instance.
func NewFacilityHandler(facilityService services.FacilityService) *FacilityHandler {
	return &FacilityHandler{
		facilityService: facilityService,
	}
}

// List godoc
// @Summary List facilities
// @Description Returns a paginated list of event facilities. Public endpoint.
// @Tags Facilities
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/facilities [get]
func (h *FacilityHandler) List(c *gin.Context) {
	p := pagination.Parse(c)

	results, total, err := h.facilityService.List(p)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}

// Create godoc
// @Summary Create a facility
// @Description Create a new event facility. Admin only.
// @Tags Facilities
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.CreateFacilityRequest true "Create facility request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/facilities [post]
func (h *FacilityHandler) Create(c *gin.Context) {
	var req dto.CreateFacilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.facilityService.Create(req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, result)
}
