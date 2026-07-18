package models

import "gorm.io/gorm"

// Facility represents an amenity available at events (e.g. WiFi, Parking).
type Facility struct {
	BaseModelWithSoftDelete
	FacilityName string `gorm:"size:100;not null" json:"facility_name"`
	UserInput    string `gorm:"size:100" json:"user_input"`
	UserUpdate   string `gorm:"size:100" json:"user_update"`
}

// TableName specifies the database table name for Facility.
func (Facility) TableName() string {
	return "facilities"
}

// BeforeCreate generates a UUID before inserting a new record.
func (f *Facility) BeforeCreate(tx *gorm.DB) error {
	f.ID = generateUUIDShort(tx)
	f.UUID = generateUUID()
	return nil
}

// EventFacility is the join table linking events to facilities.
type EventFacility struct {
	BaseModelWithSoftDelete
	EventID    uint64   `gorm:"not null;index" json:"event_id"`
	FacilityID uint64   `gorm:"not null;index" json:"facility_id"`
	Event      Event    `gorm:"foreignKey:EventID" json:"event,omitempty"`
	Facility   Facility `gorm:"foreignKey:FacilityID" json:"facility,omitempty"`
}

// TableName specifies the database table name for EventFacility.
func (EventFacility) TableName() string {
	return "event_facilities"
}

// BeforeCreate generates a UUID before inserting a new record.
func (ef *EventFacility) BeforeCreate(tx *gorm.DB) error {
	ef.ID = generateUUIDShort(tx)
	ef.UUID = generateUUID()
	return nil
}
