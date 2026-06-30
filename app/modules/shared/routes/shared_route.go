package routes

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/modules/shared"
)

func RegisterRoutes(router *gin.RouterGroup) {
	sharedController := shared.InitSharedController()

	router.GET("/install", sharedController.TrackingApp)
	router.GET("/native/*path", sharedController.TrackingNativeApp)
	router.GET("/open/*path", sharedController.OpenNativeApp)
	router.GET("/zma-redirect/*path", sharedController.TrackingNativeZma)

	router.GET("/.well-known/apple-app-site-association", func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.File("storage/native/apple-app-site-association")
	})

	router.GET("/.well-known/assetlinks.json", func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.File("storage/native/assetlinks.json")
	})
}
