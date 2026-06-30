package routes

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/modules/billing_invoice"
	coreMiddlewares "go-base-api/core/middlewares"
)

func RegisterRoutes(router *gin.RouterGroup) {
	// Public routes.
	billingInvoiceController := billing_invoice.InitBillingInvoiceController()

	authRouter := router.Use(coreMiddlewares.SHA1AuthMiddleware())
	{
		authRouter.GET("/affiliate/billing/invoices/index", billingInvoiceController.Index)
		authRouter.GET("/affiliate/billing/affiliates/balances", billingInvoiceController.GetBalances)
		authRouter.PUT("/affiliate/billing/invoices/send-payment-request", billingInvoiceController.SendPaymentRequest)
	}
}
