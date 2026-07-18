package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// ParticipantRepository defines the interface for participant data access.
type ParticipantRepository interface {
	Create(participant *models.Participant) error
	FindByUUID(uuid string) (*models.Participant, error)
	FindByID(id uint64) (*models.Participant, error)
	Update(participant *models.Participant) error
	FindByEventID(eventID uint64, p pagination.Params) ([]models.Participant, int64, error)
	FindByUserAndEvent(userID, eventID uint64) (*models.Participant, error)
	FindByUserID(userID uint64, p pagination.Params) ([]models.Participant, int64, error)
}

type participantRepository struct {
	db *gorm.DB
}

// NewParticipantRepository creates a new ParticipantRepository instance.
func NewParticipantRepository(db *gorm.DB) ParticipantRepository {
	return &participantRepository{db: db}
}

// Create inserts a new participant record.
func (r *participantRepository) Create(participant *models.Participant) error {
	return r.db.Create(participant).Error
}

// FindByUUID finds a participant by public UUID.
func (r *participantRepository) FindByUUID(uuid string) (*models.Participant, error) {
	var participant models.Participant
	if err := r.db.Where("uuid = ?", uuid).First(&participant).Error; err != nil {
		return nil, err
	}
	return &participant, nil
}

// FindByID finds a participant by internal ID.
func (r *participantRepository) FindByID(id uint64) (*models.Participant, error) {
	var participant models.Participant
	if err := r.db.Where("id = ?", id).First(&participant).Error; err != nil {
		return nil, err
	}
	return &participant, nil
}

// Update saves changes to an existing participant record.
func (r *participantRepository) Update(participant *models.Participant) error {
	return r.db.Save(participant).Error
}

// FindByEventID returns a paginated list of participants for a given event.
func (r *participantRepository) FindByEventID(eventID uint64, p pagination.Params) ([]models.Participant, int64, error) {
	var participants []models.Participant
	var total int64

	query := r.db.Model(&models.Participant{}).Where("event_id = ?", eventID)

	// Apply search on participant name or email
	if p.Search != "" {
		query = query.Where("participant_name LIKE ? OR participant_email LIKE ?",
			fmt.Sprintf("%%%s%%", p.Search),
			fmt.Sprintf("%%%s%%", p.Search))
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
		Find(&participants).Error; err != nil {
		return nil, 0, err
	}

	return participants, total, nil
}

// FindByUserAndEvent finds a participant by user ID and event ID combination.
func (r *participantRepository) FindByUserAndEvent(userID, eventID uint64) (*models.Participant, error) {
	var participant models.Participant
	if err := r.db.Where("user_id = ? AND event_id = ?", userID, eventID).First(&participant).Error; err != nil {
		return nil, err
	}
	return &participant, nil
}

// FindByUserID returns paginated participants (with preloaded events) for a given user.
func (r *participantRepository) FindByUserID(userID uint64, p pagination.Params) ([]models.Participant, int64, error) {
	var participants []models.Participant
	var total int64

	query := r.db.Model(&models.Participant{}).Where("user_id = ? AND attendance_status != ?", userID, "cancelled")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortColumn := p.Sort
	if sortColumn == "" {
		sortColumn = "created_at"
	}
	orderClause := fmt.Sprintf("%s %s", sortColumn, p.Order)

	if err := r.db.Preload("Event").Preload("Event.Organizer").Preload("Event.Category").Preload("Ticket").
		Where("user_id = ? AND attendance_status != ?", userID, "cancelled").
		Order(orderClause).
		Offset(pagination.GetOffset(p)).
		Limit(p.PageSize).
		Find(&participants).Error; err != nil {
		return nil, 0, err
	}

	return participants, total, nil
}
