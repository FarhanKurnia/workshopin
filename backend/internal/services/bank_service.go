package services

import (
	"errors"

	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
)

// BankService defines the interface for bank operations.
type BankService interface {
	List() ([]dto.BankResponse, error)
}

type bankService struct {
	bankRepo repositories.BankRepository
}

// NewBankService creates a new BankService instance.
func NewBankService(bankRepo repositories.BankRepository) BankService {
	return &bankService{
		bankRepo: bankRepo,
	}
}

// List returns all supported banks.
func (s *bankService) List() ([]dto.BankResponse, error) {
	banks, err := s.bankRepo.List()
	if err != nil {
		logger.Log.Errorf("failed to list banks: %v", err)
		return nil, errors.New("failed to retrieve banks")
	}

	responses := make([]dto.BankResponse, 0, len(banks))
	for _, bank := range banks {
		responses = append(responses, dto.BankResponse{
			UUID:     bank.UUID,
			BankName: bank.BankName,
			KdBank:   bank.KdBank,
		})
	}

	return responses, nil
}
