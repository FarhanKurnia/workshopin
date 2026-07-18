package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// TransactionRepository defines the interface for transaction data access.
type TransactionRepository interface {
	Create(tx *models.Transaction) error
	FindByUUID(uuid string) (*models.Transaction, error)
	FindByID(id uint64) (*models.Transaction, error)
	Update(tx *models.Transaction) error
	List(p pagination.Params, filters map[string]string) ([]models.Transaction, int64, error)
	FindByExternalRef(ref string) (*models.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

// NewTransactionRepository creates a new TransactionRepository instance.
func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

// Create inserts a new transaction record.
func (r *transactionRepository) Create(tx *models.Transaction) error {
	return r.db.Create(tx).Error
}

// FindByUUID finds a transaction by public UUID.
func (r *transactionRepository) FindByUUID(uuid string) (*models.Transaction, error) {
	var tx models.Transaction
	if err := r.db.Where("uuid = ?", uuid).First(&tx).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

// FindByID finds a transaction by internal ID.
func (r *transactionRepository) FindByID(id uint64) (*models.Transaction, error) {
	var tx models.Transaction
	if err := r.db.Where("id = ?", id).First(&tx).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

// Update saves changes to an existing transaction record.
func (r *transactionRepository) Update(tx *models.Transaction) error {
	return r.db.Save(tx).Error
}

// List returns a paginated list of transactions with filter support.
// Supported filters: payment_status, participant_id.
func (r *transactionRepository) List(p pagination.Params, filters map[string]string) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	query := r.db.Model(&models.Transaction{})

	// Apply filters
	if v, ok := filters["payment_status"]; ok && v != "" {
		query = query.Where("payment_status = ?", v)
	}
	if v, ok := filters["participant_id"]; ok && v != "" {
		query = query.Where("participant_id = ?", v)
	}

	// Apply search on external reference
	if p.Search != "" {
		query = query.Where("external_reference LIKE ?", fmt.Sprintf("%%%s%%", p.Search))
	}

	// Count total matching records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting, offset, and limit
	sortColumn := p.Sort
	if sortColumn == "" {
		sortColumn = "created_at"
	}
	orderClause := fmt.Sprintf("%s %s", sortColumn, p.Order)

	if err := query.Order(orderClause).
		Offset(pagination.GetOffset(p)).
		Limit(p.PageSize).
		Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// FindByExternalRef finds a transaction by its external payment gateway reference.
func (r *transactionRepository) FindByExternalRef(ref string) (*models.Transaction, error) {
	var tx models.Transaction
	if err := r.db.Where("external_reference = ?", ref).First(&tx).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}
