package services

import (
	"errors"

	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// CategoryService defines the interface for category operations.
type CategoryService interface {
	Create(req dto.CreateCategoryRequest) (*dto.CategoryResponse, error)
	FindByID(id uint64) (*dto.CategoryResponse, error)
	List(p pagination.Params) ([]dto.CategoryResponse, int64, error)
}

type categoryService struct {
	categoryRepo repositories.CategoryRepository
}

// NewCategoryService creates a new CategoryService instance.
func NewCategoryService(categoryRepo repositories.CategoryRepository) CategoryService {
	return &categoryService{
		categoryRepo: categoryRepo,
	}
}

// Create creates a new event category.
func (s *categoryService) Create(req dto.CreateCategoryRequest) (*dto.CategoryResponse, error) {
	category := &models.Category{
		CategoryName: req.CategoryName,
	}

	if err := s.categoryRepo.Create(category); err != nil {
		logger.Log.Errorf("failed to create category: %v", err)
		return nil, errors.New("failed to create category")
	}

	// Reload to get generated UUID and timestamps
	created, err := s.categoryRepo.FindByID(category.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created category: %v", err)
		return nil, errors.New("failed to retrieve created category")
	}

	return toCategoryResponse(created), nil
}

// FindByID retrieves a category by its internal ID.
func (s *categoryService) FindByID(id uint64) (*dto.CategoryResponse, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		logger.Log.Errorf("failed to find category by id %d: %v", id, err)
		return nil, errors.New("failed to retrieve category")
	}

	return toCategoryResponse(category), nil
}

// List returns a paginated list of categories.
func (s *categoryService) List(p pagination.Params) ([]dto.CategoryResponse, int64, error) {
	categories, total, err := s.categoryRepo.List(p)
	if err != nil {
		logger.Log.Errorf("failed to list categories: %v", err)
		return nil, 0, errors.New("failed to retrieve categories")
	}

	responses := make([]dto.CategoryResponse, 0, len(categories))
	for _, cat := range categories {
		responses = append(responses, *toCategoryResponse(&cat))
	}

	return responses, total, nil
}

// toCategoryResponse converts a Category model to a CategoryResponse DTO.
func toCategoryResponse(c *models.Category) *dto.CategoryResponse {
	return &dto.CategoryResponse{
		UUID:         c.UUID,
		CategoryName: c.CategoryName,
		CreatedAt:    c.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
