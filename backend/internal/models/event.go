package models

import (
	"time"

	"gorm.io/gorm"
)

// Event represents a community event created by an organizer.
type Event struct {
	BaseModelWithSoftDelete
	CategoryID  uint64    `gorm:"not null;index" json:"category_id"`
	OrganizerID uint64    `gorm:"not null;index" json:"organizer_id"`
	Title       string    `gorm:"size:200;not null" json:"title"`
	Slug        string    `gorm:"size:250;not null;uniqueIndex" json:"slug"`
	Description string    `gorm:"type:text" json:"description"`
	EventType   string    `gorm:"size:20;not null" json:"event_type"` // online, offline, hybrid
	BannerURL   string    `gorm:"size:500" json:"banner_url"`
	Location    string    `gorm:"size:500" json:"location"`
	StartDate   time.Time `gorm:"not null" json:"start_date"`
	EndDate     time.Time `gorm:"not null" json:"end_date"`
	Quota       int       `gorm:"not null" json:"quota"`
	Visibility  string    `gorm:"size:20;not null;default:draft" json:"visibility"` // draft, published, completed, cancelled
	UserInput   string    `gorm:"size:100" json:"user_input"`
	UserUpdate  string    `gorm:"size:100" json:"user_update"`

	// payload fields for create/update operations (not stored in DB)
	CategoryUUID  string `gorm:"-" json:"category_uuid,ommitempty"`
	OrganizerUUID uint64 `gorm:"-" json:"organizer_uuid,ommitempty"`

	// Relations
	Organizer    Organizer     `gorm:"foreignKey:OrganizerID" json:"organizer,omitempty"`
	Category     Category      `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tickets      []Ticket      `gorm:"foreignKey:EventID" json:"tickets,omitempty"`
	Participants []Participant `gorm:"foreignKey:EventID" json:"participants,omitempty"`
	Facilities   []EventFacility `gorm:"foreignKey:EventID" json:"facilities,omitempty"`
}

// TableName specifies the database table name for Event.
func (Event) TableName() string {
	return "events"
}

// BeforeCreate generates a UUID before inserting a new record.
func (e *Event) BeforeCreate(tx *gorm.DB) error {
	e.ID = generateUUIDShort(tx)
	e.UUID = generateUUID()
	return nil
}
