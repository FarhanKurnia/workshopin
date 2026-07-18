package models

import "gorm.io/gorm"

// Participant represents an event registration by a user.
type Participant struct {
	BaseModelWithSoftDelete
	UserID           uint64 `gorm:"not null;index" json:"user_id"`
	EventID          uint64 `gorm:"not null;index" json:"event_id"`
	TicketID         uint64 `gorm:"not null;index" json:"ticket_id"`
	ParticipantName  string `gorm:"size:100;not null" json:"participant_name"`
	ParticipantEmail string `gorm:"size:150;not null" json:"participant_email"`
	ParticipantPhone string `gorm:"size:20" json:"participant_phone"`
	AttendanceStatus string `gorm:"size:20;not null;default:registered" json:"attendance_status"` // registered, checked_in, cancelled
	UserInput        string `gorm:"size:100" json:"user_input"`
	UserUpdate       string `gorm:"size:100" json:"user_update"`

	// Relations
	User  User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Event Event  `gorm:"foreignKey:EventID" json:"event,omitempty"`
	Ticket Ticket `gorm:"foreignKey:TicketID" json:"ticket,omitempty"`
}

// TableName specifies the database table name for Participant.
func (Participant) TableName() string {
	return "participants"
}

// BeforeCreate generates a UUID before inserting a new record.
func (p *Participant) BeforeCreate(tx *gorm.DB) error {
	p.ID = generateUUIDShort(tx)
	p.UUID = generateUUID()
	return nil
}
