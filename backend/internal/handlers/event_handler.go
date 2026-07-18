package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// EventHandler handles HTTP requests for event operations.
type EventHandler struct {
	eventService     services.EventService
	organizerService services.OrganizerService
}

// NewEventHandler creates a new EventHandler instance.
func NewEventHandler(eventService services.EventService, organizerService services.OrganizerService) *EventHandler {
	return &EventHandler{
		eventService:     eventService,
		organizerService: organizerService,
	}
}

// Create godoc
// @Summary Create a new event
// @Description Create a new event as a draft with optional banner image. Organizer only. Accepts multipart/form-data.
// @Tags Events
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param title formData string true "Event title"
// @Param description formData string true "Event description"
// @Param category_uuid formData string true "Category UUID"
// @Param event_type formData string true "Event type (online, offline, hybrid)"
// @Param location formData string false "Location (required for offline)"
// @Param start_date formData string true "Start date"
// @Param end_date formData string true "End date"
// @Param quota formData int true "Quota"
// @Param banner formData file false "Banner image file"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events [post]
func (h *EventHandler) Create(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	org, err := h.organizerService.GetByUserID(userID)
	if err != nil {
		handleError(c, err)
		return
	}

	// Parse multipart form manually — Gin's ShouldBind for multipart
	// triggers JSON parsing on form values which causes errors with UUIDs.
	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		response.BadRequest(c, "failed to parse form data", nil)
		return
	}

	form := c.Request.MultipartForm.Value
	req := dto.CreateEventRequest{
		CategoryUUID:  firstOrEmpty(form["category_uuid"]),
		Title:         firstOrEmpty(form["title"]),
		Description:   firstOrEmpty(form["description"]),
		EventType:     firstOrEmpty(form["event_type"]),
		Location:      firstOrEmpty(form["location"]),
		StartDate:     firstOrEmpty(form["start_date"]),
		EndDate:       firstOrEmpty(form["end_date"]),
		FacilityUUIDs: form["facility_uuids"],
	}
	if v := firstOrEmpty(form["quota"]); v != "" {
		q, err := strconv.Atoi(v)
		if err != nil || q < 1 {
			response.BadRequest(c, "quota must be a positive integer", nil)
			return
		}
		req.Quota = q
	}

	// Validate required fields
	switch {
	case req.Title == "":
		response.BadRequest(c, "title is required", nil)
		return
	case len(req.Title) < 3 || len(req.Title) > 200:
		response.BadRequest(c, "title must be between 3 and 200 characters", nil)
		return
	case req.Description == "":
		response.BadRequest(c, "description is required", nil)
		return
	case len(req.Description) < 10:
		response.BadRequest(c, "description must be at least 10 characters", nil)
		return
	case req.CategoryUUID == "":
		response.BadRequest(c, "category_uuid is required", nil)
		return
	case req.EventType == "":
		response.BadRequest(c, "event_type is required", nil)
		return
	case req.EventType != "online" && req.EventType != "offline" && req.EventType != "hybrid":
		response.BadRequest(c, "event_type must be online, offline, or hybrid", nil)
		return
	case req.EventType == "offline" && req.Location == "":
		response.BadRequest(c, "location is required for offline events", nil)
		return
	case req.StartDate == "":
		response.BadRequest(c, "start_date is required", nil)
		return
	case req.EndDate == "":
		response.BadRequest(c, "end_date is required", nil)
		return
	}

	// Handle optional banner file
	var bannerFilename string
	file, header, err := c.Request.FormFile("banner")
	if err == nil {
		defer file.Close()

		ext := strings.ToLower(filepath.Ext(header.Filename))
		if !allowedBannerExts[ext] {
			response.BadRequest(c, "invalid banner file type, allowed: jpg, jpeg, png, webp", nil)
			return
		}
		if header.Size > 5<<20 {
			response.BadRequest(c, "banner file too large, max 5MB", nil)
			return
		}

		uploadDir := "public/banners"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			response.InternalError(c, "failed to create upload directory")
			return
		}

		bannerFilename = fmt.Sprintf("%s%s", uuid.New().String(), ext)
		savePath := filepath.Join(uploadDir, bannerFilename)
		if err := c.SaveUploadedFile(header, savePath); err != nil {
			response.InternalError(c, "failed to save banner file")
			return
		}
		req.BannerURL = "/public/banners/" + bannerFilename
	}

	result, err := h.eventService.Create(org.UUID, req)
	if err != nil {
		// Clean up banner file if event creation fails
		if bannerFilename != "" {
			os.Remove(filepath.Join("public/banners", bannerFilename))
		}
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, result)
}

