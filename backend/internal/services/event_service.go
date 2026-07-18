package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/workshopin/backend/internal/constants"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/utils"
	"gorm.io/gorm"
)

// EventService defines the interface for event operations.
type EventService interface {
	Create(organizerUUID string, req dto.CreateEventRequest) (*dto.EventResponse, error)
	GetByUUID(uuid string) (*dto.EventResponse, error)
	List(p pagination.Params, filters map[string]string) ([]dto.EventResponse, int64, error)
	Update(eventUUID string, userID uint64, req dto.UpdateEventRequest) (*dto.EventResponse, error)
	UploadBanner(eventUUID string, userID uint64, filename string) (*dto.EventResponse, error)
	Publish(eventUUID string, userID uint64) error
	Cancel(eventUUID string, userID uint64) error
	Complete(eventUUID string, userID uint64) error
}

type eventService struct {
	eventRepo    repositories.EventRepository
	orgRepo      repositories.OrganizerRepository
	categoryRepo repositories.CategoryRepository
	facilityRepo repositories.FacilityRepository
	ticketRepo   repositories.TicketRepository
}

// NewEventService creates a new EventService instance.
func NewEventService(eventRepo repositories.EventRepository, orgRepo repositories.OrganizerRepository, categoryRepo repositories.CategoryRepository, facilityRepo repositories.FacilityRepository, ticketRepo repositories.TicketRepository) EventService {
	return &eventService{
		eventRepo:    eventRepo,
		orgRepo:      orgRepo,
		categoryRepo: categoryRepo,
		facilityRepo: facilityRepo,
		ticketRepo:   ticketRepo,
	}
}

// Create creates a new event as a draft with a slug generated from the title.
func (s *eventService) Create(organizerUUID string, req dto.CreateEventRequest) (*dto.EventResponse, error) {
	// Find organizer by UUID
	org, err := s.orgRepo.FindByUUID(organizerUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("organizer not found")
		}
		logger.Log.Errorf("failed to find organizer by uuid %s: %v", organizerUUID, err)
		return nil, errors.New("failed to retrieve organizer")
	}

	// Find category by UUID to get the category ID
	category, err := s.categoryRepo.FindByUUID(req.CategoryUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		logger.Log.Errorf("failed to find category by uuid %s: %v", req.CategoryUUID, err)
		return nil, errors.New("failed to retrieve category")
	}

	// Verify organizer is approved
	if org.VerificationStatus != constants.VerificationApproved {
		return nil, errors.New("organizer is not approved to create events")
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02T15:04:05Z07:00", req.StartDate)
	if err != nil {
		startDate, err = time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			return nil, errors.New("invalid start_date format")
		}
	}

	endDate, err := time.Parse("2006-01-02T15:04:05Z07:00", req.EndDate)
	if err != nil {
		endDate, err = time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			return nil, errors.New("invalid end_date format")
		}
	}

	// Generate slug from title, ensure uniqueness
	slug := utils.GenerateSlug(req.Title)
	if slug == "" {
		slug = utils.GenerateUUID()
	}
	if _, err := s.eventRepo.FindBySlug(slug); err == nil {
		// Slug already taken — append short random suffix
		slug = slug + "-" + utils.GenerateUUID()[:8]
	}

	// Create event
	event := &models.Event{
		CategoryID:  category.ID,
		OrganizerID: org.ID,
		Title:       req.Title,
		Slug:        slug,
		Description: req.Description,
		EventType:   req.EventType,
		BannerURL:   req.BannerURL,
		Location:    req.Location,
		StartDate:   startDate,
		EndDate:     endDate,
		Quota:       req.Quota,
		Visibility:  constants.VisibilityDraft,
	}

	if err := s.eventRepo.Create(event); err != nil {
		logger.Log.Errorf("failed to create event: %v", err)
		return nil, errors.New("failed to create event")
	}

	// Attach facilities if provided
	if len(req.FacilityUUIDs) > 0 {
		if err := s.syncFacilities(event.ID, req.FacilityUUIDs); err != nil {
			logger.Log.Errorf("failed to sync facilities for event %d: %v", event.ID, err)
		}
	}

	// Reload to get generated UUID and timestamps
	created, err := s.eventRepo.FindByID(event.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created event: %v", err)
		return nil, errors.New("failed to retrieve created event")
	}

	return s.toEventResponseWithFacilities(created), nil
}

