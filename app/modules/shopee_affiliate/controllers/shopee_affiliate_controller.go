package controllers

import (
	"encoding/json"
	"fmt"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/shopee_affiliate/models"
	"go-base-api/app/modules/shopee_affiliate/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type ShopeeAffiliateController struct {
	ShopeeAffiliateService *services.ShopeeAffiliateService
}

func NewShopeeAffiliateController(shopeeAffiliateService *services.ShopeeAffiliateService) *ShopeeAffiliateController {
	return &ShopeeAffiliateController{
		ShopeeAffiliateService: shopeeAffiliateService,
	}
}

// GetProductOffers handles fetching the list of Shopee products/offers
func (sac *ShopeeAffiliateController) GetProductOffers(c *gin.Context) {
	var req models.ShopeeProductOffersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Default fallback values if not provided
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	data, err := sac.ShopeeAffiliateService.GetProductOffers(req)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	if data == nil {
		helpers.ResponseSuccess(c, models.ShopeeProductOfferResponse{
			Nodes: []models.ShopeeProductOffer{},
			PageInfo: models.ShopeePageInfo{
				Page:        req.Page,
				Limit:       req.Limit,
				HasNextPage: false,
			},
		})
		return
	}

	helpers.ResponseSuccess(c, data)
}

// GenerateSignature handles the signature generation request (for testing/utility)
func (sac *ShopeeAffiliateController) GenerateSignature(c *gin.Context) {
	var input struct {
		Payload   map[string]interface{} `json:"payload"`
		Timestamp string                 `json:"timestamp"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	payloadBytes, err := json.Marshal(input.Payload)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	timestamp := input.Timestamp
	if timestamp == "" {
		timestamp = fmt.Sprintf("%d", time.Now().Unix())
	}

	signature := sac.ShopeeAffiliateService.GenerateSignature(payloadBytes, timestamp)

	helpers.ResponseSuccess(c, gin.H{
		"timestamp": timestamp,
		"signature": signature,
		"app_id":    sac.ShopeeAffiliateService.AppID,
	})
}

// CallShopeeAPI calls the Shopee Affiliate GraphQL API directly
func (sac *ShopeeAffiliateController) CallShopeeAPI(c *gin.Context) {
	var queryPayload map[string]interface{}
	if err := c.ShouldBindJSON(&queryPayload); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	data, err := sac.ShopeeAffiliateService.CallShopeeAPI(queryPayload)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.ResponseSuccess(c, data)
}

// GenerateShortLink handles generating a short link using Shopee Affiliate API
func (sac *ShopeeAffiliateController) GenerateShortLink(c *gin.Context) {
	var req models.ShopeeShortLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	shortLink, err := sac.ShopeeAffiliateService.GenerateShortLink(req)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.ResponseSuccess(c, gin.H{
		"shortLink": shortLink,
	})
}

// CreateShopeeTrackingLink handles generating a tracking link using Shopee Affiliate API with redirection/click_id retrieval
func (sac *ShopeeAffiliateController) CreateShopeeTrackingLink(c *gin.Context) {
	var input models.ShopeeTrackingLinkRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	var offerID string
	if input.OfferID != nil {
		offerID = fmt.Sprintf("%v", input.OfferID)
	}

	user := helpers.GetCurrentUser(c)
	affiliateID := fmt.Sprintf("%d", user.ID)

	data, err := sac.ShopeeAffiliateService.CreateShopeeTrackingLink(input.ProductLink, affiliateID, offerID, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.ResponseSuccess(c, data)
}

// GetConversionReport handles fetching the conversion report from Shopee Affiliate API
func (sac *ShopeeAffiliateController) GetConversionReport(c *gin.Context) {
	var req models.ShopeeConversionReportRequest
	// Support both JSON body and Query params
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			helpers.ResponseError(c, http.StatusBadRequest, err.Error())
			return
		}
	} else {
		if err := c.ShouldBindQuery(&req); err != nil {
			helpers.ResponseError(c, http.StatusBadRequest, err.Error())
			return
		}
	}

	fetchAllStr := c.Query("fetch_all")
	if fetchAllStr == "true" {
		data, err := sac.ShopeeAffiliateService.GetAllConversionReports(req)
		if err != nil {
			helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
			return
		}
		helpers.ResponseSuccess(c, data)
		return
	}

	data, err := sac.ShopeeAffiliateService.GetConversionReport(req)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.ResponseSuccess(c, data)
}

// HandleRedirect handles the 302 redirect from Dinos tracking link
// Dinos should redirect to this endpoint with GET method and include click_id and affiliate_id in the query string
// Example: GET /shopee-affiliate/redirect?product_link=https://shopee.vn/xxx&affiliate_id=3&click_id=123456
func (sac *ShopeeAffiliateController) HandleRedirect(c *gin.Context) {
	productLink := c.Query("product_link")
	affiliateID := c.Query("affiliate_id")
	clickID := c.Query("click_id")

	if productLink == "" {
		c.String(http.StatusBadRequest, "Missing product_link parameter")
		return
	}

	// Prepare SubIDs with click_id and affiliate_id
	var subIDs []string
	if clickID != "" {
		subIDs = append(subIDs, clickID)
	}
	if affiliateID != "" {
		subIDs = append(subIDs, affiliateID)
	}

	// Generate Shopee Short Link
	req := models.ShopeeShortLinkRequest{
		OriginURL: productLink,
		SubIDs:    subIDs,
	}

	shortLink, err := sac.ShopeeAffiliateService.GenerateShortLink(req)
	if err != nil {
		// Fallback to original product link if generation fails
		c.Redirect(http.StatusFound, productLink)
		return
	}

	// Redirect user to Shopee Short Link
	c.Redirect(http.StatusFound, shortLink)
}

// SyncDailyConversions handles the automatic fetching of conversions for a specific day
func (sac *ShopeeAffiliateController) SyncDailyConversions(c *gin.Context) {
	// Determine time range. By default, fetch "yesterday".
	// If ?day=today is passed, fetch today.
	// If ?day=YYYY-MM-DD is passed (e.g. 2026-05-15), fetch that specific day.
	startDateParam := c.Query("start_date")
	endDateParam := c.Query("end_date")
	daysBackParam := c.Query("days_back")
	dayParam := c.Query("day")
	now := time.Now()
	var start, end time.Time

	if daysBackParam != "" {
		days, err := strconv.Atoi(daysBackParam)
		if err != nil || days < 0 {
			helpers.ResponseError(c, http.StatusBadRequest, "Invalid days_back format. Must be a non-negative integer")
			return
		}
		// Fetch from N days ago until today
		start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -days)
		end = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
	} else if startDateParam != "" && endDateParam != "" {
		parsedStart, err := time.ParseInLocation("2006-01-02", startDateParam, now.Location())
		if err != nil {
			helpers.ResponseError(c, http.StatusBadRequest, "Invalid start_date format. Use YYYY-MM-DD")
			return
		}
		parsedEnd, err := time.ParseInLocation("2006-01-02", endDateParam, now.Location())
		if err != nil {
			helpers.ResponseError(c, http.StatusBadRequest, "Invalid end_date format. Use YYYY-MM-DD")
			return
		}
		start = time.Date(parsedStart.Year(), parsedStart.Month(), parsedStart.Day(), 0, 0, 0, 0, now.Location())
		end = time.Date(parsedEnd.Year(), parsedEnd.Month(), parsedEnd.Day(), 23, 59, 59, 0, now.Location())
	} else if dayParam == "today" {
		start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		end = now
	} else if dayParam != "" {
		// Try to parse specific date
		parsedDate, err := time.ParseInLocation("2006-01-02", dayParam, now.Location())
		if err != nil {
			helpers.ResponseError(c, http.StatusBadRequest, "Invalid date format. Use YYYY-MM-DD")
			return
		}
		start = time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, now.Location())
		end = time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 23, 59, 59, 0, now.Location())
	} else {
		// default: yesterday
		yesterday := now.AddDate(0, 0, -1)
		start = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, yesterday.Location())
		end = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 23, 59, 59, 0, yesterday.Location())
	}

	result, err := sac.ShopeeAffiliateService.SyncConversions(start, end)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.ResponseSuccess(c, result)
}

