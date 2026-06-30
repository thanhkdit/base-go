package context_middlewares

import (
	"github.com/gin-gonic/gin"
)

var currentContext *gin.Context

// ContextMiddleware stores the current Gin context_middlewares globally for access in utilities.
func ContextMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Save the context_middlewares for this request
		currentContext = c
		c.Next()
	}
}

// GetContextOnlyToTest retrieves the current Gin context_middlewares.
func GetContextOnlyToTest() *gin.Context {
	return currentContext
}
