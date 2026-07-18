package services

import (
	"errors"

	"github.com/workshopin/backend/internal/constants"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// OrganizerService defines the interface for organizer operations.
type OrganizerService interface {
	Onboard(userID uint64, req dto.OrganizerOnboardingRequest) (*dto.OrganizerResponse, error)
	GetByUUID(uuid string) (*dto.OrganizerResponse, error)
	GetByUserID(userID uint64) (*dto.OrganizerResponse, error)
	Update(userID uint64, req dto.OrganizerUpdateRequest) (*dto.OrganizerResponse, error)
	List(p pagination.Params, filters map[string]string) ([]dto.OrganizerResponse, int64, error)
	Approve(uuid string) error
	Reject(uuid string) error
}

type organizerService struct {
	orgRepo       repositories.OrganizerRepository
	bankRepo      repositories.BankAccountOrganizerRepository
	bankLookupRepo repositories.BankRepository
}

// NewOrganizerService creates a new OrganizerService instance.
func NewOrganizerService(orgRepo repositories.OrganizerRepository, bankRepo repositories.BankAccountOrganizerRepository, bankLookupRepo repositories.BankRepository) OrganizerService {
	return &organizerService{
		orgRepo:       orgRepo,
		bankRepo:      bankRepo,
		bankLookupRepo: bankLookupRepo,
	}
}

// Onboard creates a new organizer profile with pending verification status and an associated bank account.
func (s *organizerService) Onboard(userID uint64, req dto.OrganizerOnboardingRequest) (*dto.OrganizerResponse, error) {
	// Check if user already has an organizer profile
	existing, err := s.orgRepo.FindByUserID(userID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Log.Errorf("failed to check existing organizer: %v", err)
		return nil, errors.New("failed to check existing organizer profile")
	}
	if existing != nil {
		return nil, errors.New("user already has an organizer profile")
	}

	// Create organizer
	org := &models.Organizer{
		UserID:             userID,
		OrganizationName:   req.OrganizationName,
		Description:        req.Description,
		VerificationStatus: constants.VerificationPending,
		FraudStatus:        constants.FraudSafe,
		InstagramURL:       req.InstagramURL,
		WebsiteURL:         req.WebsiteURL,
	}

	if err := s.orgRepo.Create(org); err != nil {
		logger.Log.Errorf("failed to create organizer: %v", err)
		return nil, errors.New("failed to create organizer profile")
	}

	// Resolve bank UUID to internal ID
	bank, err := s.bankLookupRepo.FindByUUID(req.BankUUID)
	if err != nil {
		logger.Log.Errorf("failed to find bank by uuid %s: %v", req.BankUUID, err)
		return nil, errors.New("bank not found")
	}

	// Create bank account
	bankAccount := &models.BankAccountOrganizer{
		OrganizerID:       org.ID,
		BankID:            bank.ID,
		BankAccountName:   req.BankAccountName,
		BankAccountNumber: req.BankAccountNumber,
	}

	if err := s.bankRepo.Create(bankAccount); err != nil {
		logger.Log.Errorf("failed to create bank account: %v", err)
		return nil, errors.New("failed to create bank account")
	}

	// Reload organizer to get generated UUID and timestamps
	created, err := s.orgRepo.FindByID(org.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created organizer: %v", err)
		return nil, errors.New("failed to retrieve created organizer")
	}

	return s.toOrganizerResponse(created), nil
}

// GetByUUID retrieves an organizer by their public UUID.
func (s *organizerService) GetByUUID(uuid string) (*dto.OrganizerResponse, error) {
	org, err := s.orgRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("organizer not found")
		}
		logger.Log.Errorf("failed to find organizer by uuid %s: %v", uuid, err)
		return nil, errors.New("failed to retrieve organizer")
	}

	return s.toOrganizerResponse(org), nil
}

// GetByUserID retrieves an organizer profile by the associated user ID.
func (s *organizerService) GetByUserID(userID uint64) (*dto.OrganizerResponse, error) {
	org, err := s.orgRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("organizer not found")
		}
		logger.Log.Errorf("failed to find organizer by user_id %d: %v", userID, err)
		return nil, errors.New("failed to retrieve organizer")
	}

	return s.toOrganizerResponse(org), nil
}

