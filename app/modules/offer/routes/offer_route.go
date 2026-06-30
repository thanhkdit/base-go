package routes

import (
	"go-base-api/app/modules/offer"
	coreMiddlewares "go-base-api/core/middlewares"

	"time"

	"github.com/gin-contrib/timeout"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup) {
	offerController := offer.InitOfferController()

	authRouter := router.Use(coreMiddlewares.SHA1AuthMiddleware())
	{
		authRouter.POST("/offers/deep-link", offerController.CreateDeepLink)
		authRouter.GET("/offers", offerController.GetOffers)
		authRouter.GET("/offers/filter-list", offerController.GetOffersList)
		authRouter.GET("/offers/category-groups", offerController.GetCategoryGroups)
		authRouter.GET("/offers/category-items", offerController.GetCategoryItems)
		authRouter.GET("/offers/:id", offerController.Show)
		authRouter.GET("/offers/get-offers-by-tags", offerController.GetOffersInsuranceByTag)
		authRouter.GET("/offers/get-offers-in-category-finances", offerController.GetOffersByCategoryFinance)
		authRouter.GET("/offers/get-offers-in-category-comestic", offerController.GetOffersByCategoryComestic)
		authRouter.GET("/offers/get-tags-insurance", offerController.GetTagsInCategoryInsurance)
		authRouter.GET("/offers/:id/steps", offerController.GetOfferSteps)
		authRouter.GET("/offers/:id/tracking-link", offerController.GetTrackingLink)
		authRouter.GET("/offers/:id/images", offerController.GetOfferImages)

		authRouter.POST("/offers/:id/transactions-success", offerController.GetOfferTransactions)
		authRouter.POST("/offers/:id/total-payout", offerController.GetOfferTotalPayout)
		authRouter.GET("/offers/:id/prompt-setting", offerController.GetPromptSettingForOffer)
		authRouter.POST("/offers/:id/generate-post",
			timeout.New(
				timeout.WithTimeout(3*time.Minute),
				timeout.WithHandler(offerController.GeneratePost),
			),
		)
	}
}
