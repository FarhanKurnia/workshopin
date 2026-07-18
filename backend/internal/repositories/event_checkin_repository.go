package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// EventCheckinRepository defines the interface for event check-in data access.
type EventCheckinRepository interface {
	Create(checkin *models.EventCheckin) error
	FindByParticipantID(participantID uint64) (*models.EventCheckin, error)
	FindByEventID(eventID uint64, p pagination.Params) ([]models.EventCheckin, int64, error)
}

type eventCheckinRepository struct {
	db *gorm.DB
}

// NewEventCheckinRepository creates a new EventCheckinRepository instance.
func NewEventCheckinRepository(db *gorm.DB) EventCheckinRepository {
	return &eventCheckinRepository{db: db}
}

// Create inserts a new event check-in record.
func (r *eventCheckinRepository) Create(checkin *models.EventCheckin) error {
	return r.db.Create(checkin).Error
}

// FindByParticipantID finds a check-in record by participant ID.
func (r *eventCheckinRepository) FindByParticipantID(participantID uint64) (*models.EventCheckin, error) {
	var checkin models.EventCheckin
	if err := r.db.Where("participant_id = ?", participantID).First(&checkin).Error; err != nil {
		return nil, err
	}
	return &checkin, nil
}

// FindByEventID returns a paginated list of check-ins for a given event.
// It joins through participants to find check-ins belonging to a specific event.
func (r *eventCheckinRepository) FindByEventID(eventID uint64, p pagination.Params) ([]models.EventCheckin, int64, error) {
	var checkins []models.EventCheckin
	var total int64

	// Build query joining through participants table to filter by event
	query := r.db.Model(&models.EventCheckin{}).
		Joins("JOIN participants ON participants.id = event_checkins.participant_id").
		Where("participants.event_id = ?", eventID)

	// Count total matching records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting, offset, and limit
	sortColumn := p.Sort
	if sortColumn == "" {
		sortColumn = "event_checkins.created_at"
	} else {
		sortColumn = fmt.Sprintf("event_checkins.%s", sortColumn)
	}
	orderClause := fmt.Sprintf("%s %s", sortColumn, p.Order)

	if err := query.Order(orderClause).
		Offset(pagination.GetOffset(p)).
		Limit(p.PageSize).
		Find(&checkins).Error; err != nil {
		return nil, 0, err
	}

	return checkins, total, nil
}
