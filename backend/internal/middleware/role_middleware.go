package middleware

import (
	"net/http"

	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// RoleMiddleware restricts route access to callers holding one of the permitted roles.
// Record-level ownership and mentor-mapping checks must still be enforced in services/repositories.
func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		allowed[role] = struct{}{}
	}

	return func(c *gin.Context) {
		role, ok := GetAuthenticatedUserRole(c)
		if !ok {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
			c.Abort()
			return
		}

		if _, permitted := allowed[role]; !permitted {
			utils.ErrorResponse(c, http.StatusForbidden, "You do not have permission to access this resource", "FORBIDDEN")
			c.Abort()
			return
		}

		c.Next()
	}
}
