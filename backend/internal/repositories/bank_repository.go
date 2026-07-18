package repositories

import (
	"github.com/workshopin/backend/internal/models"
	"gorm.io/gorm"
)

// BankRepository defines the interface for bank data access.
type BankRepository interface {
	FindByID(id uint64) (*models.Bank, error)
	FindByUUID(uuid string) (*models.Bank, error)
	List() ([]models.Bank, error)
}

type bankRepository struct {
	db *gorm.DB
}

// NewBankRepository creates a new BankRepository instance.
func NewBankRepository(db *gorm.DB) BankRepository {
	return &bankRepository{db: db}
}

// FindByID finds a bank by internal ID.
func (r *bankRepository) FindByID(id uint64) (*models.Bank, error) {
	var bank models.Bank
	if err := r.db.Where("id = ?", id).First(&bank).Error; err != nil {
		return nil, err
	}
	return &bank, nil
}

// FindByUUID finds a bank by public UUID.
func (r *bankRepository) FindByUUID(uuid string) (*models.Bank, error) {
	var bank models.Bank
	if err := r.db.Where("uuid = ?", uuid).First(&bank).Error; err != nil {
		return nil, err
	}
	return &bank, nil
}

// List returns all banks ordered by name.
func (r *bankRepository) List() ([]models.Bank, error) {
	var banks []models.Bank
	if err := r.db.Order("bank_name ASC").Find(&banks).Error; err != nil {
		return nil, err
	}
	return banks, nil
}