// Update modifies an organizer's profile fields after verifying ownership.
func (s *organizerService) Update(userID uint64, req dto.OrganizerUpdateRequest) (*dto.OrganizerResponse, error) {
	org, err := s.orgRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("organizer not found")
		}
		logger.Log.Errorf("failed to find organizer by user_id %d: %v", userID, err)
		return nil, errors.New("failed to retrieve organizer")
	}

	// Apply updates for non-empty fields
	if req.OrganizationName != "" {
		org.OrganizationName = req.OrganizationName
	}
	if req.Description != "" {
		org.Description = req.Description
	}
	if req.InstagramURL != "" {
		org.InstagramURL = req.InstagramURL
	}
	if req.WebsiteURL != "" {
		org.WebsiteURL = req.WebsiteURL
	}

	if err := s.orgRepo.Update(org); err != nil {
		logger.Log.Errorf("failed to update organizer %d: %v", org.ID, err)
		return nil, errors.New("failed to update organizer profile")
	}

	return s.toOrganizerResponse(org), nil
}

// List returns a paginated list of organizers with optional filters (admin use).
func (s *organizerService) List(p pagination.Params, filters map[string]string) ([]dto.OrganizerResponse, int64, error) {
	orgs, total, err := s.orgRepo.List(p, filters)
	if err != nil {
		logger.Log.Errorf("failed to list organizers: %v", err)
		return nil, 0, errors.New("failed to retrieve organizers")
	}

	responses := make([]dto.OrganizerResponse, 0, len(orgs))
	for _, org := range orgs {
		responses = append(responses, *s.toOrganizerResponse(&org))
	}

	return responses, total, nil
}

// Approve sets an organizer's verification status to approved.
func (s *organizerService) Approve(uuid string) error {
	org, err := s.orgRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("organizer not found")
		}
		logger.Log.Errorf("failed to find organizer by uuid %s: %v", uuid, err)
		return errors.New("failed to retrieve organizer")
	}

	if org.VerificationStatus == constants.VerificationApproved {
		return errors.New("organizer is already approved")
	}

	org.VerificationStatus = constants.VerificationApproved
	if err := s.orgRepo.Update(org); err != nil {
		logger.Log.Errorf("failed to approve organizer %s: %v", uuid, err)
		return errors.New("failed to approve organizer")
	}

	return nil
}

// Reject sets an organizer's verification status to rejected.
func (s *organizerService) Reject(uuid string) error {
	org, err := s.orgRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("organizer not found")
		}
		logger.Log.Errorf("failed to find organizer by uuid %s: %v", uuid, err)
		return errors.New("failed to retrieve organizer")
	}

	if org.VerificationStatus == constants.VerificationRejected {
		return errors.New("organizer is already rejected")
	}

	org.VerificationStatus = constants.VerificationRejected
	if err := s.orgRepo.Update(org); err != nil {
		logger.Log.Errorf("failed to reject organizer %s: %v", uuid, err)
		return errors.New("failed to reject organizer")
	}

	return nil
}

// toOrganizerResponse converts an Organizer model to an OrganizerResponse DTO.
func (s *organizerService) toOrganizerResponse(o *models.Organizer) *dto.OrganizerResponse {
	resp := &dto.OrganizerResponse{
		UUID:               o.UUID,
		OrganizationName:   o.OrganizationName,
		Description:        o.Description,
		VerificationStatus: o.VerificationStatus,
		FraudStatus:        o.FraudStatus,
		InstagramURL:       o.InstagramURL,
		WebsiteURL:         o.WebsiteURL,
		CreatedAt:          o.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	// Fetch bank accounts for this organizer
	accounts, err := s.bankRepo.FindByOrganizerID(o.ID)
	if err == nil && len(accounts) > 0 {
		resp.BankAccounts = make([]dto.BankAccountResponse, 0, len(accounts))
		for _, ba := range accounts {
			bankName := ""
			if ba.Bank.ID > 0 {
				bankName = ba.Bank.BankName
			}
			resp.BankAccounts = append(resp.BankAccounts, dto.BankAccountResponse{
				UUID:              ba.UUID,
				BankName:          bankName,
				BankAccountName:   ba.BankAccountName,
				BankAccountNumber: ba.BankAccountNumber,
			})
		}
	}

	return resp
}
