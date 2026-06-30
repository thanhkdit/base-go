package global_services

import (
	"go-base-api/app/shared/services/third_services"
)

var (
	EmailService   *third_services.EmailService
	CacheService   *third_services.CacheService
	StorageService *third_services.StorageService
	AIService      *third_services.AIService
)
