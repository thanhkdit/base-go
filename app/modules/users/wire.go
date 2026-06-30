//go:build wireinject
// +build wireinject

package users

import (
	affiliateRepositories "go-base-api/app/modules/affiliate/repositories"
	notificationRepositories "go-base-api/app/modules/notification/repositories"
	notificationServices "go-base-api/app/modules/notification/services"
	rankRepositories "go-base-api/app/modules/rank/repositories"
	settingRepositories "go-base-api/app/modules/setting/repositories"
	settingReferralRepositories "go-base-api/app/modules/setting_referral/repositories"
	settingReferralServices "go-base-api/app/modules/setting_referral/services"
	taskRepositories "go-base-api/app/modules/task/repositories"
	userActivityRepositories "go-base-api/app/modules/user_activity/repositories"
	"go-base-api/app/modules/users/controllers"
	userRepositories "go-base-api/app/modules/users/repositories"
	"go-base-api/app/modules/users/services"
	"go-base-api/core/database"

	"github.com/google/wire"
)

func InitUserController() *controllers.UserController {
	wire.Build(
		database.GetDB,                     // DB connection
		userRepositories.NewUserRepository, // UserRepository
		services.NewUserService,            // UserService
		controllers.NewUserController,      // UserController
	)

	return &controllers.UserController{}
}

func InitAuthController() *controllers.AuthController {
	wire.Build(
		database.GetDB, // DB connection

		services.NewUserService,                           // UserService
		services.NewAuthService,                           // UserService
		settingReferralServices.NewSettingReferralService, // NewSettingReferralService
		notificationServices.NewNotificationService,

		userRepositories.NewUserRepository, // UserRepository
		userRepositories.NewUserOtpRepository,
		userRepositories.NewQuestionRepository,
		userRepositories.NewAnswerRepository,
		userRepositories.NewUserAffiliateQuestionRepository,
		affiliateRepositories.NewAffiliateRepository,             // UserRepository
		settingRepositories.NewSettingRepository,                 // NewSettingReferralRepository
		controllers.NewAuthController,                            // UserController
		settingReferralRepositories.NewSettingReferralRepository, // NewSettingReferralRepository
		rankRepositories.NewRankRepository,
		userActivityRepositories.NewUserActivityRepository,
		taskRepositories.NewTaskRepository,
		notificationRepositories.NewNotificationRepository,
	)

	return &controllers.AuthController{}
}
