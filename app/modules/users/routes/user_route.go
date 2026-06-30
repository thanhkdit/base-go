package routes

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/modules/users"
	coreMiddlewares "go-base-api/core/middlewares"
)

func RegisterRoutes(router *gin.RouterGroup) {
	// Public routes.
	userController := users.InitUserController()
	authController := users.InitAuthController()
	publicRoutes := router.Group("user")
	{
		publicRoutes.POST("/zma-authorization", authController.ZmaAuthorization)
		publicRoutes.POST("/login", userController.Login)
		publicRoutes.POST("/refresh-token", userController.RefreshToken)
		publicRoutes.POST("/register", authController.Register)
		publicRoutes.POST("/get-otp-register", authController.GetOtpRegister)
		publicRoutes.POST("/login-sso", authController.LoginSso)
		publicRoutes.POST("/guest-login", authController.GuestLogin)
		publicRoutes.POST("/get-otp-reset-password", authController.GetOtpResetPassword)
		publicRoutes.POST("/validate-otp-reset-password", authController.ValidateOtpResetPasswordInput)
		publicRoutes.POST("/reset-password", authController.ResetPassword)
	}

	authRouter := router.Use(coreMiddlewares.SHA1AuthMiddleware())
	{
		authRouter.GET("/user/profile", authController.GetProfile)
		authRouter.PUT("/user/profile", authController.UpdateProfile)
		authRouter.PUT("/user/update-password", authController.UpdatePassword)
	}

	// Nhóm route dành cho admin.
	adminRoutes := router.Group("/admin")
	adminRoutes.Use()
	{
		// adminRoutes.GET("/users", userController.GetAllUsers)
	}

	// Nhóm route dành cho users thông thường.
	userRoutes := router.Group("/")
	userRoutes.Use()
	{
		// userRoutes.GET("/profile", userController.GetProfile)
	}
}
