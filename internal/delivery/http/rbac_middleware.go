package http

import (
	"net/http"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/gin-gonic/gin"
)

func RequireRole(rbacService domain.RBACService, roleName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt64("userID")
		if userID == 0 {
			Error(c, http.StatusUnauthorized, "Unauthorized")
			c.Abort()
			return
		}

		hasRole, err := rbacService.HasRole(userID, roleName)
		if err != nil || !hasRole {
			Error(c, http.StatusForbidden, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

func RequirePermission(rbacService domain.RBACService, permissionName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt64("userID")
		if userID == 0 {
			Error(c, http.StatusUnauthorized, "Unauthorized")
			c.Abort()
			return
		}

		hasPerm, err := rbacService.HasPermission(userID, permissionName)
		if err != nil || !hasPerm {
			Error(c, http.StatusForbidden, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}
		c.Next()
	}
}
