//go:build wireinject
// +build wireinject

package shared

import (
	"github.com/google/wire"
	"go-base-api/app/modules/shared/controllers"
)

func InitSharedController() *controllers.SharedController {
	wire.Build(
		controllers.NewSharedController,
	)
	return &controllers.SharedController{}
}
