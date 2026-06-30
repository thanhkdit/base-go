//go:build wireinject
// +build wireinject

package shopee_affiliate

import (
	"github.com/google/wire"
	"go-base-api/app/modules/shopee_affiliate/controllers"
	"go-base-api/app/modules/shopee_affiliate/services"
)

func InitShopeeAffiliateController() *controllers.ShopeeAffiliateController {
	wire.Build(
		services.NewShopeeAffiliateService,
		controllers.NewShopeeAffiliateController,
	)

	return &controllers.ShopeeAffiliateController{}
}
