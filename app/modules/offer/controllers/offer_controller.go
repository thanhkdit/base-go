package controllers

import (
	"errors"
	"fmt"
	"go-base-api/app/configs"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/offer/dto"
	"go-base-api/app/modules/offer/models"
	"go-base-api/app/modules/offer/requests"
	"go-base-api/app/modules/offer/services"
	"go-base-api/app/modules/offer/transforms"
	sharedDto "go-base-api/app/shared/dto"
	"go-base-api/global"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/url"
	"strings"
)

type OfferController struct {
	OfferService      *services.OfferService
	OfferImageService *services.OfferImageService
}

// NewOfferController initializes a new OfferController.
func NewOfferController(offerService *services.OfferService, offerImageService *services.OfferImageService) *OfferController {
	return &OfferController{
		OfferService:      offerService,
		OfferImageService: offerImageService,
	}
}

func (oc *OfferController) Show(c *gin.Context) {
	lang := c.DefaultQuery("lang","vn")

	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	offer, err := oc.OfferService.FindOfferPublicByID(uint(id), lang, []sharedDto.RelationQuery{
		{
			Name: "Advertiser",
		},
		{
			Name: "OfferCategoryItems.CategoryItem.CategoryGroups",
		},
		{
			Name: "OfferGoals",
			Scope: func(db *gorm.DB) *gorm.DB {
				return db.
					Select("id", "payout", "payout_for_affiliate", "offer_id", "type").
					Where("is_default = ?", models.OfferGoalDefault)
			},
		},
	})

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	ecommerceSetting, err := oc.OfferService.GetOfferEcommerceSetting(uint(id))
	if err != nil && !helpers.IsRecordNotFound(err) {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	result := transforms.ShowTransform(offer, ecommerceSetting)

	helpers.ResponseSuccess(c, result)
}

func (oc *OfferController) GetTagsInCategoryInsurance(c *gin.Context) {
	tags, err := oc.OfferService.GetTagsInCategoryInsurance()
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
	}

	result := transforms.GetTagsInCategoryInsuranceTransform(tags)

	helpers.ResponseSuccess(c, result)
}

func (oc *OfferController) GetOffers(c *gin.Context) {
	var req requests.GetOffersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := req.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	lang := c.DefaultQuery("lang", "vn")
	page, perPage, hasPagination := helpers.GetPagination(c)

	offers, pagination, err := oc.OfferService.GetOffers(req, page, perPage, lang)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	if hasPagination {
		result := map[string]interface{}{
			"data":       transforms.GetOffersByCategoryToMap(offers),
			"pagination": pagination,
		}

		helpers.ResponseSuccess(c, result)
		return
	}

	result := transforms.GetOffersByCategoryToMap(offers)
	helpers.ResponseSuccess(c, result)
}

func (oc *OfferController) GetOffersList(c *gin.Context) {
	page, perPage, _ := helpers.GetPagination(c)
	sortField := c.DefaultQuery("sortField", "id")
	sortDirection := c.DefaultQuery("sortDirection", "asc")
	search := c.Query("search")

	offers, pagination, err := oc.OfferService.GetOffersList(page, perPage, sortField, sortDirection, search)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	var items []gin.H
	for _, o := range offers {
		items = append(items, gin.H{
			"id":    o.ID,
			"title": o.Title,
		})
	}

	helpers.ResponseSuccess(c, gin.H{
		"data":       items,
		"pagination": pagination,
	})
}

func (oc *OfferController) handleGetOffersByCategory(c *gin.Context, category configs.OfferCategory) {
	search := c.DefaultQuery("search","")
	lang := c.DefaultQuery("lang","vn")
	page, perPage, hasPagination := helpers.GetPagination(c)

	var isFeatured *int
	if queryVal := c.Query("is_featured"); queryVal != "" {
		if val, err := strconv.Atoi(queryVal); err == nil {
			isFeatured = &val
		}
	}

	offers, pagination, err := oc.OfferService.GetOffersByCategory(category, search, isFeatured, page, perPage, lang)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	if hasPagination {
		result := map[string]interface{}{
			"data":      transforms.GetOffersByCategoryToMap(offers),
			"pagination": pagination,
		}

		helpers.ResponseSuccess(c, result)
		return
	}

	result := transforms.GetOffersByCategoryToMap(offers)
	helpers.ResponseSuccess(c, result)
}


func (oc *OfferController) GetOffersByCategoryFinance(c *gin.Context) {
	oc.handleGetOffersByCategory(c, configs.CategoryFinance)
}

