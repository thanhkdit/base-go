package routes

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/modules/advertiser"
	coreMiddlewares "go-base-api/core/middlewares"
)

func RegisterRoutes(router *gin.RouterGroup) {
	advertiserController := advertiser.InitAdvertiserController()

	authRouter := router.Use(coreMiddlewares.SHA1AuthMiddleware())
	{
		authRouter.GET("/advertiser/get-advertisers-by-tag", advertiserController.GetAdvertisersByTag)
	}
}
