//go:build wireinject
// +build wireinject

package affiliate

import (
	"github.com/google/wire"
	"go-base-api/app/modules/affiliate/controllers"
	"go-base-api/app/modules/affiliate/repositories"
	"go-base-api/app/modules/affiliate/services"
	"go-base-api/core/database"
)

func InitAffiliateController() *controllers.AffiliateController {
	wire.Build(
		database.GetDB,
		repositories.NewAffiliateRepository,
		repositories.NewAffiliateAppSettingRepository,
		services.NewAffiliateService,
		controllers.NewAffiliateController,
	)
	return &controllers.AffiliateController{}
}
