package middlewares

import (
	"encoding/base64"
	"github.com/gin-gonic/gin"
	"go-base-api/app/helpers"
	"go-base-api/core/authentication/models"
	"net/http"
	"strings"
)

func UsersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("X-Auth-Token")

		if tokenString == "" {
			helpers.ResponseError(c, http.StatusUnauthorized, gin.H{"error": "Missing token"})
			c.Abort()

			return
		}

		token := strings.TrimPrefix(tokenString, "Bearer ")
		decodedToken, err := base64.URLEncoding.DecodeString(token)
		if err != nil {
			helpers.ResponseError(c, http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()

			return
		}

		var role, noRole = models.GetRoleByAccessToken(string(decodedToken))
		if noRole != nil {
			helpers.ResponseError(c, http.StatusUnauthorized, gin.H{"error": "Role does not exist"})
			c.Abort()

			return
		}

		c.Set("role", role)
		c.Next()
	}
}
