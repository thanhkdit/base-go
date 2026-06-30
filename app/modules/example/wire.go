//go:build wireinject
// +build wireinject

package example

//import (
//	"github.com/google/wire"
//	"go-base-api/app/modules/example/controllers"
//	"go-base-api/app/modules/example/repositories"
//	"go-base-api/app/modules/example/services"
//	"go-base-api/core/database"
//)

//func InitExampleController() *controllers.ExampleController {
//	wire.Build(
//		database.GetDB,                        // DB connection
//		userRepositories.NewExampleRepository, // ExampleRepository
//		services.NewExampleService,            // ExampleService
//		controllers.NewExampleController,      // ExampleController
//	)
//
//	return &controllers.ExampleController{}
//}
