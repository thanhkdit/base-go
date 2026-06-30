package controllers

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/configs"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/affiliate/requests/affiliate_requests"
	"go-base-api/app/modules/affiliate/requests/payment_method"
	"go-base-api/app/modules/affiliate/requests/report_requests"
	"go-base-api/app/modules/affiliate/requests/transaction_requests"
	"go-base-api/app/modules/affiliate/services"
	"go-base-api/app/modules/affiliate/transforms"
	"go-base-api/app/modules/affiliate/transforms/affiliate_transforms"
	"go-base-api/app/modules/affiliate/transforms/report_transforms"
	"go-base-api/app/modules/affiliate/transforms/transaction_transforms"
	"net/http"
)

type AffiliateController struct {
	AffiliateService *services.AffiliateService
}

func NewAffiliateController(affiliateService *services.AffiliateService) *AffiliateController {
	return &AffiliateController{
		AffiliateService: affiliateService,
	}
}

func (ac *AffiliateController) GetRankUser(c *gin.Context) {
	body := map[string]interface{}{
		"affiliate_id": helpers.GetCurrentUser(c).ID,
	}

	response, err := ac.AffiliateService.ApiService.Post(c, "/dinos-point/get-rank-user", nil, body, nil)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())

		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	if jsonResponse["code"].(float64) != 200 {
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["message"])

		return
	}

	result := transforms.GetRankUserToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}

func (ac *AffiliateController) GetRank(c *gin.Context) {
	response, err := ac.AffiliateService.ApiService.Post(c, "/dinos-point/get-rank", nil, nil, nil)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())

		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	if jsonResponse["code"].(float64) != 200 {
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["message"])

		return
	}

	result := transforms.GetRankToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}

func (ac *AffiliateController) GetMission(c *gin.Context) {
		response, err := ac.AffiliateService.ApiService.Post(c, "/dinos-point/get-mission", nil, nil, nil)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)
	tasks := transforms.GetMissionToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, tasks)
}

func (ac *AffiliateController) GetReward(c *gin.Context) {
	response, err := ac.AffiliateService.ApiService.Post(c, "/dinos-point/get-rewards", nil, nil, nil)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)
	tasks := transforms.GetRewardToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, tasks)
}

func (ac *AffiliateController) GetRewardHistories(c *gin.Context) {
	event := c.Query("event")
	page := c.DefaultQuery("page", "1")
	perPage := c.DefaultQuery("perPage", "10")

	body := map[string]interface{}{
		"event":   event,
		"page":    page,
		"perPage": perPage,
	}

	response, err := ac.AffiliateService.ApiService.Post(c, "/dinos-point/get-reward-histories", nil, body, nil)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)
	tasks := transforms.GetRewardHistoriesToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, tasks)
}

func (ac *AffiliateController) HandleRewardExchanges(c *gin.Context) {
	var req map[string]interface{}

	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	body := map[string]interface{}{
		"gift_id": req["gift_id"],
	}

	response, err := ac.AffiliateService.ApiService.Post(c, "/dinos-point/add-dinos-point-affiliate", nil, body, nil)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	filtered := gin.H{
		"code":   jsonResponse["code"],
		"name":   jsonResponse["name"],
		"status": jsonResponse["status"],
	}

	c.JSON(http.StatusOK, filtered)
}


func (ac *AffiliateController) AddDinosPointAffiliate(c *gin.Context) {
	var req map[string]interface{}

	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	login := false
	if action, ok := req["action"].(bool); ok && action {
		login = true
	}

	body := map[string]interface{}{
		"login":       login,
		"platform_id": uint(configs.PlatformTingX),
		"event":       req["event"],
	}

	response, err := ac.AffiliateService.ApiService.Post(c, "/dinos-point/add-dinos-point-affiliate", nil, body, nil)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	event, ok := req["event"].(string)
	if ok && event != "" {
		c.JSON(http.StatusOK, gin.H{
			"success": jsonResponse["status"],
			"message": jsonResponse["message"],
			"code":    jsonResponse["code"],
		})
		return
	}

	tasks := transforms.ChildMissionToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, tasks)
}

func (ac *AffiliateController) CreatePaymentMethod(c *gin.Context) {
	var input *payment_method.CreatePaymentMethodRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}
	input.SetDefaultValues()

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))

		return
	}

	body, err := helpers.StructToMapInterface(&input)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	response, err := ac.AffiliateService.ApiService.Post(c, "/affiliate/billing/affiliates-payments-methods/create", nil, body, nil)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())

		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	if jsonResponse["code"].(float64) < 200 || jsonResponse["code"].(float64) >= 300 {
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["message"])

		return
	}

	result := transforms.CreatePaymentMethodToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}

func (ac *AffiliateController) UpdatePaymentMethod(c *gin.Context) {
	var input payment_method.UpdatePaymentMethodRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}
	input.SetDefaultValues()

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))

		return
	}

	body, err := helpers.StructToMapInterface(&input)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	response, err := ac.AffiliateService.ApiService.Put(c, "/affiliate/billing/affiliates-payments-methods/view-update", nil, body, nil)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)

		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	if jsonResponse["code"].(float64) != 200 {
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["message"])

		return
	}

	result := transforms.UpdatePaymentMethodToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}

