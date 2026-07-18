package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/pkg/response"
)

// RequireRole returns a Gin middleware that checks whether the authenticated
// user has one of the allowed roles. It must be used after RequireAuth so that
// user_role is already set in the context.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		roleVal, exists := c.Get(ContextKeyRole)
		if !exists {
			response.Unauthorized(c, "authentication required")
			c.Abort()
			return
		}

		role, ok := roleVal.(string)
		if !ok {
			response.Forbidden(c, "invalid role in token")
			c.Abort()
			return
		}

		if _, permitted := allowed[role]; !permitted {
			response.Forbidden(c, "insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}
