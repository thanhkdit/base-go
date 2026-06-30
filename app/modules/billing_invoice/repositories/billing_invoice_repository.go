package repositories

import (
	"go-base-api/app/modules/billing_invoice/models"
	"go-base-api/app/shared/repositories"
	"gorm.io/gorm"
)

type BillingInvoiceRepository struct {
	*repositories.BaseRepository[models.BillingInvoice]
}

func NewBillingInvoiceRepository(db *gorm.DB) *BillingInvoiceRepository {
	return &BillingInvoiceRepository{
		BaseRepository: repositories.NewBaseRepository[models.BillingInvoice](db),
	}
}
