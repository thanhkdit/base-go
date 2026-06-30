package repositories

import (
	"go-base-api/app/modules/payment_method/models"
	"go-base-api/app/shared/repositories"
	"gorm.io/gorm"
)

type PaymentMethodRepository struct {
	*repositories.BaseRepository[models.BillingAffiliatesPaymentsMethods]
}

func NewPaymentMethodRepository(db *gorm.DB) *PaymentMethodRepository {
	return &PaymentMethodRepository{
		BaseRepository: repositories.NewBaseRepository[models.BillingAffiliatesPaymentsMethods](db),
	}
}
