package models

import (
	"time"

	"gorm.io/gorm"
)

// Ticket represents a ticket tier for an event.
type Ticket struct {
	BaseModelWithSoftDelete
	EventID      uint64    `gorm:"not null;index" json:"event_id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Description  string    `gorm:"type:text" json:"description"`
	Price        float64   `gorm:"type:decimal(15,2);not null;default:0" json:"price"`
	Quantity     int       `gorm:"not null" json:"quantity"`
	SoldQuantity int       `gorm:"not null;default:0" json:"sold_quantity"`
	SalesStart   time.Time `gorm:"not null" json:"sales_start"`
	SalesEnd     time.Time `gorm:"not null" json:"sales_end"`
	UserInput    string    `gorm:"size:100" json:"user_input"`
	UserUpdate   string    `gorm:"size:100" json:"user_update"`

	// Relations
	Event Event `gorm:"foreignKey:EventID" json:"event,omitempty"`
}

// TableName specifies the database table name for Ticket.
func (Ticket) TableName() string {
	return "tickets"
}

// BeforeCreate generates a UUID before inserting a new record.
func (t *Ticket) BeforeCreate(tx *gorm.DB) error {
	t.ID = generateUUIDShort(tx)
	t.UUID = generateUUID()
	return nil
}
