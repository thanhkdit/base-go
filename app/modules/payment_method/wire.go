//go:build wireinject
// +build wireinject

package payment_method

import (
	"github.com/google/wire"
	"go-base-api/app/modules/payment_method/controllers"
	"go-base-api/app/modules/payment_method/repositories"
	"go-base-api/app/modules/payment_method/services"
	"go-base-api/core/database"
)

func InitPaymentMethodController() *controllers.PaymentMethodController {
	wire.Build(
		database.GetDB,
		repositories.NewPaymentMethodRepository,
		services.NewPaymentMethodService,
		controllers.NewPaymentMethodController,
	)

	return &controllers.PaymentMethodController{}
}
