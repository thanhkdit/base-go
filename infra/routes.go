package infra

import (
	advertiserRoute "go-base-api/app/modules/advertiser/routes"
	affiliateRoute "go-base-api/app/modules/affiliate/routes"
	bannerRoute "go-base-api/app/modules/banner/routes"
	billingInvoiceRoute "go-base-api/app/modules/billing_invoice/routes"
	offerRoute "go-base-api/app/modules/offer/routes"
	paymentMethodRoute "go-base-api/app/modules/payment_method/routes"
	productRoute "go-base-api/app/modules/product/routes"
	sharedRoute "go-base-api/app/modules/shared/routes"
	shopeeAffiliateRoute "go-base-api/app/modules/shopee_affiliate/routes"
	userRoute "go-base-api/app/modules/users/routes"
	"go-base-api/core/middlewares"
	"go-base-api/core/middlewares/context_middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	// Public Routes
	r.Use(context_middlewares.ContextMiddleware())
	// Đăng ký middleware
	r.Use(middlewares.I18nMiddleware())

	api := r.Group("/api")
	originApi := r.Group("/")

	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"message": "Page Not Found"})
	})

	billingInvoiceRoutes := api.Group("")
	billingInvoiceRoute.RegisterRoutes(billingInvoiceRoutes)

	paymentMethodRoutes := api.Group("")
	paymentMethodRoute.RegisterRoutes(paymentMethodRoutes)

	offerRoutes := api.Group("")
	offerRoute.RegisterRoutes(offerRoutes)

	// Affiliates rotes
	affiliateRoutes := api.Group("")
	affiliateRoute.RegisterRoutes(affiliateRoutes)

	// Advertiser routes
	advertiserRoutes := api.Group("")
	advertiserRoute.RegisterRoutes(advertiserRoutes)

	userRoutes := api.Group("")
	userRoute.RegisterRoutes(userRoutes)

	// Banner routes
	bannerRoutes := api.Group("")
	bannerRoute.RegisterRoutes(bannerRoutes)

	// Product routes
	productRoutes := api.Group("")
	productRoute.RegisterRoutes(productRoutes)

	// Shopee Affiliate routes
	shopeeAffiliateRoutes := api.Group("")
	shopeeAffiliateRoute.RegisterRoutes(shopeeAffiliateRoutes)

	sharedRoutes := originApi.Group("")
	sharedRoute.RegisterRoutes(sharedRoutes)
}
