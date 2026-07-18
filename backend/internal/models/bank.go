package models

import "gorm.io/gorm"

// Bank represents a supported bank for organizer payouts.
type Bank struct {
	BaseModelWithSoftDelete
	BankName string `gorm:"size:100;not null" json:"bank_name"`
	KdBank   string `gorm:"size:30;not null;uniqueIndex" json:"kd_bank"`
}

// TableName specifies the database table name for Bank.
func (Bank) TableName() string {
	return "banks"
}

// BeforeCreate generates a UUID before inserting a new record.
func (b *Bank) BeforeCreate(tx *gorm.DB) error {
	b.ID = generateUUIDShort(tx)
	b.UUID = generateUUID()
	return nil
}
