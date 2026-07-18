package repositories

import (
	"github.com/workshopin/backend/internal/models"
	"gorm.io/gorm"
)

// SettlementItemRepository defines the interface for settlement item data access.
type SettlementItemRepository interface {
	Create(item *models.SettlementItem) error
	FindBySettlementID(settlementID uint64) ([]models.SettlementItem, error)
}

type settlementItemRepository struct {
	db *gorm.DB
}

// NewSettlementItemRepository creates a new SettlementItemRepository instance.
func NewSettlementItemRepository(db *gorm.DB) SettlementItemRepository {
	return &settlementItemRepository{db: db}
}

// Create inserts a new settlement item record.
func (r *settlementItemRepository) Create(item *models.SettlementItem) error {
	return r.db.Create(item).Error
}

// FindBySettlementID returns all items belonging to a settlement.
func (r *settlementItemRepository) FindBySettlementID(settlementID uint64) ([]models.SettlementItem, error) {
	var items []models.SettlementItem
	if err := r.db.Where("settlement_id = ?", settlementID).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
