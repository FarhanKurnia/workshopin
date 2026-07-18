package services

import (
	"errors"

	"github.com/workshopin/backend/internal/auth"
	"github.com/workshopin/backend/internal/config"
	"github.com/workshopin/backend/internal/constants"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"gorm.io/gorm"
)

// AuthService defines the interface for authentication operations.
type AuthService interface {
	Register(req dto.RegisterRequest) (*dto.UserResponse, error)
	Login(req dto.LoginRequest, cfg *config.JWTConfig) (*dto.LoginResponse, error)
	RefreshToken(refreshToken string, cfg *config.JWTConfig) (*dto.LoginResponse, error)
}

type authService struct {
	userRepo repositories.UserRepository
	roleRepo repositories.RoleRepository
}

// NewAuthService creates a new AuthService instance.
func NewAuthService(userRepo repositories.UserRepository, roleRepo repositories.RoleRepository) AuthService {
	return &authService{
		userRepo: userRepo,
		roleRepo: roleRepo,
	}
}

// Register creates a new user account with the default participant role.
func (s *authService) Register(req dto.RegisterRequest) (*dto.UserResponse, error) {
	// Check email uniqueness
	existing, err := s.userRepo.FindByEmail(req.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Log.Errorf("failed to check email uniqueness: %v", err)
		return nil, errors.New("failed to check email availability")
	}
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	// Resolve default role from database
	role, err := s.roleRepo.FindByKdRole(constants.RoleParticipant)
	if err != nil {
		logger.Log.Errorf("failed to resolve default role: %v", err)
		return nil, errors.New("registration is temporarily unavailable")
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		logger.Log.Errorf("failed to hash password: %v", err)
		return nil, errors.New("failed to process password")
	}

	// Create user with participant role
	user := &models.User{
		RoleID:   role.ID,
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
	}

	if err := s.userRepo.Create(user); err != nil {
		logger.Log.Errorf("failed to create user: %v", err)
		return nil, errors.New("failed to create user")
	}

	// Reload to get generated UUID and timestamps
	created, err := s.userRepo.FindByID(user.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created user: %v", err)
		return nil, errors.New("failed to retrieve created user")
	}

	return toUserResponse(created), nil
}

// Login authenticates a user by email and password, returning JWT tokens on success.
func (s *authService) Login(req dto.LoginRequest, cfg *config.JWTConfig) (*dto.LoginResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		logger.Log.Errorf("failed to find user by email: %v", err)
		return nil, errors.New("authentication failed")
	}

	// Check password
	if !auth.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}

	// Get role name
	role, err := s.roleRepo.FindByID(user.RoleID)
	if err != nil {
		logger.Log.Errorf("failed to find role: %v", err)
		return nil, errors.New("authentication failed")
	}

	// Generate token pair
	accessToken, err := auth.GenerateAccessToken(user.ID, user.Email, role.KdRole, cfg)
	if err != nil {
		logger.Log.Errorf("failed to generate access token: %v", err)
		return nil, errors.New("failed to generate access token")
	}

	refreshToken, err := auth.GenerateRefreshToken(user.ID, user.Email, role.KdRole, cfg)
	if err != nil {
		logger.Log.Errorf("failed to generate refresh token: %v", err)
		return nil, errors.New("failed to generate refresh token")
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    cfg.AccessTTL * 60, // convert minutes to seconds
		User:         *toUserResponse(user),
	}, nil
}

// RefreshToken validates a refresh token and issues a new access token.
func (s *authService) RefreshToken(refreshToken string, cfg *config.JWTConfig) (*dto.LoginResponse, error) {
	// Validate refresh token
	claims, err := auth.ValidateToken(refreshToken, cfg)
	if err != nil {
		return nil, errors.New("invalid or expired refresh token")
	}

	// Verify user still exists
	user, err := s.userRepo.FindByID(claims.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user no longer exists")
		}
		logger.Log.Errorf("failed to find user: %v", err)
		return nil, errors.New("failed to verify user")
	}

	// Get role name
	role, err := s.roleRepo.FindByID(user.RoleID)
	if err != nil {
		logger.Log.Errorf("failed to find role: %v", err)
		return nil, errors.New("failed to retrieve role")
	}

	// Generate new access token
	accessToken, err := auth.GenerateAccessToken(user.ID, user.Email, role.KdRole, cfg)
	if err != nil {
		logger.Log.Errorf("failed to generate access token: %v", err)
		return nil, errors.New("failed to generate access token")
	}

	// Generate new refresh token
	newRefreshToken, err := auth.GenerateRefreshToken(user.ID, user.Email, role.KdRole, cfg)
	if err != nil {
		logger.Log.Errorf("failed to generate refresh token: %v", err)
		return nil, errors.New("failed to generate refresh token")
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    cfg.AccessTTL * 60,
		User:         *toUserResponse(user),
	}, nil
}

// toUserResponse converts a User model to a UserResponse DTO.
func toUserResponse(u *models.User) *dto.UserResponse {
	resp := &dto.UserResponse{
		UUID:      u.UUID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if u.EmailVerifiedAt != nil {
		val := u.EmailVerifiedAt.Format("2006-01-02T15:04:05Z07:00")
		resp.EmailVerifiedAt = &val
	}

	// Populate role name from preloaded relation if available
	if u.Role.KdRole != "" {
		resp.Role = u.Role.KdRole
	}

	return resp
}
