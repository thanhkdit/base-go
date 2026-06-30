package services

import (
	"go-base-api/app/shared/services/third_services"
	"go-base-api/global/global_services"
)

func InitEmailService() {
	global_services.EmailService = third_services.NewEmailService()
}
