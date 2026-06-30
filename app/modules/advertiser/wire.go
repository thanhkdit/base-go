//go:build wireinject
// +build wireinject

package advertiser

import (
	"github.com/google/wire"
	"go-base-api/app/modules/advertiser/controllers"
	"go-base-api/app/modules/advertiser/repositories"
	"go-base-api/app/modules/advertiser/services"
	"go-base-api/core/database"
)

func InitAdvertiserController() *controllers.AdvertiserController {
	wire.Build(
		database.GetDB,                       // DB connection
		repositories.NewAdvertiserRepository, // AdvertiserRepository
		services.NewAdvertiserService,        // AdvertiserService
		controllers.NewAdvertiserController,  // AdvertiserController
	)

	return &controllers.AdvertiserController{}
}