// GetByUUID godoc
// @Summary Get event by UUID
// @Description Returns a single event by UUID. Public endpoint.
// @Tags Events
// @Accept json
// @Produce json
// @Param uuid path string true "Event UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid} [get]
func (h *EventHandler) GetByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	result, err := h.eventService.GetByUUID(uuid)
	respondOrError(c, http.StatusOK, result, err)
}

// List godoc
// @Summary List events
// @Description Returns a paginated list of events with optional filters. Public endpoint.
// @Tags Events
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param category_id query uint64 false "Filter by category ID"
// @Param event_type query string false "Filter by event type (online, offline, hybrid)"
// @Param visibility query string false "Filter by visibility (draft, published, cancelled, completed)"
// @Param search query string false "Search by event title"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events [get]
func (h *EventHandler) List(c *gin.Context) {
	p := pagination.Parse(c)
	filters := parseFilters(c)

	results, total, err := h.eventService.List(p, filters)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}

// Update godoc
// @Summary Update an event
// @Description Update event fields. Organizer only, must be the event owner.
// @Tags Events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Event UUID"
// @Param body body dto.UpdateEventRequest true "Update event request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid} [put]
func (h *EventHandler) Update(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	var req dto.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.eventService.Update(eventUUID, userID, req)
	respondOrError(c, http.StatusOK, result, err)
}

// Publish godoc
// @Summary Publish an event
// @Description Publish a draft event to make it visible publicly. Organizer only.
// @Tags Events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Event UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid}/publish [put]
func (h *EventHandler) Publish(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	if err := h.eventService.Publish(eventUUID, userID); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "event published successfully"})
}

// Cancel godoc
// @Summary Cancel an event
// @Description Cancel an event. Organizer only, must be the event owner.
// @Tags Events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Event UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid}/cancel [put]
func (h *EventHandler) Cancel(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	if err := h.eventService.Cancel(eventUUID, userID); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "event cancelled successfully"})
}

// Complete godoc
// @Summary Mark event as completed
// @Description Mark an event as completed. Organizer only, must be the event owner.
// @Tags Events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Event UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid}/complete [put]
func (h *EventHandler) Complete(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	if err := h.eventService.Complete(eventUUID, userID); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "event marked as completed"})
}

// allowedBannerExts defines accepted image file extensions for banner uploads.
var allowedBannerExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
}

// firstOrEmpty returns the first element of a string slice, or "" if empty.
func firstOrEmpty(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	return ss[0]
}

// UploadBanner godoc
// @Summary Upload event banner image
// @Description Upload a banner image for an event. Organizer only, must be the event owner. Accepts multipart/form-data.
// @Tags Events
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Event UUID"
// @Param banner formData file true "Banner image file (jpg, jpeg, png, webp)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/events/{uuid}/banner [post]
func (h *EventHandler) UploadBanner(c *gin.Context) {
	userID, ok := userIDOrAbort(c)
	if !ok {
		return
	}

	eventUUID := c.Param("uuid")
	if eventUUID == "" {
		response.BadRequest(c, "missing event uuid", nil)
		return
	}

	file, header, err := c.Request.FormFile("banner")
	if err != nil {
		response.BadRequest(c, "banner file is required", nil)
		return
	}
	defer file.Close()

	// Validate extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedBannerExts[ext] {
		response.BadRequest(c, "invalid file type, allowed: jpg, jpeg, png, webp", nil)
		return
	}

	// Max 5MB
	if header.Size > 5<<20 {
		response.BadRequest(c, "file too large, max 5MB", nil)
		return
	}

	// Ensure upload directory exists
	uploadDir := "public/banners"
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		response.InternalError(c, "failed to create upload directory")
		return
	}

	// Generate unique filename
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	savePath := filepath.Join(uploadDir, filename)

	if err := c.SaveUploadedFile(header, savePath); err != nil {
		response.InternalError(c, "failed to save file")
		return
	}

	result, err := h.eventService.UploadBanner(eventUUID, userID, filename)
	if err != nil {
		// Clean up file if DB update fails
		os.Remove(savePath)
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, result)
}
