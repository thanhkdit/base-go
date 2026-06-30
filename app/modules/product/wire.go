//go:build wireinject
// +build wireinject

package product

import (
	"github.com/google/wire"
	"go-base-api/app/modules/product/controllers"
	"go-base-api/app/modules/product/repositories"
	"go-base-api/app/modules/product/services"
	"go-base-api/core/database"
)

func InitProductController() *controllers.ProductController {
	wire.Build(
		database.GetDB,                    // DB connection
		repositories.NewProductRepository, // ProductRepository
		services.NewProductService,        // ProductService
		controllers.NewProductController,  // ProductController
	)

	return &controllers.ProductController{}
}

func InitAccessTradeController() *controllers.AccessTradeController {
	wire.Build(
		services.NewAccessTradeService,
		controllers.NewAccessTradeController,
	)

	return &controllers.AccessTradeController{}
}
