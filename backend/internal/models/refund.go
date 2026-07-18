package models

import (
	"time"

	"gorm.io/gorm"
)

// Refund represents a refund request for a transaction.
type Refund struct {
	BaseModelWithSoftDelete
	TransactionID  uint64     `gorm:"not null;index" json:"transaction_id"`
	RefundReason   string     `gorm:"type:text;not null" json:"refund_reason"`
	RefundStatus   string     `gorm:"size:20;not null;default:pending" json:"refund_status"` // pending, approved, rejected, completed
	RefundedAmount float64    `gorm:"type:decimal(15,2);not null" json:"refunded_amount"`
	RequestedAt    *time.Time `json:"requested_at,omitempty"`
	RefundedAt     *time.Time `json:"refunded_at,omitempty"`
	UserInput      string     `gorm:"size:100" json:"user_input"`
	UserUpdate     string     `gorm:"size:100" json:"user_update"`

	// Relations
	Transaction Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
}

// TableName specifies the database table name for Refund.
func (Refund) TableName() string {
	return "refunds"
}

// BeforeCreate generates a UUID before inserting a new record.
func (r *Refund) BeforeCreate(tx *gorm.DB) error {
	r.ID = generateUUIDShort(tx)
	r.UUID = generateUUID()
	return nil
}
