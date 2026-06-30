package controllers

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/payment_method/services"
	"go-base-api/app/modules/payment_method/transforms"
	"net/http"
)

type PaymentMethodController struct {
	PaymentMethodService *services.PaymentMethodService
}

// NewPaymentMethodController initializes a new PaymentMethodController.
func NewPaymentMethodController(paymentMethodService *services.PaymentMethodService) *PaymentMethodController {
	return &PaymentMethodController{
		PaymentMethodService: paymentMethodService,
	}
}

func (con *PaymentMethodController) GetAffiliatePaymentMethods(c *gin.Context) {
	response, err := con.PaymentMethodService.ApiService.Get(c, "/affiliate/billing/affiliates-payments-methods", nil, nil, nil)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())

		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	if jsonResponse["code"].(float64) != 200 {
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["message"])

		return
	}

	result := transforms.GetPaymentMethodsToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}
