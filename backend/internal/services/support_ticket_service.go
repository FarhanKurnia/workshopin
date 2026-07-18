package services

import (
	"errors"

	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// SupportTicketService defines the interface for support ticket operations.
type SupportTicketService interface {
	Create(userID uint64, req dto.CreateSupportTicketRequest) (*dto.SupportTicketResponse, error)
	GetByUUID(uuid string) (*dto.SupportTicketResponse, error)
	List(p pagination.Params, filters map[string]string) ([]dto.SupportTicketResponse, int64, error)
	UpdateStatus(uuid string, req dto.UpdateSupportTicketRequest) error
}

type supportTicketService struct {
	supportTicketRepo repositories.SupportTicketRepository
}

// NewSupportTicketService creates a new SupportTicketService instance.
func NewSupportTicketService(supportTicketRepo repositories.SupportTicketRepository) SupportTicketService {
	return &supportTicketService{
		supportTicketRepo: supportTicketRepo,
	}
}

// Create creates a new support ticket with open status.
func (s *supportTicketService) Create(userID uint64, req dto.CreateSupportTicketRequest) (*dto.SupportTicketResponse, error) {
	ticket := &models.SupportTicket{
		UserID:   userID,
		Category: req.Category,
		Subject:  req.Subject,
		Message:  req.Message,
		Status:   "open",
	}

	if err := s.supportTicketRepo.Create(ticket); err != nil {
		logger.Log.Errorf("failed to create support ticket: %v", err)
		return nil, errors.New("failed to create support ticket")
	}

	// Reload to get generated UUID and timestamps
	created, err := s.supportTicketRepo.FindByID(ticket.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created support ticket: %v", err)
		return nil, errors.New("failed to retrieve created support ticket")
	}

	return toSupportTicketResponse(created), nil
}

// GetByUUID retrieves a support ticket by its public UUID.
func (s *supportTicketService) GetByUUID(uuid string) (*dto.SupportTicketResponse, error) {
	ticket, err := s.supportTicketRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("support ticket not found")
		}
		logger.Log.Errorf("failed to find support ticket by uuid %s: %v", uuid, err)
		return nil, errors.New("failed to retrieve support ticket")
	}

	return toSupportTicketResponse(ticket), nil
}

// List returns a paginated list of support tickets with optional filters.
func (s *supportTicketService) List(p pagination.Params, filters map[string]string) ([]dto.SupportTicketResponse, int64, error) {
	tickets, total, err := s.supportTicketRepo.List(p, filters)
	if err != nil {
		logger.Log.Errorf("failed to list support tickets: %v", err)
		return nil, 0, errors.New("failed to retrieve support tickets")
	}

	responses := make([]dto.SupportTicketResponse, 0, len(tickets))
	for _, ticket := range tickets {
		responses = append(responses, *toSupportTicketResponse(&ticket))
	}

	return responses, total, nil
}

// UpdateStatus updates a support ticket's status.
func (s *supportTicketService) UpdateStatus(uuid string, req dto.UpdateSupportTicketRequest) error {
	ticket, err := s.supportTicketRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("support ticket not found")
		}
		logger.Log.Errorf("failed to find support ticket by uuid %s: %v", uuid, err)
		return errors.New("failed to retrieve support ticket")
	}

	ticket.Status = req.Status
	if err := s.supportTicketRepo.Update(ticket); err != nil {
		logger.Log.Errorf("failed to update support ticket %s: %v", uuid, err)
		return errors.New("failed to update support ticket status")
	}

	return nil
}

// toSupportTicketResponse converts a SupportTicket model to a SupportTicketResponse DTO.
func toSupportTicketResponse(t *models.SupportTicket) *dto.SupportTicketResponse {
	return &dto.SupportTicketResponse{
		UUID:      t.UUID,
		Category:  t.Category,
		Subject:   t.Subject,
		Message:   t.Message,
		Status:    t.Status,
		CreatedAt: t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: t.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