func (oc *OfferController) GetOffersByCategoryComestic(c *gin.Context) {
	oc.handleGetOffersByCategory(c, configs.CategoryCosmetic)
}

func (oc *OfferController) GetOffersInsuranceByTag(c *gin.Context) {
	lang := c.DefaultQuery("lang","vn")
	page, perPage, hasPagination := helpers.GetPagination(c)

	var input requests.GetOffersByTagRequest

	if err := c.ShouldBind(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	offers, pagination, err := oc.OfferService.GetOffersInsuranceByTag(input.TagID, input, page, perPage, lang)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	if hasPagination {
		result := map[string]interface{}{
			"data":      transforms.GetOffersByTagTransform(offers),
			"pagination": pagination,
		}

		helpers.ResponseHttpSuccess(c, result)
		return
	}

	result := transforms.GetOffersByTagTransform(offers)
	helpers.ResponseSuccess(c, result)
}

func (oc *OfferController) GetOfferSteps(c *gin.Context) {

	idParam := c.Param("id")
	id, err := helpers.ParseToUint(idParam)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
	}

	steps, err := oc.OfferService.GetOfferSteps(id)

	result := transforms.GetOfferStepsTransform(steps)
	helpers.ResponseHttpSuccess(c, result)
}

func (oc *OfferController) GetTrackingLink(c *gin.Context) {
	idParam := c.Param("id")
	offerId, err := helpers.ParseToUint(idParam)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	user := helpers.GetCurrentUser(c)

	trackingDomain, err := oc.OfferService.GetOfferTrackingDomain(offerId)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	if trackingDomain == "" {
		trackingDomain = global.Config.DinosUrl
	}
	trackingLink := fmt.Sprintf("%s/click?o=%d&a=%d", trackingDomain, offerId, user.ID)

	shortLink, _ := oc.OfferService.GetShortLink(trackingLink)

	result := transforms.GetTrackingLinkToMap(trackingLink, shortLink)

	helpers.ResponseHttpSuccess(c, result)
}

func (oc *OfferController) GetOfferTransactions(c *gin.Context) {
	idParam := c.Param("id")
	offerId, err := helpers.ParseToUint(idParam)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
	}

	var query requests.GetOfferTransactionsQueryRequest
	var payload requests.GetOfferTransactionsPayloadRequest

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

	payload.Filters.Offers = fmt.Sprintf("%d", offerId)
	payload.Filters.Statuses = fmt.Sprintf("%d", configs.ConversionStatusApproved)
	bodyParams, err := helpers.StructToMapInterface(&payload)

	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	response, err := oc.OfferService.ApiService.Post(c, "/affiliate/reports/conversions", queryParams, bodyParams, nil)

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

	result := transforms.GetOfferTransactionsToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}

func (oc *OfferController) GetOfferTotalPayout(c *gin.Context) {
	idParam := c.Param("id")
	offerId, err := helpers.ParseToUint(idParam)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
	}

	var query requests.GetOfferReportStatisticQueryRequest
	var payload requests.GetAffiliateReportPayloadRequest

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

	payload.Filters.Offers = fmt.Sprintf("%d", offerId)
	payload.RangeFrom = "2022-01-01"
	payload.RangeTo = helpers.GetDayStr()
	bodyParams, err := helpers.StructToMapInterface(&payload)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	response, err := oc.OfferService.ApiService.Post(c, "/affiliate/reports/statistics", queryParams, bodyParams, nil)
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

	result := transforms.GetOfferReportStatisticToMap(jsonResponse)

	helpers.ResponseHttpSuccess(c, result)
}

