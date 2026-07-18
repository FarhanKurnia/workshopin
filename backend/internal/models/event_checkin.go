package models

import (
	"time"

	"gorm.io/gorm"
)

// EventCheckin represents a check-in record for a participant at an event.
type EventCheckin struct {
	BaseModel
	ParticipantID uint64    `gorm:"not null;index" json:"participant_id"`
	CheckedInAt   time.Time `gorm:"not null" json:"checked_in_at"`
	UserInput     string    `gorm:"size:100" json:"user_input"`
	UserUpdate    string    `gorm:"size:100" json:"user_update"`

	// Relations
	Participant Participant `gorm:"foreignKey:ParticipantID" json:"participant,omitempty"`
}

// TableName specifies the database table name for EventCheckin.
func (EventCheckin) TableName() string {
	return "event_checkins"
}

// BeforeCreate generates a UUID before inserting a new record.
func (ec *EventCheckin) BeforeCreate(tx *gorm.DB) error {
	ec.ID = generateUUIDShort(tx)
	ec.UUID = generateUUID()
	return nil
}
