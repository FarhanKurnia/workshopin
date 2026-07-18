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

// FacilityService defines the interface for facility operations.
type FacilityService interface {
	Create(req dto.CreateFacilityRequest) (*dto.FacilityResponse, error)
	FindByID(id uint64) (*dto.FacilityResponse, error)
	List(p pagination.Params) ([]dto.FacilityResponse, int64, error)
}

type facilityService struct {
	facilityRepo repositories.FacilityRepository
}

// NewFacilityService creates a new FacilityService instance.
func NewFacilityService(facilityRepo repositories.FacilityRepository) FacilityService {
	return &facilityService{
		facilityRepo: facilityRepo,
	}
}

// Create creates a new facility.
func (s *facilityService) Create(req dto.CreateFacilityRequest) (*dto.FacilityResponse, error) {
	facility := &models.Facility{
		FacilityName: req.FacilityName,
	}

	if err := s.facilityRepo.Create(facility); err != nil {
		logger.Log.Errorf("failed to create facility: %v", err)
		return nil, errors.New("failed to create facility")
	}

	created, err := s.facilityRepo.FindByID(facility.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created facility: %v", err)
		return nil, errors.New("failed to retrieve created facility")
	}

	return toFacilityResponse(created), nil
}

// FindByID retrieves a facility by its internal ID.
func (s *facilityService) FindByID(id uint64) (*dto.FacilityResponse, error) {
	facility, err := s.facilityRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("facility not found")
		}
		logger.Log.Errorf("failed to find facility by id %d: %v", id, err)
		return nil, errors.New("failed to retrieve facility")
	}

	return toFacilityResponse(facility), nil
}

// List returns a paginated list of facilities.
func (s *facilityService) List(p pagination.Params) ([]dto.FacilityResponse, int64, error) {
	facilities, total, err := s.facilityRepo.List(p)
	if err != nil {
		logger.Log.Errorf("failed to list facilities: %v", err)
		return nil, 0, errors.New("failed to retrieve facilities")
	}

	responses := make([]dto.FacilityResponse, 0, len(facilities))
	for _, f := range facilities {
		responses = append(responses, *toFacilityResponse(&f))
	}

	return responses, total, nil
}

// toFacilityResponse converts a Facility model to a FacilityResponse DTO.
func toFacilityResponse(f *models.Facility) *dto.FacilityResponse {
	return &dto.FacilityResponse{
		UUID:         f.UUID,
		FacilityName: f.FacilityName,
		CreatedAt:    f.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