func (oc *OfferController) GetPromptSettingForOffer(c *gin.Context) {
	user := helpers.GetCurrentUser(c)
	if user == nil || user.ID == 0 {
		helpers.ResponseError(c, http.StatusUnauthorized, "unauthorized.")
		return
	}

	offerID := c.Param("id")
	offerPromptSetting, err := oc.OfferService.GetPromptSettingByOfferId(offerID)

	if err != nil && !helpers.IsRecordNotFound(err) {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	offerRemaining, dailyRemaining := oc.OfferService.GetPostGenerationLimit(user.ID, offerID)

	result := transforms.GetPromptSettingForOfferToMap(offerPromptSetting, offerRemaining, dailyRemaining)

	helpers.ResponseHttpSuccess(c, result)
}

func (oc *OfferController) GeneratePost(c *gin.Context) {
	user := helpers.GetCurrentUser(c)
	if user == nil || user.ID == 0 {
		helpers.ResponseError(c, http.StatusUnauthorized, "unauthorized.")
		return
	}

	var req requests.GeneratePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := req.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	offerID := c.Param("id")
	context := c.Request.Context()
	content, err := oc.OfferService.GeneratePost(context, user.ID, offerID, req.Prompt, global.Config.MaxToken, global.Config.Temperature)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	offerRemaining, dailyRemaining := oc.OfferService.GetPostGenerationLimit(user.ID, offerID)

	helpers.ResponseHttpSuccess(c, dto.GeneratePostResponse{
		Content:        content,
		OfferRemaining: offerRemaining,
		DailyRemaining: dailyRemaining,
	})
}

func (oc *OfferController) GetOfferImages(c *gin.Context) {
	idParam := c.Param("id")
	offerId, err := helpers.ParseToUint(idParam)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, "invalid offer id")
		return
	}

	imageType := c.DefaultQuery("type", "")

	images, err := oc.OfferImageService.GetImagesByOfferID(offerId, imageType)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	result := transforms.GetOfferImagesTransform(images)
	helpers.ResponseHttpSuccess(c, result)
}

func (oc *OfferController) GetCategoryGroups(c *gin.Context) {
	params := map[string]string{
		"is_offer_group": "1",
	}
	oc.fetchAndRespondCategoryItems(c, params)
}

func (oc *OfferController) GetCategoryItems(c *gin.Context) {
	user := helpers.GetCurrentUser(c)
	var items []models.CategoryItem
	var err error

	if user != nil && user.FavoriteCategories != "" {
		items, err = oc.OfferService.GetFavoriteCategories(user.FavoriteCategories)
	} else {
		items, err = oc.OfferService.GetActiveCategoryItems()
	}

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	var result []gin.H
	for _, item := range items {
		result = append(result, gin.H{
			"id":    item.ID,
			"title": item.Title,
			"image": item.Image,
		})
	}

	if result == nil {
		result = []gin.H{}
	}

	helpers.ResponseSuccess(c, result)
}

func (oc *OfferController) fetchAndRespondCategoryItems(c *gin.Context, params map[string]string) {
	response, err := oc.OfferService.ApiService.Get(c, "/platform/offers/category-items", params, nil, nil)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	if jsonResponse == nil {
		helpers.ResponseError(c, http.StatusInternalServerError, errors.New("failed to parse API response"))
		return
	}

	c.JSON(http.StatusOK, jsonResponse)
}

func (oc *OfferController) CreateDeepLink(c *gin.Context) {
	var req requests.CreateDeepLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := req.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	// Get tracking domain
	trackingDomain, err := oc.OfferService.GetOfferTrackingDomain(req.OfferID)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}
	if trackingDomain == "" {
		trackingDomain = global.Config.DinosUrl
	}
	baseTrackingLink := fmt.Sprintf("%s/click?o=%d&a=%d", trackingDomain, req.OfferID, req.AffiliateID)

	// Get ecommerce settings
	setting, err := oc.OfferService.GetOfferEcommerceSetting(req.OfferID)
	if err != nil && !helpers.IsRecordNotFound(err) {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
		return
	}

	// Construct deep link if active
	if setting != nil && setting.IsActive == 1 && (setting.OriginLink != "" || setting.EcommercePrefix != "") {
		targetUrl := req.ProductLink
		if targetUrl == "" {
			targetUrl = setting.OriginLink
		} else if !strings.HasPrefix(targetUrl, "http") && setting.OriginLink != "" {
			targetUrl = setting.OriginLink + targetUrl
		}

		// Encode targetUrl + suffix
		encodedPart := url.QueryEscape(targetUrl + setting.EcommerceSuffix)
		deepLinkValue := setting.EcommercePrefix + encodedPart

		// Final link
		resultLink := fmt.Sprintf("%s&deep_link=%s", baseTrackingLink, deepLinkValue)
		shortLink, _ := oc.OfferService.GetShortLink(resultLink)
		helpers.ResponseHttpSuccess(c, transforms.GetTrackingLinkToMap(resultLink, shortLink))
		return
	}

	// Default tracking link
	shortLink, _ := oc.OfferService.GetShortLink(baseTrackingLink)
	helpers.ResponseHttpSuccess(c, transforms.GetTrackingLinkToMap(baseTrackingLink, shortLink))
}
