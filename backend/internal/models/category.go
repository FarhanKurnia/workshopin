package models

import "gorm.io/gorm"

// Category represents an event category.
type Category struct {
	BaseModelWithSoftDelete
	CategoryName string `gorm:"size:100;not null" json:"category_name"`
	UserInput    string `gorm:"size:100" json:"user_input"`
	UserUpdate   string `gorm:"size:100" json:"user_update"`
}

// TableName specifies the database table name for Category.
func (Category) TableName() string {
	return "categories"
}

// BeforeCreate generates a UUID before inserting a new record.
func (c *Category) BeforeCreate(tx *gorm.DB) error {
	c.ID = generateUUIDShort(tx)
	c.UUID = generateUUID()
	return nil
}
