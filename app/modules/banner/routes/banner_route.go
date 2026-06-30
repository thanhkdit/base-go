package routes

import (
	"go-base-api/app/modules/banner"
	coreMiddlewares "go-base-api/core/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup) {
	bannerController := banner.InitBannerController()

	authRouter := router.Use(coreMiddlewares.SHA1AuthMiddleware())
	{
		authRouter.GET("/banners", bannerController.GetBanners)
	}
}
