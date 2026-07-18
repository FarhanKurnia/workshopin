package models

import "gorm.io/gorm"

// Role represents a user role (admin, organizer, participant).
type Role struct {
	BaseModelWithSoftDelete
	Name       string `gorm:"size:50;not null" json:"name"`
	KdRole     string `gorm:"size:30;not null;uniqueIndex" json:"kd_role"`
	UserInput  string `gorm:"size:100" json:"user_input"`
	UserUpdate string `gorm:"size:100" json:"user_update"`
}

// TableName specifies the database table name for Role.
func (Role) TableName() string {
	return "roles"
}

// BeforeCreate generates a UUID before inserting a new record.
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	r.ID = generateUUIDShort(tx)
	r.UUID = generateUUID()
	return nil
}
