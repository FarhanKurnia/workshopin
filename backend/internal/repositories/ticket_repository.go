package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// TicketRepository defines the interface for ticket data access.
type TicketRepository interface {
	Create(ticket *models.Ticket) error
	FindByUUID(uuid string) (*models.Ticket, error)
	FindByID(id uint64) (*models.Ticket, error)
	Update(ticket *models.Ticket) error
	FindByEventID(eventID uint64, p pagination.Params) ([]models.Ticket, int64, error)
}

type ticketRepository struct {
	db *gorm.DB
}

// NewTicketRepository creates a new TicketRepository instance.
func NewTicketRepository(db *gorm.DB) TicketRepository {
	return &ticketRepository{db: db}
}

// Create inserts a new ticket record.
func (r *ticketRepository) Create(ticket *models.Ticket) error {
	return r.db.Create(ticket).Error
}

// FindByUUID finds a ticket by public UUID.
func (r *ticketRepository) FindByUUID(uuid string) (*models.Ticket, error) {
	var ticket models.Ticket
	if err := r.db.Where("uuid = ?", uuid).First(&ticket).Error; err != nil {
		return nil, err
	}
	return &ticket, nil
}

// FindByID finds a ticket by internal ID.
func (r *ticketRepository) FindByID(id uint64) (*models.Ticket, error) {
	var ticket models.Ticket
	if err := r.db.Where("id = ?", id).First(&ticket).Error; err != nil {
		return nil, err
	}
	return &ticket, nil
}

// Update saves changes to an existing ticket record.
func (r *ticketRepository) Update(ticket *models.Ticket) error {
	return r.db.Save(ticket).Error
}

// FindByEventID returns a paginated list of tickets for a given event.
func (r *ticketRepository) FindByEventID(eventID uint64, p pagination.Params) ([]models.Ticket, int64, error) {
	var tickets []models.Ticket
	var total int64

	query := r.db.Model(&models.Ticket{}).Where("event_id = ?", eventID)

	// Apply search on ticket name
	if p.Search != "" {
		query = query.Where("name LIKE ?", fmt.Sprintf("%%%s%%", p.Search))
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
