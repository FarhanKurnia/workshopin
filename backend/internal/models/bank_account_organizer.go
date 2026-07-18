package models

import "gorm.io/gorm"

// BankAccountOrganizer represents a bank account linked to an organizer for payouts.
type BankAccountOrganizer struct {
	BaseModelWithSoftDelete
	OrganizerID      uint64 `gorm:"not null;index" json:"organizer_id"`
	BankID           uint64 `gorm:"not null;index" json:"bank_id"`
	BankAccountName  string `gorm:"size:150;not null" json:"bank_account_name"`
	BankAccountNumber string `gorm:"size:50;not null" json:"bank_account_number"`
	UserInput        string `gorm:"size:100" json:"user_input"`
	UserUpdate       string `gorm:"size:100" json:"user_update"`

	// Relations
	Organizer Organizer `gorm:"foreignKey:OrganizerID" json:"organizer,omitempty"`
	Bank      Bank      `gorm:"foreignKey:BankID" json:"bank,omitempty"`
}

// TableName specifies the database table name for BankAccountOrganizer.
func (BankAccountOrganizer) TableName() string {
	return "bank_account_organizers"
}

// BeforeCreate generates a UUID before inserting a new record.
func (b *BankAccountOrganizer) BeforeCreate(tx *gorm.DB) error {
	b.ID = generateUUIDShort(tx)
	b.UUID = generateUUID()
	return nil
}
