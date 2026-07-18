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

// RefundService defines the interface for refund operations.
type RefundService interface {
	Request(userID uint64, req dto.RefundRequest) (*dto.RefundResponse, error)
	GetByUUID(uuid string) (*dto.RefundResponse, error)
	List(p pagination.Params, filters map[string]string) ([]dto.RefundResponse, int64, error)
	Approve(uuid string) error
	Reject(uuid string) error
}

type refundService struct {
	refundRepo       repositories.RefundRepository
	transactionRepo  repositories.TransactionRepository
}

// NewRefundService creates a new RefundService instance.
func NewRefundService(
	refundRepo repositories.RefundRepository,
	transactionRepo repositories.TransactionRepository,
) RefundService {
	return &refundService{
		refundRepo:      refundRepo,
		transactionRepo: transactionRepo,
	}
}

// Request creates a new refund request for a transaction.
func (s *refundService) Request(userID uint64, req dto.RefundRequest) (*dto.RefundResponse, error) {
	// Find the transaction by UUID
	tx, err := s.transactionRepo.FindByUUID(req.TransactionUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("transaction not found")
		}
		logger.Log.Errorf("failed to find transaction by uuid %s: %v", req.TransactionUUID, err)
		return nil, errors.New("failed to retrieve transaction")
	}

	// Verify the transaction belongs to the user (through participant)
	// The transaction's participant should belong to the requesting user
	if tx.Participant.UserID != 0 && tx.Participant.UserID != userID {
		return nil, errors.New("you do not have permission to request a refund for this transaction")
	}

	// Verify transaction is in a refundable state
	if tx.PaymentStatus != constants.PaymentPaid {
		return nil, errors.New("only paid transactions can be refunded")
	}

	// Create refund
	now := time.Now()
	refund := &models.Refund{
		TransactionID:  tx.ID,
		RefundReason:   req.RefundReason,
		RefundStatus:   constants.RefundPending,
		RefundedAmount: tx.GrossAmount,
		RequestedAt:    &now,
	}

	if err := s.refundRepo.Create(refund); err != nil {
		logger.Log.Errorf("failed to create refund: %v", err)
		return nil, errors.New("failed to create refund request")
	}

	// Reload to get generated UUID and timestamps
	created, err := s.refundRepo.FindByID(refund.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created refund: %v", err)
		return nil, errors.New("failed to retrieve refund request")
	}

	return toRefundResponse(created), nil
}

// GetByUUID retrieves a refund by its public UUID.
func (s *refundService) GetByUUID(uuid string) (*dto.RefundResponse, error) {
	refund, err := s.refundRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("refund not found")
		}
		logger.Log.Errorf("failed to find refund by uuid %s: %v", uuid, err)
		return nil, errors.New("failed to retrieve refund")
	}

	return toRefundResponse(refund), nil
}

// List returns a paginated list of refunds with optional filters.
func (s *refundService) List(p pagination.Params, filters map[string]string) ([]dto.RefundResponse, int64, error) {
	refunds, total, err := s.refundRepo.List(p, filters)
	if err != nil {
		logger.Log.Errorf("failed to list refunds: %v", err)
		return nil, 0, errors.New("failed to retrieve refunds")
	}

	responses := make([]dto.RefundResponse, 0, len(refunds))
	for _, refund := range refunds {
		responses = append(responses, *toRefundResponse(&refund))
	}

	return responses, total, nil
}

// Approve sets a refund's status to approved.
func (s *refundService) Approve(uuid string) error {
	refund, err := s.refundRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("refund not found")
		}
		logger.Log.Errorf("failed to find refund by uuid %s: %v", uuid, err)
		return errors.New("failed to retrieve refund")
	}

	if refund.RefundStatus != constants.RefundPending {
		return errors.New("only pending refunds can be approved")
	}

	refund.RefundStatus = constants.RefundApproved
	if err := s.refundRepo.Update(refund); err != nil {
		logger.Log.Errorf("failed to approve refund %s: %v", uuid, err)
		return errors.New("failed to approve refund")
	}

	return nil
}

// Reject sets a refund's status to rejected.
func (s *refundService) Reject(uuid string) error {
	refund, err := s.refundRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("refund not found")
		}
		logger.Log.Errorf("failed to find refund by uuid %s: %v", uuid, err)
		return errors.New("failed to retrieve refund")
	}

	if refund.RefundStatus != constants.RefundPending {
		return errors.New("only pending refunds can be rejected")
	}

	refund.RefundStatus = constants.RefundRejected
	if err := s.refundRepo.Update(refund); err != nil {
		logger.Log.Errorf("failed to reject refund %s: %v", uuid, err)
		return errors.New("failed to reject refund")
	}

	return nil
}

// toRefundResponse converts a Refund model to a RefundResponse DTO.
func toRefundResponse(r *models.Refund) *dto.RefundResponse {
	resp := &dto.RefundResponse{
		UUID:           r.UUID,
		RefundReason:   r.RefundReason,
		RefundStatus:   r.RefundStatus,
		RefundedAmount: r.RefundedAmount,
		CreatedAt:      r.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if r.RequestedAt != nil {
		resp.RequestedAt = r.RequestedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if r.RefundedAt != nil {
		resp.RefundedAt = r.RefundedAt.Format("2006-01-02T15:04:05Z07:00")
	}

	return resp
}
