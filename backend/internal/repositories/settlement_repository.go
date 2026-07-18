package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// SettlementRepository defines the interface for settlement data access.
type SettlementRepository interface {
	Create(s *models.Settlement) error
	FindByUUID(uuid string) (*models.Settlement, error)
	FindByID(id uint64) (*models.Settlement, error)
	Update(s *models.Settlement) error
	List(p pagination.Params, filters map[string]string) ([]models.Settlement, int64, error)
}

type settlementRepository struct {
	db *gorm.DB
}

// NewSettlementRepository creates a new SettlementRepository instance.
func NewSettlementRepository(db *gorm.DB) SettlementRepository {
	return &settlementRepository{db: db}
}

// Create inserts a new settlement record.
func (r *settlementRepository) Create(s *models.Settlement) error {
	return r.db.Create(s).Error
}

// FindByUUID finds a settlement by public UUID.
func (r *settlementRepository) FindByUUID(uuid string) (*models.Settlement, error) {
	var s models.Settlement
	if err := r.db.Where("uuid = ?", uuid).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// FindByID finds a settlement by internal ID.
func (r *settlementRepository) FindByID(id uint64) (*models.Settlement, error) {
	var s models.Settlement
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// Update saves changes to an existing settlement record.
func (r *settlementRepository) Update(s *models.Settlement) error {
	return r.db.Save(s).Error
}

// List returns a paginated list of settlements with filter support.
// Supported filters: organizer_id, settlement_status.
func (r *settlementRepository) List(p pagination.Params, filters map[string]string) ([]models.Settlement, int64, error) {
	var settlements []models.Settlement
	var total int64

	query := r.db.Model(&models.Settlement{})

	// Apply filters
	if v, ok := filters["organizer_id"]; ok && v != "" {
		query = query.Where("organizer_id = ?", v)
	}
	if v, ok := filters["settlement_status"]; ok && v != "" {
		query = query.Where("settlement_status = ?", v)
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
		Find(&settlements).Error; err != nil {
		return nil, 0, err
	}

	return settlements, total, nil
}
