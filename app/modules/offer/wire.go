//go:build wireinject
// +build wireinject

package offer

import (
	"github.com/google/wire"
	"go-base-api/app/modules/offer/controllers"
	"go-base-api/app/modules/offer/repositories"
	"go-base-api/app/modules/offer/services"
	"go-base-api/core/database"
)

func InitOfferController() *controllers.OfferController {
	wire.Build(
		database.GetDB,
		repositories.NewOfferRepository,
		repositories.NewTagRepository,
		repositories.NewOfferImageRepository,
		services.NewOfferService,
		services.NewOfferImageService,
		controllers.NewOfferController,
	)
	return &controllers.OfferController{}
}
