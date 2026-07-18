package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents a platform user (admin, organizer, or participant).
type User struct {
	BaseModelWithSoftDelete
	RoleID          uint64     `gorm:"not null;index" json:"role_id"`
	Name            string     `gorm:"size:100;not null" json:"name"`
	Email           string     `gorm:"size:150;not null;uniqueIndex" json:"email"`
	Password        string     `gorm:"size:255;not null" json:"-"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	UserInput       string     `gorm:"size:100" json:"user_input"`
	UserUpdate      string     `gorm:"size:100" json:"user_update"`

	// Relations
	Role      Role       `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Organizer *Organizer `gorm:"foreignKey:UserID" json:"organizer,omitempty"`
}

// TableName specifies the database table name for User.
func (User) TableName() string {
	return "users"
}

// BeforeCreate generates a UUID before inserting a new record.
func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.ID = generateUUIDShort(tx)
	u.UUID = generateUUID()
	return nil
}
