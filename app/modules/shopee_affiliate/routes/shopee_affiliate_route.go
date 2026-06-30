package routes

import (
	"go-base-api/app/modules/shopee_affiliate"
	"go-base-api/core/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup) {
	shopeeAffiliateController := shopee_affiliate.InitShopeeAffiliateController()

	router.POST("/shopee-affiliate/signature", middlewares.SHA1AuthMiddleware(), shopeeAffiliateController.GenerateSignature)
	router.POST("/shopee-affiliate/call", middlewares.SHA1AuthMiddleware(), shopeeAffiliateController.CallShopeeAPI)
	router.GET("/shopee-affiliate/products", middlewares.SHA1AuthMiddleware(), shopeeAffiliateController.GetProductOffers)
	router.POST("/shopee-affiliate/short-link", middlewares.SHA1AuthMiddleware(), shopeeAffiliateController.GenerateShortLink)
	router.POST("/shopee-affiliate/tracking-link", middlewares.SHA1AuthMiddleware(), shopeeAffiliateController.CreateShopeeTrackingLink)
	router.POST("/shopee-affiliate/conversion-report", middlewares.SHA1AuthMiddleware(), shopeeAffiliateController.GetConversionReport)

	router.GET("/track", shopeeAffiliateController.HandleRedirect)

	// Internal/Cron endpoint to trigger daily conversion sync
	router.GET("/shopee-affiliate/sync-daily", shopeeAffiliateController.SyncDailyConversions)
}
