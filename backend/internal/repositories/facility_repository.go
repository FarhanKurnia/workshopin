package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// FacilityRepository defines the interface for facility data access.
type FacilityRepository interface {
	Create(facility *models.Facility) error
	FindByID(id uint64) (*models.Facility, error)
	FindByUUID(uuid string) (*models.Facility, error)
	FindByUUIDs(uuids []string) ([]models.Facility, error)
	List(p pagination.Params) ([]models.Facility, int64, error)
	FindIDsByEventID(eventID uint64) ([]uint64, error)
	ReplaceEventFacilities(eventID uint64, facilityIDs []uint64) error
	FindFacilitiesByEventID(eventID uint64) ([]models.Facility, error)
}

type facilityRepository struct {
	db *gorm.DB
}

// NewFacilityRepository creates a new FacilityRepository instance.
func NewFacilityRepository(db *gorm.DB) FacilityRepository {
	return &facilityRepository{db: db}
}

// Create inserts a new facility record.
func (r *facilityRepository) Create(facility *models.Facility) error {
	return r.db.Create(facility).Error
}

// FindByID finds a facility by internal ID.
func (r *facilityRepository) FindByID(id uint64) (*models.Facility, error) {
	var facility models.Facility
	if err := r.db.Where("id = ?", id).First(&facility).Error; err != nil {
		return nil, err
	}
	return &facility, nil
}

// FindByUUID finds a facility by public UUID.
func (r *facilityRepository) FindByUUID(uuid string) (*models.Facility, error) {
	var facility models.Facility
	if err := r.db.Where("uuid = ?", uuid).First(&facility).Error; err != nil {
		return nil, err
	}
	return &facility, nil
}

// FindByUUIDs finds multiple facilities by their UUIDs.
func (r *facilityRepository) FindByUUIDs(uuids []string) ([]models.Facility, error) {
	var facilities []models.Facility
	if len(uuids) == 0 {
		return facilities, nil
	}
	if err := r.db.Where("uuid IN ?", uuids).Find(&facilities).Error; err != nil {
		return nil, err
	}
	return facilities, nil
}

// List returns a paginated list of facilities with search support.
func (r *facilityRepository) List(p pagination.Params) ([]models.Facility, int64, error) {
	var facilities []models.Facility
	var total int64

	query := r.db.Model(&models.Facility{})

	if p.Search != "" {
		query = query.Where("facility_name LIKE ?", fmt.Sprintf("%%%s%%", p.Search))
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortColumn := p.Sort
	if sortColumn == "" {
		sortColumn = "created_at"
	}
	orderClause := fmt.Sprintf("%s %s", sortColumn, p.Order)

	if err := query.Order(orderClause).
		Offset(pagination.GetOffset(p)).
		Limit(p.PageSize).
		Find(&facilities).Error; err != nil {
		return nil, 0, err
	}

	return facilities, total, nil
}

// FindIDsByEventID returns facility IDs associated with an event.
func (r *facilityRepository) FindIDsByEventID(eventID uint64) ([]uint64, error) {
	var ids []uint64
	if err := r.db.Model(&models.EventFacility{}).
		Where("event_id = ?", eventID).
		Pluck("facility_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// ReplaceEventFacilities removes all existing event-facility links and creates new ones.
func (r *facilityRepository) ReplaceEventFacilities(eventID uint64, facilityIDs []uint64) error {
	// Remove existing links
	if err := r.db.Where("event_id = ?", eventID).Delete(&models.EventFacility{}).Error; err != nil {
		return err
	}

	// Create new links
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

// FindFacilitiesByEventID returns all facilities associated with an event.
func (r *facilityRepository) FindFacilitiesByEventID(eventID uint64) ([]models.Facility, error) {
	var facilities []models.Facility
	if err := r.db.Joins("JOIN event_facilities ON event_facilities.facility_id = facilities.id").
		Where("event_facilities.event_id = ?", eventID).
		Find(&facilities).Error; err != nil {
		return nil, err
	}
	return facilities, nil
}
