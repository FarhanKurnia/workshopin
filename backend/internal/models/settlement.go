package models

import (
	"time"

	"gorm.io/gorm"
)

// Settlement represents a payout to an organizer.
type Settlement struct {
	BaseModelWithSoftDelete
	OrganizerID      uint64     `gorm:"not null;index" json:"organizer_id"`
	Amount           float64    `gorm:"type:decimal(15,2);not null" json:"amount"`
	SettlementStatus string     `gorm:"size:20;not null;default:pending" json:"settlement_status"` // pending, processing, completed, held
	RequestedAt      *time.Time `json:"requested_at,omitempty"`
	SettledAt        *time.Time `json:"settled_at,omitempty"`
	UserInput        string     `gorm:"size:100" json:"user_input"`
	UserUpdate       string     `gorm:"size:100" json:"user_update"`

	// Relations
	Organizer      Organizer        `gorm:"foreignKey:OrganizerID" json:"organizer,omitempty"`
	SettlementItems []SettlementItem `gorm:"foreignKey:SettlementID" json:"settlement_items,omitempty"`
}

// TableName specifies the database table name for Settlement.
func (Settlement) TableName() string {
	return "settlements"
}

// BeforeCreate generates a UUID before inserting a new record.
func (s *Settlement) BeforeCreate(tx *gorm.DB) error {
	s.ID = generateUUIDShort(tx)
	s.UUID = generateUUID()
	return nil
}