// GetByUUID retrieves a single event by its public UUID.
func (s *eventService) GetByUUID(uuid string) (*dto.EventResponse, error) {
	event, err := s.eventRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", uuid, err)
		return nil, errors.New("failed to retrieve event")
	}

	return s.toEventResponseWithFacilities(event), nil
}

// List returns a paginated list of events. Public listing shows only published events.
func (s *eventService) List(p pagination.Params, filters map[string]string) ([]dto.EventResponse, int64, error) {
	// For public list, enforce published visibility unless explicitly overridden
	if _, ok := filters["visibility"]; !ok {
		filters["visibility"] = constants.VisibilityPublished
	}

	// Resolve category_uuid to category_id
	if v, ok := filters["category_uuid"]; ok && v != "" {
		cat, err := s.categoryRepo.FindByUUID(v)
		if err != nil {
			// Category not found — return empty list
			return []dto.EventResponse{}, 0, nil
		}
		delete(filters, "category_uuid")
		filters["category_id"] = fmt.Sprintf("%d", cat.ID)
	}

	events, total, err := s.eventRepo.List(p, filters)
	if err != nil {
		logger.Log.Errorf("failed to list events: %v", err)
		return nil, 0, errors.New("failed to retrieve events")
	}

	responses := make([]dto.EventResponse, 0, len(events))
	for _, event := range events {
		responses = append(responses, *s.toEventResponseWithFacilities(&event))
	}

	return responses, total, nil
}

// Update modifies event fields after verifying the organizer owns the event.
func (s *eventService) Update(eventUUID string, userID uint64, req dto.UpdateEventRequest) (*dto.EventResponse, error) {
	// Resolve organizer from user ID
	org, err := s.orgRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("organizer profile not found")
		}
		logger.Log.Errorf("failed to find organizer for user %d: %v", userID, err)
		return nil, errors.New("failed to retrieve organizer profile")
	}

	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return nil, errors.New("failed to retrieve event")
	}

	// Verify ownership
	if event.OrganizerID != org.ID {
		return nil, errors.New("you do not have permission to update this event")
	}

	// Apply updates for non-empty fields
	if req.CategoryUUID != "" {
		category, err := s.categoryRepo.FindByUUID(req.CategoryUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("category not found")
			}
			logger.Log.Errorf("failed to find category by uuid %s: %v", req.CategoryUUID, err)
			return nil, errors.New("failed to retrieve category")
		}
		event.CategoryID = category.ID
	}
	if req.Title != "" {
		event.Title = req.Title
		newSlug := utils.GenerateSlug(req.Title)
		if newSlug == "" {
			newSlug = utils.GenerateUUID()
		}
		if newSlug != event.Slug {
			if existing, err := s.eventRepo.FindBySlug(newSlug); err == nil && existing.ID != event.ID {
				newSlug = newSlug + "-" + utils.GenerateUUID()[:8]
			}
			event.Slug = newSlug
		}
	}
	if req.Description != "" {
		event.Description = req.Description
	}
	if req.EventType != "" {
		event.EventType = req.EventType
	}
	if req.BannerURL != "" {
		event.BannerURL = req.BannerURL
	}
	if req.Location != "" {
		event.Location = req.Location
	}
	if req.Quota != nil {
		event.Quota = *req.Quota
	}

	// Parse and update dates
	if req.StartDate != "" {
		startDate, err := time.Parse("2006-01-02T15:04:05Z07:00", req.StartDate)
		if err != nil {
			startDate, err = time.Parse("2006-01-02", req.StartDate)
			if err != nil {
				return nil, errors.New("invalid start_date format")
			}
		}
		event.StartDate = startDate
	}
	if req.EndDate != "" {
		endDate, err := time.Parse("2006-01-02T15:04:05Z07:00", req.EndDate)
		if err != nil {
			endDate, err = time.Parse("2006-01-02", req.EndDate)
			if err != nil {
				return nil, errors.New("invalid end_date format")
			}
		}
		event.EndDate = endDate
	}

	if err := s.eventRepo.Update(event); err != nil {
		logger.Log.Errorf("failed to update event %s: %v", eventUUID, err)
		return nil, errors.New("failed to update event")
	}

	// Sync facilities if provided
	if req.FacilityUUIDs != nil {
		if err := s.syncFacilities(event.ID, req.FacilityUUIDs); err != nil {
			logger.Log.Errorf("failed to sync facilities for event %s: %v", eventUUID, err)
		}
	}

	return s.toEventResponseWithFacilities(event), nil
}

