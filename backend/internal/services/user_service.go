package services

import (
	"errors"

	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"gorm.io/gorm"
)

// UserService defines the interface for user profile operations.
type UserService interface {
	GetProfile(userID uint64) (*dto.UserResponse, error)
	UpdateProfile(userID uint64, req dto.UserUpdateRequest) (*dto.UserResponse, error)
}

type userService struct {
	userRepo repositories.UserRepository
}

// NewUserService creates a new UserService instance.
func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

// GetProfile retrieves a user's profile by their internal ID.
func (s *userService) GetProfile(userID uint64) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		logger.Log.Errorf("failed to find user by id %d: %v", userID, err)
		return nil, errors.New("failed to retrieve user profile")
	}

	return toUserResponse(user), nil
}

// UpdateProfile updates a user's profile fields (name).
func (s *userService) UpdateProfile(userID uint64, req dto.UserUpdateRequest) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		logger.Log.Errorf("failed to find user by id %d: %v", userID, err)
		return nil, errors.New("failed to retrieve user")
	}

	// Apply updates
	if req.Name != "" {
		user.Name = req.Name
	}

	if err := s.userRepo.Update(user); err != nil {
		logger.Log.Errorf("failed to update user %d: %v", userID, err)
		return nil, errors.New("failed to update profile")
	}

	return toUserResponse(user), nil
}
