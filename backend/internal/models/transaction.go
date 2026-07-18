package models

import (
	"time"

	"gorm.io/gorm"
)

// Transaction represents a payment transaction for an event registration.
type Transaction struct {
	BaseModelWithSoftDelete
	ParticipantID     uint64     `gorm:"not null;index" json:"participant_id"`
	PaymentMethod     string     `gorm:"size:20;not null" json:"payment_method"`     // qris, va, ewallet, credit_card
	PaymentGateway    string     `gorm:"size:20;not null" json:"payment_gateway"`    // xendit, midtrans
	ExternalReference string     `gorm:"size:100;not null;uniqueIndex" json:"external_reference"`
	GrossAmount       float64    `gorm:"type:decimal(15,2);not null" json:"gross_amount"`
	PlatformFee       float64    `gorm:"type:decimal(15,2);not null;default:0" json:"platform_fee"`
	OrganizerAmount   float64    `gorm:"type:decimal(15,2);not null;default:0" json:"organizer_amount"`
	PaymentStatus     string     `gorm:"size:20;not null;default:pending" json:"payment_status"` // pending, paid, expired, failed, refunded
	PaidAt            *time.Time `json:"paid_at,omitempty"`
	UserInput         string     `gorm:"size:100" json:"user_input"`
	UserUpdate        string     `gorm:"size:100" json:"user_update"`

	// Relations
	Participant Participant `gorm:"foreignKey:ParticipantID" json:"participant,omitempty"`
}

// TableName specifies the database table name for Transaction.
func (Transaction) TableName() string {
	return "transactions"
}

// BeforeCreate generates a UUID before inserting a new record.
func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	t.ID = generateUUIDShort(tx)
	t.UUID = generateUUID()
	return nil
}
