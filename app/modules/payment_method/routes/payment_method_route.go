package routes

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/modules/payment_method"
	coreMiddlewares "go-base-api/core/middlewares"
)

func RegisterRoutes(router *gin.RouterGroup) {
	paymentMethodController := payment_method.InitPaymentMethodController()

	authRouter := router.Use(coreMiddlewares.SHA1AuthMiddleware())
	{
		authRouter.GET("/affiliate/billing/affiliates-payments-methods", paymentMethodController.GetAffiliatePaymentMethods)
	}
}
