package services

import (
	"go-base-api/app/shared/services/third_services"
	"go-base-api/global/global_services"
)

func InitAIService() {
	global_services.AIService = third_services.NewAIService()
}
