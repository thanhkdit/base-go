package routes

import "github.com/gin-gonic/gin"

// RoutePlugin là interface chung mà mỗi module phải implement để đăng ký route
type RoutePlugin interface {
	RegisterRoutes(group *gin.RouterGroup)
}
