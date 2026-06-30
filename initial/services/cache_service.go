package services

import (
	"go-base-api/app/shared/services/third_services"
	"go-base-api/global/global_services"
)

func InitCacheService() {
	global_services.CacheService = third_services.NewCacheService()
}
