package models

import "gorm.io/gorm"

// SupportTicket represents a support request from a user.
type SupportTicket struct {
	BaseModelWithSoftDelete
	UserID   uint64 `gorm:"not null;index" json:"user_id"`
	Category string `gorm:"size:30;not null" json:"category"` // platform_issue, payment_issue, organizer_issue
	Subject  string `gorm:"size:200;not null" json:"subject"`
	Message  string `gorm:"type:text;not null" json:"message"`
	Status   string `gorm:"size:20;not null;default:open" json:"status"` // open, in_progress, resolved, closed
	UserInput  string `gorm:"size:100" json:"user_input"`
	UserUpdate string `gorm:"size:100" json:"user_update"`

	// Relations
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName specifies the database table name for SupportTicket.
func (SupportTicket) TableName() string {
	return "support_tickets"
}

// BeforeCreate generates a UUID before inserting a new record.
func (st *SupportTicket) BeforeCreate(tx *gorm.DB) error {
	st.ID = generateUUIDShort(tx)
	st.UUID = generateUUID()
	return nil
}
