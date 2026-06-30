package middlewares

import (
	"go-base-api/app/helpers"
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

func CasbinMiddleware(e *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, _ := c.Get("role")
		obj := c.Request.URL.Path
		act := c.Request.Method

		allowed, err := e.Enforce(userRole, obj, act)
		if err != nil || !allowed {
			helpers.ResponseError(c, http.StatusForbidden, "Access denied")
			c.Abort()
			return
		}
		c.Next()
	}
}
