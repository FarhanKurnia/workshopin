package models

import "gorm.io/gorm"

// SettlementItem represents a line item within a settlement.
type SettlementItem struct {
	BaseModel
	SettlementID uint64  `gorm:"not null;index" json:"settlement_id"`
	TransactionID uint64 `gorm:"not null;index" json:"transaction_id"`
	Amount        float64 `gorm:"type:decimal(15,2);not null" json:"amount"`
	UserInput     string  `gorm:"size:100" json:"user_input"`
	UserUpdate    string  `gorm:"size:100" json:"user_update"`

	// Relations
	Settlement  Settlement  `gorm:"foreignKey:SettlementID" json:"settlement,omitempty"`
	Transaction Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
}

// TableName specifies the database table name for SettlementItem.
func (SettlementItem) TableName() string {
	return "settlement_items"
}

// BeforeCreate generates a UUID before inserting a new record.
func (si *SettlementItem) BeforeCreate(tx *gorm.DB) error {
	si.ID = generateUUIDShort(tx)
	si.UUID = generateUUID()
	return nil
}
