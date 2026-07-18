package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/auth"
	"github.com/workshopin/backend/internal/config"
	"github.com/workshopin/backend/pkg/response"
)

// AuthMiddleware provides JWT authentication middleware for Gin routes.
type AuthMiddleware struct {
	jwtConfig *config.JWTConfig
}

// NewAuthMiddleware creates a new AuthMiddleware instance.
func NewAuthMiddleware(cfg *config.JWTConfig) *AuthMiddleware {
	return &AuthMiddleware{
		jwtConfig: cfg,
	}
}

// RequireAuth returns a Gin middleware that validates the Bearer token from the
// Authorization header. On success it sets user_id, user_role, and user_email
// in the context. On failure it aborts with 401.
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			response.Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.Unauthorized(c, "invalid authorization header format")
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := auth.ValidateToken(tokenString, m.jwtConfig)
		if err != nil {
			response.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_role", claims.Role)
		c.Set("user_email", claims.Email)

		c.Next()
	}
}

// contextKey constants used to store/retrieve auth values from gin.Context.
const (
	ContextKeyUserID  = "user_id"
	ContextKeyRole    = "user_role"
	ContextKeyEmail   = "user_email"
)

// GetUserID extracts the authenticated user ID from the gin context.
func GetUserID(c *gin.Context) (uint64, bool) {
	id, exists := c.Get(ContextKeyUserID)
	if !exists {
		return 0, false
	}
	uid, ok := id.(uint64)
	return uid, ok
}

// GetUserRole extracts the authenticated user role from the gin context.
func GetUserRole(c *gin.Context) (string, bool) {
	role, exists := c.Get(ContextKeyRole)
	if !exists {
		return "", false
	}
	r, ok := role.(string)
	return r, ok
}

// GetUserEmail extracts the authenticated user email from the gin context.
func GetUserEmail(c *gin.Context) (string, bool) {
	email, exists := c.Get(ContextKeyEmail)
	if !exists {
		return "", false
	}
	e, ok := email.(string)
	return e, ok
}

