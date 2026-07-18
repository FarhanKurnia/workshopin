package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// EventRepository defines the interface for event data access.
type EventRepository interface {
	Create(event *models.Event) error
	FindByUUID(uuid string) (*models.Event, error)
	FindBySlug(slug string) (*models.Event, error)
	FindByID(id uint64) (*models.Event, error)
	Update(event *models.Event) error
	UpdateVisibility(eventID uint64, visibility string) error
	List(p pagination.Params, filters map[string]string) ([]models.Event, int64, error)
	FindFacilitiesByEventID(eventID uint64) ([]models.Facility, error)
	ReplaceEventFacilities(eventID uint64, facilityIDs []uint64) error
	CountFreeEventsByOrganizerThisMonth(organizerID uint64) (int64, error)
}

type eventRepository struct {
	db *gorm.DB
}

// NewEventRepository creates a new EventRepository instance.
func NewEventRepository(db *gorm.DB) EventRepository {
	return &eventRepository{db: db}
}

// Create inserts a new event record.
func (r *eventRepository) Create(event *models.Event) error {
	return r.db.Create(event).Error
}

// FindByUUID finds an event by public UUID.
func (r *eventRepository) FindByUUID(uuid string) (*models.Event, error) {
	var event models.Event
	if err := r.db.Preload("Organizer").Preload("Category").Where("uuid = ?", uuid).First(&event).Error; err != nil {
		return nil, err
	}
	return &event, nil
}

// FindBySlug finds an event by its URL slug.
func (r *eventRepository) FindBySlug(slug string) (*models.Event, error) {
	var event models.Event
	if err := r.db.Where("slug = ?", slug).First(&event).Error; err != nil {
		return nil, err
	}
	return &event, nil
}

// FindByID finds an event by internal ID.
func (r *eventRepository) FindByID(id uint64) (*models.Event, error) {
	var event models.Event
	if err := r.db.Where("id = ?", id).First(&event).Error; err != nil {
		return nil, err
	}
	return &event, nil
}

// Update saves changes to an existing event record.
func (r *eventRepository) Update(event *models.Event) error {
	return r.db.Save(event).Error
}

// UpdateVisibility updates only the visibility field of an event.
func (r *eventRepository) UpdateVisibility(eventID uint64, visibility string) error {
	return r.db.Model(&models.Event{}).Where("id = ?", eventID).Update("visibility", visibility).Error
}

// List returns a paginated list of events with filter and search support.
// Supported filters: visibility, organizer_id, category_id, category_uuid, event_type.
func (r *eventRepository) List(p pagination.Params, filters map[string]string) ([]models.Event, int64, error) {
	var events []models.Event
	var total int64

	query := r.db.Model(&models.Event{})

	// Apply filters
	if v, ok := filters["visibility"]; ok && v != "" {
		query = query.Where("visibility = ?", v)
	}
	if v, ok := filters["organizer_id"]; ok && v != "" {
		query = query.Where("organizer_id = ?", v)
	}
	if v, ok := filters["category_id"]; ok && v != "" {
		query = query.Where("category_id = ?", v)
	}
	if v, ok := filters["event_type"]; ok && v != "" {
		query = query.Where("event_type = ?", v)
	}

	// Apply search on title
	if p.Search != "" {
		query = query.Where("title LIKE ?", fmt.Sprintf("%%%s%%", p.Search))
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

	if err := query.Preload("Organizer").Preload("Category").Preload("Tickets").
		Order(orderClause).
		Offset(pagination.GetOffset(p)).
		Limit(p.PageSize).
		Find(&events).Error; err != nil {
		return nil, 0, err
	}

	return events, total, nil
}

// FindFacilitiesByEventID returns all facilities for a given event through the join table.
func (r *eventRepository) FindFacilitiesByEventID(eventID uint64) ([]models.Facility, error) {
	var facilities []models.Facility
	if err := r.db.Joins("JOIN event_facilities ON event_facilities.facility_id = facilities.id").
		Where("event_facilities.event_id = ?", eventID).
		Find(&facilities).Error; err != nil {
		return nil, err
	}
	return facilities, nil
}

// ReplaceEventFacilities removes all existing event-facility links and creates new ones.
func (r *eventRepository) ReplaceEventFacilities(eventID uint64, facilityIDs []uint64) error {
	if err := r.db.Where("event_id = ?", eventID).Delete(&models.EventFacility{}).Error; err != nil {
		return err
	}

	for _, fid := range facilityIDs {
		ef := &models.EventFacility{
			EventID:    eventID,
			FacilityID: fid,
		}
		if err := r.db.Create(ef).Error; err != nil {
			return err
		}
	}

	return nil
}

// CountFreeEventsByOrganizerThisMonth counts published events in the current month
// where the organizer has only free tickets (all tickets price = 0).
// Only counts events that have at least one ticket.
func (r *eventRepository) CountFreeEventsByOrganizerThisMonth(organizerID uint64) (int64, error) {
	var count int64
	err := r.db.Model(&models.Event{}).
		Where("organizer_id = ? AND visibility = 'published' AND deleted_at IS NULL", organizerID).
		Where("YEAR(created_at) = YEAR(CURDATE()) AND MONTH(created_at) = MONTH(CURDATE())").
		Where("EXISTS (SELECT 1 FROM tickets WHERE tickets.event_id = events.id AND tickets.deleted_at IS NULL)").
		Where("NOT EXISTS (SELECT 1 FROM tickets WHERE tickets.event_id = events.id AND tickets.deleted_at IS NULL AND tickets.price > 0)").
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}