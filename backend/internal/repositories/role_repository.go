package repositories

import (
	"github.com/workshopin/backend/internal/models"
	"gorm.io/gorm"
)

// RoleRepository defines the interface for role data access.
type RoleRepository interface {
	FindByKdRole(kdRole string) (*models.Role, error)
	FindByID(id uint64) (*models.Role, error)
}

type roleRepository struct {
	db *gorm.DB
}

// NewRoleRepository creates a new RoleRepository instance.
func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

// FindByKdRole finds a role by its code identifier.
func (r *roleRepository) FindByKdRole(kdRole string) (*models.Role, error) {
	var role models.Role
	if err := r.db.Where("kd_role = ?", kdRole).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// FindByID finds a role by its internal ID.
func (r *roleRepository) FindByID(id uint64) (*models.Role, error) {
	var role models.Role
	if err := r.db.Where("id = ?", id).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}
