//go:build wireinject
// +build wireinject

package billing_invoice

import (
	"github.com/google/wire"
	"go-base-api/app/modules/billing_invoice/controllers"
	"go-base-api/app/modules/billing_invoice/repositories"
	"go-base-api/app/modules/billing_invoice/services"
	"go-base-api/core/database"
)

func InitBillingInvoiceController() *controllers.BillingInvoiceController {
	wire.Build(
		database.GetDB,                           // DB connection
		repositories.NewBillingInvoiceRepository, // BillingInvoiceRepository
		services.NewBillingInvoiceService,        // BillingInvoiceService
		controllers.NewBillingInvoiceController,  // BillingInvoiceController
	)

	return &controllers.BillingInvoiceController{}
}