func (ac *AffiliateController) GetTransactions(c *gin.Context) {
	var query transaction_requests.GetTransactionsQueryRequest
	var payload transaction_requests.GetTransactionsPayloadRequest

	// Bind query string
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}
	query.SetDefaultValues()

	if err := query.ValidateQueryRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	// Bind JSON payload
	if err := c.ShouldBindJSON(&payload); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := payload.ValidatePayloadRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	queryParams, err := helpers.StructToMapString(&query)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	bodyParams, err := helpers.StructToMapInterface(&payload)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	response, err := ac.AffiliateService.ApiService.Post(c, "/affiliate/reports/conversions", queryParams, bodyParams, nil)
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
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["data"])

		return
	}

	result := transaction_transforms.GetTransactionsToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}

func (ac *AffiliateController) UpdateSettings(c *gin.Context) {
	var input affiliate_requests.UpdateAffiliateSettingsRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))

		return
	}

	err := ac.AffiliateService.UpdateSettings(c, &input)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	helpers.ResponseHttpSuccess(c, "Update setting success")
}

func (ac *AffiliateController) UpdateIDCard(c *gin.Context) {
	var input affiliate_requests.UpdateIDCardRequest

	// Bind multipart form data
	if err := c.ShouldBind(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	// Validate request
	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	err := ac.AffiliateService.UpdateIDCard(c, &affiliate_requests.UpdateIDCardRequest{
		BirthDay:             input.BirthDay,
		IssueDate:            input.IssueDate,
		PlaceOfIssue:         input.PlaceOfIssue,
		IdentificationNumber: input.IdentificationNumber,
	})

	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	helpers.ResponseHttpSuccess(c, "Update identification card success")
}

func (ac *AffiliateController) GetIDCard(c *gin.Context) {
	user := helpers.GetCurrentUser(c)
	result := affiliate_transforms.IDCardToMap(user)

	helpers.ResponseHttpSuccess(c, result)
}

func (ac *AffiliateController) GetAffiliateReports(c *gin.Context) {
	var query report_requests.GetAffiliateReportQueryRequest
	var payload report_requests.GetAffiliateReportPayloadRequest

	// Bind query string
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}
	query.SetDefaultValues()

	if err := query.ValidateQueryRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	// Bind JSON payload
	if err := c.ShouldBindJSON(&payload); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := payload.ValidatePayloadRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	queryParams, err := helpers.StructToMapString(&query)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	bodyParams, err := helpers.StructToMapInterface(&payload)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	response, err := ac.AffiliateService.ApiService.Post(c, "/affiliate/reports/statistics", queryParams, bodyParams, nil)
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
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["data"])

		return
	}

	result := report_transforms.GetAffiliateReportsToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}

func (ac *AffiliateController) DeleteAccount(c *gin.Context) {
	var input affiliate_requests.DeleteAccountRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))

		return
	}

	body, err := helpers.StructToMapInterface(&input)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	response, err := ac.AffiliateService.ApiService.Delete(c, "/affiliates/delete-account", nil, body, nil)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)

		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	if jsonResponse["code"].(float64) != 200 {
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["message"])

		return
	}

	helpers.ResponseHttpSuccess(c, "Affiliate has been deleted successfully")
}

func (ac *AffiliateController) UpdateIsCompletedTutorial(c *gin.Context) {
	var input affiliate_requests.UpdateIsCompletedTutorialRequest

	// Bind multipart form data
	if err := c.ShouldBind(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	// Validate request
	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	user := helpers.GetCurrentUser(c)
	user.IsCompletedTutorial = input.IsCompletedTutorial
	err := ac.AffiliateService.Updates(user)

	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	helpers.ResponseHttpSuccess(c, "Completed tutorial success")
}

func (ac *AffiliateController) UpdateFavoriteCategories(c *gin.Context) {
	var input affiliate_requests.UpdateFavoriteCategoriesRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	err := ac.AffiliateService.UpdateFavoriteCategories(c, &input)

	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	bodyPoint := map[string]interface{}{
		"login":       true,
		"platform_id": uint(configs.PlatformTingX),
		"event":       "complete_survey",
	}

	_, _ = ac.AffiliateService.ApiService.Post(
		c,
		"/dinos-point/add-dinos-point-affiliate",
		nil,
		bodyPoint,
		nil,
	)

	helpers.ResponseHttpSuccess(c, "Update favorite categories success")
}

func (ac *AffiliateController) GetFavoriteCategories(c *gin.Context) {
	items, err := ac.AffiliateService.GetFavoriteCategories(c)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var result []gin.H
	for _, item := range items {
		result = append(result, gin.H{
			"id":    item.ID,
			"title": item.Title,
		})
	}

	if result == nil {
		result = []gin.H{}
	}

	helpers.ResponseHttpSuccess(c, result)
}
