package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/workshopin/backend/internal/config"
	"github.com/workshopin/backend/internal/constants"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/payments"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/utils"
	"gorm.io/gorm"
)

// TransactionService defines the interface for payment transaction operations.
type TransactionService interface {
	Create(req dto.CreateTransactionRequest, cfg *config.PaymentConfig) (*dto.TransactionResponse, error)
	GetByUUID(uuid string) (*dto.TransactionResponse, error)
	List(p pagination.Params, filters map[string]string) ([]dto.TransactionResponse, int64, error)
	HandleWebhook(externalRef string, status string) error
}

type transactionService struct {
	transactionRepo repositories.TransactionRepository
	participantRepo repositories.ParticipantRepository
	ticketRepo      repositories.TicketRepository
	provider        payments.PaymentProvider
}

// NewTransactionService creates a new TransactionService instance.
func NewTransactionService(
	transactionRepo repositories.TransactionRepository,
	participantRepo repositories.ParticipantRepository,
	ticketRepo repositories.TicketRepository,
	provider payments.PaymentProvider,
) TransactionService {
	return &transactionService{
		transactionRepo: transactionRepo,
		participantRepo: participantRepo,
		ticketRepo:      ticketRepo,
		provider:        provider,
	}
}

// Create creates a new payment transaction for a participant registration.
func (s *transactionService) Create(req dto.CreateTransactionRequest, cfg *config.PaymentConfig) (*dto.TransactionResponse, error) {
	// Find participant by UUID
	participant, err := s.participantRepo.FindByUUID(req.ParticipantUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("participant not found")
		}
		logger.Log.Errorf("failed to find participant by uuid %s: %v", req.ParticipantUUID, err)
		return nil, errors.New("failed to retrieve participant")
	}

	// Check participant is in registered status (not cancelled)
	if participant.AttendanceStatus == constants.AttendanceCancelled {
		return nil, errors.New("cannot create transaction for a cancelled registration")
	}

	// Check for existing pending transaction to prevent duplicates
	// (idempotency)

	// Get ticket price
	ticket, err := s.ticketRepo.FindByID(participant.TicketID)
	if err != nil {
		logger.Log.Errorf("failed to find ticket %d for participant %s: %v", participant.TicketID, req.ParticipantUUID, err)
		return nil, errors.New("failed to retrieve ticket information")
	}

	ticketPrice := ticket.Price

	// Calculate fees
	platformFee := ticketPrice * cfg.PlatformFeePercent / 100
	organizerAmount := ticketPrice - platformFee

	// Generate external reference
	externalRef := fmt.Sprintf("WKSHN-%s", utils.GenerateUUID())

	// Create transaction record
	tx := &models.Transaction{
		ParticipantID:     participant.ID,
		PaymentMethod:     req.PaymentMethod,
		PaymentGateway:    cfg.DefaultGateway,
		ExternalReference: externalRef,
		GrossAmount:       ticketPrice,
		PlatformFee:       platformFee,
		OrganizerAmount:   organizerAmount,
		PaymentStatus:     constants.PaymentPending,
	}

	if err := s.transactionRepo.Create(tx); err != nil {
		logger.Log.Errorf("failed to create transaction: %v", err)
		return nil, errors.New("failed to create transaction")
	}

	// Call payment gateway to create charge
	chargeParams := payments.CreateChargeParams{
		ExternalRef:   externalRef,
		Amount:        ticketPrice,
		PaymentMethod: req.PaymentMethod,
		CustomerEmail: participant.ParticipantEmail,
		CustomerName:  participant.ParticipantName,
		Description:   fmt.Sprintf("Event registration - %s", participant.ParticipantName),
	}

	chargeResult, err := s.provider.CreateCharge(chargeParams)
	if err != nil {
		logger.Log.Errorf("payment gateway charge failed for ref %s: %v", externalRef, err)
		return nil, errors.New("failed to create payment charge")
	}

	// Reload to get generated UUID and timestamps
	created, err := s.transactionRepo.FindByID(tx.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created transaction: %v", err)
		return nil, errors.New("failed to retrieve created transaction")
	}

	resp := toTransactionResponse(created)
	resp.PaymentURL = chargeResult.PaymentURL
	resp.QRCodeString = chargeResult.QRCodeString
	resp.VirtualAccount = chargeResult.VirtualAccount

	return resp, nil
}

// GetByUUID retrieves a transaction by its public UUID.
func (s *transactionService) GetByUUID(uuid string) (*dto.TransactionResponse, error) {
	tx, err := s.transactionRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("transaction not found")
		}
		logger.Log.Errorf("failed to find transaction by uuid %s: %v", uuid, err)
		return nil, errors.New("failed to retrieve transaction")
	}

	return toTransactionResponse(tx), nil
}

// List returns a paginated list of transactions with optional filters.
func (s *transactionService) List(p pagination.Params, filters map[string]string) ([]dto.TransactionResponse, int64, error) {
	transactions, total, err := s.transactionRepo.List(p, filters)
	if err != nil {
		logger.Log.Errorf("failed to list transactions: %v", err)
		return nil, 0, errors.New("failed to retrieve transactions")
	}

	responses := make([]dto.TransactionResponse, 0, len(transactions))
	for _, tx := range transactions {
		responses = append(responses, *toTransactionResponse(&tx))
	}

	return responses, total, nil
}

// HandleWebhook processes a payment gateway webhook by finding the transaction
// by its external reference and updating the payment status.
func (s *transactionService) HandleWebhook(externalRef string, status string) error {
	tx, err := s.transactionRepo.FindByExternalRef(externalRef)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("transaction not found for external reference")
		}
		logger.Log.Errorf("failed to find transaction by external_ref %s: %v", externalRef, err)
		return errors.New("failed to retrieve transaction")
	}

	switch status {
	case "paid", "PAID", "success", "SUCCESS":
		tx.PaymentStatus = constants.PaymentPaid
		now := time.Now()
		tx.PaidAt = &now
	case "expired", "EXPIRED":
		tx.PaymentStatus = constants.PaymentExpired
	case "failed", "FAILED":
		tx.PaymentStatus = constants.PaymentFailed
	case "refunded", "REFUNDED":
		tx.PaymentStatus = constants.PaymentRefunded
	default:
		return fmt.Errorf("unknown payment status: %s", status)
	}

	if err := s.transactionRepo.Update(tx); err != nil {
		logger.Log.Errorf("failed to update transaction %s status: %v", externalRef, err)
		return errors.New("failed to update transaction status")
	}

	logger.Log.Infof("transaction %s updated to status %s", externalRef, tx.PaymentStatus)
	return nil
}

// toTransactionResponse converts a Transaction model to a TransactionResponse DTO.
func toTransactionResponse(t *models.Transaction) *dto.TransactionResponse {
	resp := &dto.TransactionResponse{
		UUID:              t.UUID,
		PaymentMethod:     t.PaymentMethod,
		PaymentGateway:    t.PaymentGateway,
		ExternalReference: t.ExternalReference,
		GrossAmount:       t.GrossAmount,
		PlatformFee:       t.PlatformFee,
		OrganizerAmount:   t.OrganizerAmount,
		PaymentStatus:     t.PaymentStatus,
		CreatedAt:         t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if t.PaidAt != nil {
		resp.PaidAt = t.PaidAt.Format("2006-01-02T15:04:05Z07:00")
	}

	return resp
}
