package middlewares

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/helpers"
	"net/http"
)

// Kiểm tra vai trò users
func RoleMiddleware(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := "admin" // TODO: get users role
		if userRole != role {
			helpers.ResponseError(c, http.StatusForbidden, "Access denied")
			c.Abort()
			return
		}
		c.Next()
	}
}
