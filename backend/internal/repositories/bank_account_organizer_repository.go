package repositories

import (
	"github.com/workshopin/backend/internal/models"
	"gorm.io/gorm"
)

// BankAccountOrganizerRepository defines the interface for organizer bank account data access.
type BankAccountOrganizerRepository interface {
	Create(ba *models.BankAccountOrganizer) error
	FindByOrganizerID(organizerID uint64) ([]models.BankAccountOrganizer, error)
	FindByID(id uint64) (*models.BankAccountOrganizer, error)
	Update(ba *models.BankAccountOrganizer) error
}

type bankAccountOrganizerRepository struct {
	db *gorm.DB
}

// NewBankAccountOrganizerRepository creates a new BankAccountOrganizerRepository instance.
func NewBankAccountOrganizerRepository(db *gorm.DB) BankAccountOrganizerRepository {
	return &bankAccountOrganizerRepository{db: db}
}

// Create inserts a new bank account record for an organizer.
func (r *bankAccountOrganizerRepository) Create(ba *models.BankAccountOrganizer) error {
	return r.db.Create(ba).Error
}

// FindByOrganizerID returns all bank accounts belonging to an organizer.
func (r *bankAccountOrganizerRepository) FindByOrganizerID(organizerID uint64) ([]models.BankAccountOrganizer, error) {
	var accounts []models.BankAccountOrganizer
	if err := r.db.Preload("Bank").Where("organizer_id = ?", organizerID).Find(&accounts).Error; err != nil {
		return nil, err
	}
	return accounts, nil
}

// FindByID finds a bank account by internal ID.
func (r *bankAccountOrganizerRepository) FindByID(id uint64) (*models.BankAccountOrganizer, error) {
	var account models.BankAccountOrganizer
	if err := r.db.Where("id = ?", id).First(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// Update saves changes to an existing bank account record.
func (r *bankAccountOrganizerRepository) Update(ba *models.BankAccountOrganizer) error {
	return r.db.Save(ba).Error
}
