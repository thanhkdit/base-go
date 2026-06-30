//go:build wireinject
// +build wireinject

package banner

import (
	"go-base-api/app/modules/banner/controllers"
	"go-base-api/app/modules/banner/repositories"
	"go-base-api/app/modules/banner/services"
	"go-base-api/core/database"

	"github.com/google/wire"
)

var BannerSet = wire.NewSet(
	repositories.NewBannerRepository,
	services.NewBannerService,
	controllers.NewBannerController,
)

func InitBannerController() *controllers.BannerController {
	wire.Build(
		database.GetDB,
		BannerSet,
	)
	return nil
}
