package services

import (
	"errors"
	"time"

	"github.com/workshopin/backend/internal/constants"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// SettlementService defines the interface for settlement operations.
type SettlementService interface {
	GetByUUID(uuid string) (*dto.SettlementResponse, error)
	List(p pagination.Params, filters map[string]string) ([]dto.SettlementResponse, int64, error)
	Process(uuid string) error
	Complete(uuid string) error
	Hold(uuid string) error
}

type settlementService struct {
	settlementRepo repositories.SettlementRepository
}

// NewSettlementService creates a new SettlementService instance.
func NewSettlementService(settlementRepo repositories.SettlementRepository) SettlementService {
	return &settlementService{
		settlementRepo: settlementRepo,
	}
}

// GetByUUID retrieves a settlement by its public UUID.
func (s *settlementService) GetByUUID(uuid string) (*dto.SettlementResponse, error) {
	settlement, err := s.settlementRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("settlement not found")
		}
		logger.Log.Errorf("failed to find settlement by uuid %s: %v", uuid, err)
		return nil, errors.New("failed to retrieve settlement")
	}

	return toSettlementResponse(settlement), nil
}

// List returns a paginated list of settlements with optional filters.
func (s *settlementService) List(p pagination.Params, filters map[string]string) ([]dto.SettlementResponse, int64, error) {
	settlements, total, err := s.settlementRepo.List(p, filters)
	if err != nil {
		logger.Log.Errorf("failed to list settlements: %v", err)
		return nil, 0, errors.New("failed to retrieve settlements")
	}

	responses := make([]dto.SettlementResponse, 0, len(settlements))
	for _, settlement := range settlements {
		responses = append(responses, *toSettlementResponse(&settlement))
	}

	return responses, total, nil
}

// Process transitions a settlement from pending to processing status.
func (s *settlementService) Process(uuid string) error {
	settlement, err := s.settlementRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("settlement not found")
		}
		logger.Log.Errorf("failed to find settlement by uuid %s: %v", uuid, err)
		return errors.New("failed to retrieve settlement")
	}

	if settlement.SettlementStatus != constants.SettlementPending {
		return errors.New("only pending settlements can be processed")
	}

	settlement.SettlementStatus = constants.SettlementProcessing
	if err := s.settlementRepo.Update(settlement); err != nil {
		logger.Log.Errorf("failed to process settlement %s: %v", uuid, err)
		return errors.New("failed to process settlement")
	}

	return nil
}

// Complete transitions a settlement to completed status and sets the settled_at timestamp.
func (s *settlementService) Complete(uuid string) error {
	settlement, err := s.settlementRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("settlement not found")
		}
		logger.Log.Errorf("failed to find settlement by uuid %s: %v", uuid, err)
		return errors.New("failed to retrieve settlement")
	}

	if settlement.SettlementStatus != constants.SettlementProcessing {
		return errors.New("only processing settlements can be completed")
	}

	now := time.Now()
	settlement.SettlementStatus = constants.SettlementCompleted
	settlement.SettledAt = &now

	if err := s.settlementRepo.Update(settlement); err != nil {
		logger.Log.Errorf("failed to complete settlement %s: %v", uuid, err)
		return errors.New("failed to complete settlement")
	}

	return nil
}

// Hold transitions a settlement to held status for manual review.
func (s *settlementService) Hold(uuid string) error {
	settlement, err := s.settlementRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("settlement not found")
		}
		logger.Log.Errorf("failed to find settlement by uuid %s: %v", uuid, err)
		return errors.New("failed to retrieve settlement")
	}

	// Can hold pending or processing settlements
	if settlement.SettlementStatus == constants.SettlementCompleted {
		return errors.New("completed settlements cannot be held")
	}
	if settlement.SettlementStatus == constants.SettlementHeld {
		return errors.New("settlement is already held")
	}

	settlement.SettlementStatus = constants.SettlementHeld
	if err := s.settlementRepo.Update(settlement); err != nil {
		logger.Log.Errorf("failed to hold settlement %s: %v", uuid, err)
		return errors.New("failed to hold settlement")
	}

	return nil
}

// toSettlementResponse converts a Settlement model to a SettlementResponse DTO.
func toSettlementResponse(s *models.Settlement) *dto.SettlementResponse {
	resp := &dto.SettlementResponse{
		UUID:             s.UUID,
		Amount:           s.Amount,
		SettlementStatus: s.SettlementStatus,
		CreatedAt:        s.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if s.RequestedAt != nil {
		resp.RequestedAt = s.RequestedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if s.SettledAt != nil {
		resp.SettledAt = s.SettledAt.Format("2006-01-02T15:04:05Z07:00")
	}

	// Populate organizer name from preloaded relation if available
	if s.Organizer.OrganizationName != "" {
		resp.OrganizerName = s.Organizer.OrganizationName
	}

	return resp
}