// UploadBanner updates the event's banner URL after the file has been saved.
func (s *eventService) UploadBanner(eventUUID string, userID uint64, filename string) (*dto.EventResponse, error) {
	org, err := s.orgRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("organizer profile not found")
		}
		logger.Log.Errorf("failed to find organizer for user %d: %v", userID, err)
		return nil, errors.New("failed to retrieve organizer profile")
	}

	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return nil, errors.New("failed to retrieve event")
	}

	if event.OrganizerID != org.ID {
		return nil, errors.New("you do not have permission to update this event")
	}

	event.BannerURL = "/public/banners/" + filename
	if err := s.eventRepo.Update(event); err != nil {
		logger.Log.Errorf("failed to update event banner %s: %v", eventUUID, err)
		return nil, errors.New("failed to update banner")
	}

	return s.toEventResponseWithFacilities(event), nil
}

// Publish changes an event's visibility from draft to published.
func (s *eventService) Publish(eventUUID string, userID uint64) error {
	// Resolve organizer from user ID
	org, err := s.orgRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("organizer profile not found")
		}
		logger.Log.Errorf("failed to find organizer for user %d: %v", userID, err)
		return errors.New("failed to retrieve organizer profile")
	}

	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return errors.New("failed to retrieve event")
	}

	// Verify ownership
	if event.OrganizerID != org.ID {
		return errors.New("you do not have permission to publish this event")
	}

	// Must be in draft state to publish
	if event.Visibility != constants.VisibilityDraft {
		return errors.New("only draft events can be published")
	}

	// Check free event monthly quota
	if s.isFreeEvent(event.ID) {
		count, err := s.eventRepo.CountFreeEventsByOrganizerThisMonth(org.ID)
		if err != nil {
			logger.Log.Errorf("failed to count free events for organizer %d: %v", org.ID, err)
			return errors.New("failed to verify free event quota")
		}
		if count >= 1 {
			return errors.New("free event limit reached for this month, you can only publish 1 free event per month")
		}
	}

	if err := s.eventRepo.UpdateVisibility(event.ID, constants.VisibilityPublished); err != nil {
		logger.Log.Errorf("failed to publish event %s: %v", eventUUID, err)
		return errors.New("failed to publish event")
	}

	return nil
}

// Cancel changes an event's visibility to cancelled.
func (s *eventService) Cancel(eventUUID string, userID uint64) error {
	// Resolve organizer from user ID
	org, err := s.orgRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("organizer profile not found")
		}
		logger.Log.Errorf("failed to find organizer for user %d: %v", userID, err)
		return errors.New("failed to retrieve organizer profile")
	}

	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return errors.New("failed to retrieve event")
	}

	// Verify ownership
	if event.OrganizerID != org.ID {
		return errors.New("you do not have permission to cancel this event")
	}

	// Cannot cancel already completed or cancelled events
	if event.Visibility == constants.VisibilityCompleted {
		return errors.New("completed events cannot be cancelled")
	}
	if event.Visibility == constants.VisibilityCancelled {
		return errors.New("event is already cancelled")
	}

	if err := s.eventRepo.UpdateVisibility(event.ID, constants.VisibilityCancelled); err != nil {
		logger.Log.Errorf("failed to cancel event %s: %v", eventUUID, err)
		return errors.New("failed to cancel event")
	}

	return nil
}

