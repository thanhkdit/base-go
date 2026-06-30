package controllers

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/affiliate/transforms"
	"go-base-api/app/modules/billing_invoice/requests/billing_invoice_requests"
	"go-base-api/app/modules/billing_invoice/services"
	"go-base-api/app/modules/billing_invoice/transforms/billing_invoice_transforms"
	"net/http"
)

type BillingInvoiceController struct {
	BillingInvoiceService *services.BillingInvoiceService
}

func NewBillingInvoiceController(invoiceService *services.BillingInvoiceService) *BillingInvoiceController {
	return &BillingInvoiceController{
		BillingInvoiceService: invoiceService,
	}
}

func (controller *BillingInvoiceController) Index(c *gin.Context) {
	var input billing_invoice_requests.GetBillingInvoiceRequest

	if err := c.BindQuery(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}
	input.SetDefaultValues()

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	params, err := helpers.StructToMapString(&input)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	response, err := controller.BillingInvoiceService.ApiService.Get(c, "/affiliate/billing/invoices/index", params, nil, nil)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())

		return
	}

	jsonResponse := helpers.ResponseJsonWithPaging(c, response)

	dataBody, ok := jsonResponse["data"].(map[string]interface{})
	if !ok {
		helpers.ResponseError(c, http.StatusInternalServerError, "Can not get data body")
	}

	if dataBody["code"].(float64) != 200 {
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["message"])

		return
	}

	result := billing_invoice_transforms.GetBillingInvoicesToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}

func (controller *BillingInvoiceController) GetBalances(c *gin.Context) {
	jsonResponse, err := controller.getAffiliateBalances(c)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	result := transforms.GetBalancesToMap(jsonResponse)
	helpers.ResponseHttpSuccess(c, result)
}

func (controller *BillingInvoiceController) getAffiliateBalances(c *gin.Context) (map[string]interface{}, error) {
	response, err := controller.BillingInvoiceService.ApiService.Get(
		c,
		"/affiliate/billing/affiliates/balances",
		nil,
		nil,
		nil,
	)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	jsonResponse := helpers.ResponseToJson(c, response)

	code, ok := jsonResponse["code"].(float64)
	if !ok || int(code) != http.StatusOK {
		return nil, fmt.Errorf("%v", jsonResponse["message"])
	}

	return jsonResponse, nil
}


func (controller *BillingInvoiceController) SendPaymentRequest(c *gin.Context) {
	var input billing_invoice_requests.SendPaymentRequest

	input.SetDefaultValues()
	user := helpers.GetCurrentUser(c)
	input.AffiliateID = user.ID

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	body, err := helpers.StructToMapInterface(&input)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	// Validate Withdraw before request to dinos
	/*balanceResponse, err := controller.getAffiliateBalances(c)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	if err := controller.BillingInvoiceService.ValidateWithdraw(balanceResponse); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}*/

	response, err := controller.BillingInvoiceService.ApiService.Put(c, "/affiliate/billing/invoices/send-payment-request", nil, body, nil)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())

		return
	}
	defer response.Body.Close()

	jsonResponse := helpers.ResponseToJson(c, response)

	if jsonResponse["code"].(float64) != 200 {
		message := "unknown error"
		if msgVal, ok := jsonResponse["message"]; ok {
			if msg, ok := msgVal.(string); ok {
				message = msg
			}
		}
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["info"], message)

		return
	}

	result := billing_invoice_transforms.SendPaymentRequestToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}
