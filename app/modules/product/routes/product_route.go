package routes

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/modules/product"
	"go-base-api/core/middlewares"
)

func RegisterRoutes(router *gin.RouterGroup) {
	accessTradeController := product.InitAccessTradeController()
	router.GET("/products/tiktok-shop", middlewares.SHA1AuthMiddleware(), accessTradeController.GetTikTokShopProducts)
	router.POST("/products/tiktok-shop/tracking-link", middlewares.SHA1AuthMiddleware(), accessTradeController.CreateTikTokTrackingLink)
}
