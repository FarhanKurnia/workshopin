package models

import "gorm.io/gorm"

// Organizer represents an event organizer on the platform.
type Organizer struct {
	BaseModelWithSoftDelete
	UserID             uint64 `gorm:"not null;uniqueIndex" json:"user_id"`
	OrganizationName   string `gorm:"size:150;not null" json:"organization_name"`
	Description        string `gorm:"type:text" json:"description"`
	VerificationStatus string `gorm:"size:20;not null;default:pending" json:"verification_status"` // pending, approved, rejected
	FraudStatus        string `gorm:"size:20;not null;default:safe" json:"fraud_status"`          // safe, review, blocked
	InstagramURL       string `gorm:"size:255" json:"instagram_url"`
	WebsiteURL         string `gorm:"size:255" json:"website_url"`
	UserInput          string `gorm:"size:100" json:"user_input"`
	UserUpdate         string `gorm:"size:100" json:"user_update"`

	// Relations
	User                 User                   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Events               []Event                `gorm:"foreignKey:OrganizerID" json:"events,omitempty"`
	BankAccountOrganizers []BankAccountOrganizer `gorm:"foreignKey:OrganizerID" json:"bank_account_organizers,omitempty"`
}

// TableName specifies the database table name for Organizer.
func (Organizer) TableName() string {
	return "organizers"
}

// BeforeCreate generates a UUID before inserting a new record.
func (o *Organizer) BeforeCreate(tx *gorm.DB) error {
	o.ID = generateUUIDShort(tx)
	o.UUID = generateUUID()
	return nil
}
