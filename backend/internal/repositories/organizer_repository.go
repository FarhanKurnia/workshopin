package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// OrganizerRepository defines the interface for organizer data access.
type OrganizerRepository interface {
	Create(org *models.Organizer) error
	FindByUUID(uuid string) (*models.Organizer, error)
	FindByUserID(userID uint64) (*models.Organizer, error)
	FindByID(id uint64) (*models.Organizer, error)
	Update(org *models.Organizer) error
	List(p pagination.Params, filters map[string]string) ([]models.Organizer, int64, error)
}

type organizerRepository struct {
	db *gorm.DB
}

// NewOrganizerRepository creates a new OrganizerRepository instance.
func NewOrganizerRepository(db *gorm.DB) OrganizerRepository {
	return &organizerRepository{db: db}
}

// Create inserts a new organizer record.
func (r *organizerRepository) Create(org *models.Organizer) error {
	return r.db.Create(org).Error
}

// FindByUUID finds an organizer by public UUID.
func (r *organizerRepository) FindByUUID(uuid string) (*models.Organizer, error) {
	var org models.Organizer
	if err := r.db.Where("uuid = ?", uuid).First(&org).Error; err != nil {
		return nil, err
	}
	return &org, nil
}

// FindByUserID finds an organizer by the associated user ID.
func (r *organizerRepository) FindByUserID(userID uint64) (*models.Organizer, error) {
	var org models.Organizer
	if err := r.db.Where("user_id = ?", userID).First(&org).Error; err != nil {
		return nil, err
	}
	return &org, nil
}

// FindByID finds an organizer by internal ID.
func (r *organizerRepository) FindByID(id uint64) (*models.Organizer, error) {
	var org models.Organizer
	if err := r.db.Where("id = ?", id).First(&org).Error; err != nil {
		return nil, err
	}
	return &org, nil
}

// Update saves changes to an existing organizer record.
func (r *organizerRepository) Update(org *models.Organizer) error {
	return r.db.Save(org).Error
}

// List returns a paginated list of organizers with filter support.
// Supported filters: verification_status, fraud_status.
func (r *organizerRepository) List(p pagination.Params, filters map[string]string) ([]models.Organizer, int64, error) {
	var organizers []models.Organizer
	var total int64

	query := r.db.Model(&models.Organizer{})

	// Apply filters
	if v, ok := filters["verification_status"]; ok && v != "" {
		query = query.Where("verification_status = ?", v)
	}
	if v, ok := filters["fraud_status"]; ok && v != "" {
		query = query.Where("fraud_status = ?", v)
	}

	// Apply search on organization name
	if p.Search != "" {
		query = query.Where("organization_name LIKE ?", fmt.Sprintf("%%%s%%", p.Search))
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
		Find(&organizers).Error; err != nil {
		return nil, 0, err
	}

	return organizers, total, nil
}
