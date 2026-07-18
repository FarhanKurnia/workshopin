package services

import (
	"errors"
	"time"

	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// TicketService defines the interface for ticket operations.
type TicketService interface {
	Create(eventUUID string, userID uint64, req dto.CreateTicketRequest) (*dto.TicketResponse, error)
	GetByUUID(uuid string) (*dto.TicketResponse, error)
	ListByEvent(eventUUID string, p pagination.Params) ([]dto.TicketResponse, int64, error)
	Update(uuid string, userID uint64, req dto.UpdateTicketRequest) (*dto.TicketResponse, error)
}

type ticketService struct {
	ticketRepo repositories.TicketRepository
	eventRepo  repositories.EventRepository
	orgRepo    repositories.OrganizerRepository
}

// NewTicketService creates a new TicketService instance.
func NewTicketService(ticketRepo repositories.TicketRepository, eventRepo repositories.EventRepository, orgRepo repositories.OrganizerRepository) TicketService {
	return &ticketService{
		ticketRepo: ticketRepo,
		eventRepo:  eventRepo,
		orgRepo:    orgRepo,
	}
}

// Create creates a new ticket tier for an event after verifying the organizer owns the event.
func (s *ticketService) Create(eventUUID string, userID uint64, req dto.CreateTicketRequest) (*dto.TicketResponse, error) {
	// Resolve organizer from user ID
	org, err := s.orgRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("organizer profile not found")
		}
		logger.Log.Errorf("failed to find organizer for user %d: %v", userID, err)
		return nil, errors.New("failed to retrieve organizer profile")
	}

	// Find event by UUID
	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return nil, errors.New("failed to retrieve event")
	}

	// Verify organizer owns the event
	if event.OrganizerID != org.ID {
		return nil, errors.New("you do not have permission to create tickets for this event")
	}

	// Parse sales dates
	salesStart, err := time.Parse("2006-01-02T15:04:05Z07:00", req.SalesStart)
	if err != nil {
		salesStart, err = time.Parse("2006-01-02", req.SalesStart)
		if err != nil {
			return nil, errors.New("invalid sales_start format")
		}
	}

	salesEnd, err := time.Parse("2006-01-02T15:04:05Z07:00", req.SalesEnd)
	if err != nil {
		salesEnd, err = time.Parse("2006-01-02", req.SalesEnd)
		if err != nil {
			return nil, errors.New("invalid sales_end format")
		}
	}

	// Create ticket
	ticket := &models.Ticket{
		EventID:     event.ID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Quantity:    req.Quantity,
		SalesStart:  salesStart,
		SalesEnd:    salesEnd,
	}

	if err := s.ticketRepo.Create(ticket); err != nil {
		logger.Log.Errorf("failed to create ticket: %v", err)
		return nil, errors.New("failed to create ticket")
	}

	// Reload to get generated UUID and timestamps
	created, err := s.ticketRepo.FindByID(ticket.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created ticket: %v", err)
		return nil, errors.New("failed to retrieve created ticket")
	}

	return toTicketResponse(created), nil
}

// GetByUUID retrieves a ticket by its public UUID.
func (s *ticketService) GetByUUID(uuid string) (*dto.TicketResponse, error) {
	ticket, err := s.ticketRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("ticket not found")
		}
		logger.Log.Errorf("failed to find ticket by uuid %s: %v", uuid, err)
		return nil, errors.New("failed to retrieve ticket")
	}

	return toTicketResponse(ticket), nil
}

// ListByEvent returns a paginated list of tickets for a given event.
func (s *ticketService) ListByEvent(eventUUID string, p pagination.Params) ([]dto.TicketResponse, int64, error) {
	// Find event by UUID to get internal ID
	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return nil, 0, errors.New("failed to retrieve event")
	}

	tickets, total, err := s.ticketRepo.FindByEventID(event.ID, p)
	if err != nil {
		logger.Log.Errorf("failed to list tickets for event %s: %v", eventUUID, err)
		return nil, 0, errors.New("failed to retrieve tickets")
	}

	responses := make([]dto.TicketResponse, 0, len(tickets))
	for _, ticket := range tickets {
		responses = append(responses, *toTicketResponse(&ticket))
	}

	return responses, total, nil
}

// Update modifies ticket fields after verifying the organizer owns the associated event.
func (s *ticketService) Update(uuid string, userID uint64, req dto.UpdateTicketRequest) (*dto.TicketResponse, error) {
	// Resolve organizer from user ID
	org, err := s.orgRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("organizer profile not found")
		}
		logger.Log.Errorf("failed to find organizer for user %d: %v", userID, err)
		return nil, errors.New("failed to retrieve organizer profile")
	}

	ticket, err := s.ticketRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("ticket not found")
		}
		logger.Log.Errorf("failed to find ticket by uuid %s: %v", uuid, err)
		return nil, errors.New("failed to retrieve ticket")
	}

	// Verify organizer owns the event this ticket belongs to
	event, err := s.eventRepo.FindByID(ticket.EventID)
	if err != nil {
		logger.Log.Errorf("failed to find event by id %d: %v", ticket.EventID, err)
		return nil, errors.New("failed to verify event ownership")
	}

	if event.OrganizerID != org.ID {
		return nil, errors.New("you do not have permission to update this ticket")
	}

	// Apply updates for non-empty fields
	if req.Name != "" {
		ticket.Name = req.Name
	}
	if req.Description != "" {
		ticket.Description = req.Description
	}
	if req.Price != nil {
		ticket.Price = *req.Price
	}
	if req.Quantity != nil {
		ticket.Quantity = *req.Quantity
	}

	// Parse and update sales dates
	if req.SalesStart != "" {
		salesStart, err := time.Parse("2006-01-02T15:04:05Z07:00", req.SalesStart)
		if err != nil {
			salesStart, err = time.Parse("2006-01-02", req.SalesStart)
			if err != nil {
				return nil, errors.New("invalid sales_start format")
			}
		}
		ticket.SalesStart = salesStart
	}
	if req.SalesEnd != "" {
		salesEnd, err := time.Parse("2006-01-02T15:04:05Z07:00", req.SalesEnd)
		if err != nil {
			salesEnd, err = time.Parse("2006-01-02", req.SalesEnd)
			if err != nil {
				return nil, errors.New("invalid sales_end format")
			}
		}
		ticket.SalesEnd = salesEnd
	}

	if err := s.ticketRepo.Update(ticket); err != nil {
		logger.Log.Errorf("failed to update ticket %s: %v", uuid, err)
		return nil, errors.New("failed to update ticket")
	}

	return toTicketResponse(ticket), nil
}

// toTicketResponse converts a Ticket model to a TicketResponse DTO.
func toTicketResponse(t *models.Ticket) *dto.TicketResponse {
	return &dto.TicketResponse{
		UUID:         t.UUID,
		Name:         t.Name,
		Description:  t.Description,
		Price:        t.Price,
		Quantity:     t.Quantity,
		SoldQuantity: t.SoldQuantity,
		SalesStart:   t.SalesStart.Format("2006-01-02T15:04:05Z07:00"),
		SalesEnd:     t.SalesEnd.Format("2006-01-02T15:04:05Z07:00"),
	}
}
