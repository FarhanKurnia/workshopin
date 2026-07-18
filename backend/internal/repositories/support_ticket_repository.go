package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// SupportTicketRepository defines the interface for support ticket data access.
type SupportTicketRepository interface {
	Create(t *models.SupportTicket) error
	FindByUUID(uuid string) (*models.SupportTicket, error)
	FindByID(id uint64) (*models.SupportTicket, error)
	Update(t *models.SupportTicket) error
	List(p pagination.Params, filters map[string]string) ([]models.SupportTicket, int64, error)
}

type supportTicketRepository struct {
	db *gorm.DB
}

// NewSupportTicketRepository creates a new SupportTicketRepository instance.
func NewSupportTicketRepository(db *gorm.DB) SupportTicketRepository {
	return &supportTicketRepository{db: db}
}

// Create inserts a new support ticket record.
func (r *supportTicketRepository) Create(t *models.SupportTicket) error {
	return r.db.Create(t).Error
}

// FindByUUID finds a support ticket by public UUID.
func (r *supportTicketRepository) FindByUUID(uuid string) (*models.SupportTicket, error) {
	var t models.SupportTicket
	if err := r.db.Where("uuid = ?", uuid).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// FindByID finds a support ticket by internal ID.
func (r *supportTicketRepository) FindByID(id uint64) (*models.SupportTicket, error) {
	var t models.SupportTicket
	if err := r.db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// Update saves changes to an existing support ticket record.
func (r *supportTicketRepository) Update(t *models.SupportTicket) error {
	return r.db.Save(t).Error
}

// List returns a paginated list of support tickets with filter support.
// Supported filters: user_id, status, category.
func (r *supportTicketRepository) List(p pagination.Params, filters map[string]string) ([]models.SupportTicket, int64, error) {
	var tickets []models.SupportTicket
	var total int64

	query := r.db.Model(&models.SupportTicket{})

	// Apply filters
	if v, ok := filters["user_id"]; ok && v != "" {
		query = query.Where("user_id = ?", v)
	}
	if v, ok := filters["status"]; ok && v != "" {
		query = query.Where("status = ?", v)
	}
	if v, ok := filters["category"]; ok && v != "" {
		query = query.Where("category = ?", v)
	}

	// Apply search on subject
	if p.Search != "" {
		query = query.Where("subject LIKE ?", fmt.Sprintf("%%%s%%", p.Search))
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
		Find(&tickets).Error; err != nil {
		return nil, 0, err
	}

	return tickets, total, nil
}
