package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel contains shared fields for models without soft delete.
type BaseModel struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	UUID      string    `gorm:"uniqueIndex;size:36;not null" json:"uuid"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BaseModelWithSoftDelete contains shared fields for models with soft delete.
type BaseModelWithSoftDelete struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement:false" json:"-"`
	UUID      string         `gorm:"uniqueIndex;size:36;not null" json:"uuid"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func generateUUID() string {
	return uuid.New().String()
}

func generateUUIDShort(tx *gorm.DB) uint64 {
	var id uint64
	tx.Raw("SELECT UUID_SHORT()").Scan(&id)
	return id
}
