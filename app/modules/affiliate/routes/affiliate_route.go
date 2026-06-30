package routes

import (
	"go-base-api/app/modules/affiliate"
	coreMiddlewares "go-base-api/core/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup) {
	affiliateController := affiliate.InitAffiliateController()

	authRouter := router.Use(coreMiddlewares.SHA1AuthMiddleware())
	{
		authRouter.GET("/dinos-point/get-rank-user", affiliateController.GetRankUser)
		authRouter.GET("/dinos-point/get-rank", affiliateController.GetRank)

		authRouter.GET("/dinos-point/get-mission", affiliateController.GetMission)
		authRouter.GET("/dinos-point/get-reward", affiliateController.GetReward)
		authRouter.GET("/dinos-point/get-reward-histories", affiliateController.GetRewardHistories)

		authRouter.POST("/dinos-point/reward-exchanges", affiliateController.HandleRewardExchanges)
		authRouter.POST("/dinos-point/add-dinos-point-affiliate", affiliateController.AddDinosPointAffiliate)

		authRouter.POST("/affiliate/billing/affiliates-payments-methods/create", affiliateController.CreatePaymentMethod)
		authRouter.PUT("/affiliate/billing/affiliates-payments-methods/view-update", affiliateController.UpdatePaymentMethod)

		authRouter.POST("/affiliate/reports/conversions", affiliateController.GetTransactions)
		authRouter.POST("/affiliate/reports/statistics", affiliateController.GetAffiliateReports)

		authRouter.GET("/affiliate/id-card", affiliateController.GetIDCard)
		authRouter.PUT("/affiliate/id-card", affiliateController.UpdateIDCard)
		authRouter.PUT("/affiliate/settings", affiliateController.UpdateSettings)
		authRouter.DELETE("/affiliates/delete-account", affiliateController.DeleteAccount)

		authRouter.PUT("/affiliate/is-completed-tutorial", affiliateController.UpdateIsCompletedTutorial)
		authRouter.PUT("/affiliate/favorite-categories", affiliateController.UpdateFavoriteCategories)
		authRouter.GET("/affiliate/favorite-categories", affiliateController.GetFavoriteCategories)
	}
}
