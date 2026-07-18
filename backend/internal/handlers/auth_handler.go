package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/config"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/response"
)

// AuthHandler handles HTTP requests for authentication operations.
type AuthHandler struct {
	authService services.AuthService
	jwtConfig   *config.JWTConfig
}

// NewAuthHandler creates a new AuthHandler instance.
func NewAuthHandler(authService services.AuthService, jwtConfig *config.JWTConfig) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		jwtConfig:   jwtConfig,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with email, password, and role. Creates the user and returns the user profile.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.RegisterRequest true "Register request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.authService.Register(req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, result)
}

// Login godoc
// @Summary Authenticate a user
// @Description Authenticate a user with email and password. Returns access token, refresh token, and user profile.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.LoginRequest true "Login request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.authService.Login(req, h.jwtConfig)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, result)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Validate a refresh token and issue a new access token pair.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.RefreshRequest true "Refresh token request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.authService.RefreshToken(req.RefreshToken, h.jwtConfig)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, result)
}
