package services

import (
	"fmt"
	"go-base-api/app/modules/billing_invoice/models"
	"go-base-api/app/modules/billing_invoice/repositories"
	sharedServices "go-base-api/app/shared/services"
	"os"
	"strconv"
	"strings"
)

type BillingInvoiceService struct {
	*sharedServices.BaseService[models.BillingInvoice]
	BillingInvoiceRepository *repositories.BillingInvoiceRepository
}

func NewBillingInvoiceService(invoiceRepository *repositories.BillingInvoiceRepository) *BillingInvoiceService {
	return &BillingInvoiceService{
		BaseService:              sharedServices.NewBaseService(invoiceRepository.BaseRepository),
		BillingInvoiceRepository: invoiceRepository,
	}
}

func (service *BillingInvoiceService) ValidateWithdraw(balanceResponse map[string]interface{}) error {
	info, ok := balanceResponse["info"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid balance response format")
	}

	billingAffiliateBalance, ok := info["billing-affiliate-balance"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("billing affiliate balance not found")
	}

	currency, ok := billingAffiliateBalance["currency"].(string)
	if !ok {
		return fmt.Errorf("invalid currency format")
	}

	if strings.ToUpper(currency) != "VND" {
		return fmt.Errorf("request payment failed")
	}

	approvedStr, _ := billingAffiliateBalance["approved_balance"].(string)
	bonusStr, _ := billingAffiliateBalance["bonus_balance"].(string)
	referralStr, _ := billingAffiliateBalance["referral_balance"].(string)

	approved, err1 := strconv.ParseFloat(approvedStr, 64)
	bonus, err2 := strconv.ParseFloat(bonusStr, 64)
	referral, err3 := strconv.ParseFloat(referralStr, 64)

	if err1 != nil || err2 != nil || err3 != nil {
		return fmt.Errorf("invalid balance value")
	}

	total := approved + bonus + referral

	hotFixPaymentMethodThreshold := os.Getenv("PAYMENT_THRESHOLD")
	paymentThreshold, err := strconv.ParseFloat(hotFixPaymentMethodThreshold, 64)
	if err != nil {
		return fmt.Errorf("invalid hot fix payment threshold value")
	}

	if total <= 0 {
		return fmt.Errorf("insufficient balance")
	}

	if total < paymentThreshold {
		return fmt.Errorf("minimum withdraw amount not reached")
	}

	return nil
}

