package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// RefundRepository defines the interface for refund data access.
type RefundRepository interface {
	Create(r *models.Refund) error
	FindByUUID(uuid string) (*models.Refund, error)
	FindByID(id uint64) (*models.Refund, error)
	Update(r *models.Refund) error
	List(p pagination.Params, filters map[string]string) ([]models.Refund, int64, error)
}

type refundRepository struct {
	db *gorm.DB
}

// NewRefundRepository creates a new RefundRepository instance.
func NewRefundRepository(db *gorm.DB) RefundRepository {
	return &refundRepository{db: db}
}

// Create inserts a new refund record.
func (r *refundRepository) Create(refund *models.Refund) error {
	return r.db.Create(refund).Error
}

// FindByUUID finds a refund by public UUID.
func (r *refundRepository) FindByUUID(uuid string) (*models.Refund, error) {
	var refund models.Refund
	if err := r.db.Where("uuid = ?", uuid).First(&refund).Error; err != nil {
		return nil, err
	}
	return &refund, nil
}

// FindByID finds a refund by internal ID.
func (r *refundRepository) FindByID(id uint64) (*models.Refund, error) {
	var refund models.Refund
	if err := r.db.Where("id = ?", id).First(&refund).Error; err != nil {
		return nil, err
	}
	return &refund, nil
}

// Update saves changes to an existing refund record.
func (r *refundRepository) Update(refund *models.Refund) error {
	return r.db.Save(refund).Error
}

// List returns a paginated list of refunds with filter support.
// Supported filters: refund_status, transaction_id.
func (r *refundRepository) List(p pagination.Params, filters map[string]string) ([]models.Refund, int64, error) {
	var refunds []models.Refund
	var total int64

	query := r.db.Model(&models.Refund{})

	// Apply filters
	if v, ok := filters["refund_status"]; ok && v != "" {
		query = query.Where("refund_status = ?", v)
	}
	if v, ok := filters["transaction_id"]; ok && v != "" {
		query = query.Where("transaction_id = ?", v)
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
		Find(&refunds).Error; err != nil {
		return nil, 0, err
	}

	return refunds, total, nil
}
