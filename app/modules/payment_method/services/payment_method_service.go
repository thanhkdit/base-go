package services

import (
	"go-base-api/app/modules/payment_method/models"
	"go-base-api/app/modules/payment_method/repositories"
	sharedServices "go-base-api/app/shared/services"
)

type PaymentMethodService struct {
	*sharedServices.BaseService[models.BillingAffiliatesPaymentsMethods]
	PaymentMethodRepository *repositories.PaymentMethodRepository
}

func NewPaymentMethodService(paymentMethodRepository *repositories.PaymentMethodRepository) *PaymentMethodService {
	return &PaymentMethodService{
		BaseService:             sharedServices.NewBaseService(paymentMethodRepository.BaseRepository),
		PaymentMethodRepository: paymentMethodRepository,
	}
}
