package repositories

import (
	"fmt"

	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// CategoryRepository defines the interface for category data access.
type CategoryRepository interface {
	Create(cat *models.Category) error
	FindByID(id uint64) (*models.Category, error)
	FindByUUID(uuid string) (*models.Category, error)
	List(p pagination.Params) ([]models.Category, int64, error)
}

type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new CategoryRepository instance.
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

// Create inserts a new category record.
func (r *categoryRepository) Create(cat *models.Category) error {
	return r.db.Create(cat).Error
}

// FindByID finds a category by internal ID.
func (r *categoryRepository) FindByID(id uint64) (*models.Category, error) {
	var cat models.Category
	if err := r.db.Where("id = ?", id).First(&cat).Error; err != nil {
		return nil, err
	}
	return &cat, nil
}

// FindByUUID finds a category by public UUID.
func (r *categoryRepository) FindByUUID(uuid string) (*models.Category, error) {
	var cat models.Category
	if err := r.db.Where("uuid = ?", uuid).First(&cat).Error; err != nil {
		return nil, err
	}
	return &cat, nil
}

// List returns a paginated list of categories with search support on category name.
func (r *categoryRepository) List(p pagination.Params) ([]models.Category, int64, error) {
	var categories []models.Category
	var total int64

	query := r.db.Model(&models.Category{})

	// Apply search filter
	if p.Search != "" {
		query = query.Where("category_name LIKE ?", fmt.Sprintf("%%%s%%", p.Search))
	}

	// Count total matching records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting, offset, and limit
	sortColumn := p.Sort
	if sortColumn == "" {
		sortColumn = "created_at"
	}
	orderClause := fmt.Sprintf("%s %s", sortColumn, p.Order)

	if err := query.Order(orderClause).
		Offset(pagination.GetOffset(p)).
		Limit(p.PageSize).
		Find(&categories).Error; err != nil {
		return nil, 0, err
	}

	return categories, total, nil
}