// Complete changes an event's visibility to completed.
func (s *eventService) Complete(eventUUID string, userID uint64) error {
	// Resolve organizer from user ID
	org, err := s.orgRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("organizer profile not found")
		}
		logger.Log.Errorf("failed to find organizer for user %d: %v", userID, err)
		return errors.New("failed to retrieve organizer profile")
	}

	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return errors.New("failed to retrieve event")
	}

	// Verify ownership
	if event.OrganizerID != org.ID {
		return errors.New("you do not have permission to complete this event")
	}

	// Only published events can be completed
	if event.Visibility != constants.VisibilityPublished {
		return errors.New("only published events can be marked as completed")
	}

	if err := s.eventRepo.UpdateVisibility(event.ID, constants.VisibilityCompleted); err != nil {
		logger.Log.Errorf("failed to complete event %s: %v", eventUUID, err)
		return errors.New("failed to complete event")
	}

	return nil
}

// toEventResponseWithFacilities converts an Event model to an EventResponse DTO with facilities.
func (s *eventService) toEventResponseWithFacilities(e *models.Event) *dto.EventResponse {
	resp := &dto.EventResponse{
		UUID:        e.UUID,
		Title:       e.Title,
		Slug:        e.Slug,
		Description: e.Description,
		EventType:   e.EventType,
		BannerURL:   e.BannerURL,
		Location:    e.Location,
		StartDate:   e.StartDate.Format("2006-01-02T15:04:05Z07:00"),
		EndDate:     e.EndDate.Format("2006-01-02T15:04:05Z07:00"),
		Quota:       e.Quota,
		Visibility:  e.Visibility,
		CreatedAt:   e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	// Populate category name from preloaded relation if available
	if e.Category.CategoryName != "" {
		resp.Category = e.Category.CategoryName
	}

	// Populate organizer name from preloaded relation if available
	if e.Organizer.OrganizationName != "" {
		resp.Organizer = e.Organizer.OrganizationName
	}

	// Populate facilities from join table
	facilities, err := s.eventRepo.FindFacilitiesByEventID(e.ID)
	if err == nil && len(facilities) > 0 {
		names := make([]string, 0, len(facilities))
		for _, f := range facilities {
			names = append(names, f.FacilityName)
		}
		resp.Facilities = names
	}

	// Populate tickets from preloaded relation
	if len(e.Tickets) > 0 {
		tickets := make([]dto.EventTicketResponse, 0, len(e.Tickets))
		for _, t := range e.Tickets {
			tickets = append(tickets, dto.EventTicketResponse{
				UUID:         t.UUID,
				Name:         t.Name,
				Description:  t.Description,
				Price:        t.Price,
				Quantity:     t.Quantity,
				SoldQuantity: t.SoldQuantity,
				SalesStart:   t.SalesStart.Format("2006-01-02T15:04:05Z07:00"),
				SalesEnd:     t.SalesEnd.Format("2006-01-02T15:04:05Z07:00"),
			})
		}
		resp.Tickets = tickets
	}

	return resp
}

// syncFacilities resolves facility UUIDs to IDs and replaces event-facility associations.
// isFreeEvent checks if all tickets for an event have price = 0.
func (s *eventService) isFreeEvent(eventID uint64) bool {
	tickets, _, err := s.ticketRepo.FindByEventID(eventID, pagination.Params{Page: 1, PageSize: 100})
	if err != nil || len(tickets) == 0 {
		return false
	}
	for _, t := range tickets {
		if t.Price > 0 {
			return false
		}
	}
	return true
}

func (s *eventService) syncFacilities(eventID uint64, facilityUUIDs []string) error {
	if len(facilityUUIDs) == 0 {
		return s.eventRepo.ReplaceEventFacilities(eventID, nil)
	}

	facilities, err := s.facilityRepo.FindByUUIDs(facilityUUIDs)
	if err != nil {
		return err
	}

	if len(facilities) != len(facilityUUIDs) {
		return errors.New("one or more facilities not found")
	}

	ids := make([]uint64, 0, len(facilities))
	for _, f := range facilities {
		ids = append(ids, f.ID)
	}

	return s.eventRepo.ReplaceEventFacilities(eventID, ids)
}
