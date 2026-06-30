package controllers

import (
	"fmt"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/product/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AccessTradeController struct {
	AccessTradeService *services.AccessTradeService
}

func NewAccessTradeController(accessTradeService *services.AccessTradeService) *AccessTradeController {
	return &AccessTradeController{
		AccessTradeService: accessTradeService,
	}
}

func (atc *AccessTradeController) GetTikTokShopProducts(c *gin.Context) {
	queryParams := c.Request.URL.Query()

	if queryParams.Get("sort_field") == "" {
		queryParams.Set("sort_field", "RECOMMENDED")
	}
	if queryParams.Get("sort_order") == "" {
		queryParams.Set("sort_order", "DESC")
	}
	if queryParams.Get("limit") == "" {
		queryParams.Set("limit", "20")
	}

	data, err := atc.AccessTradeService.GetTikTokShopProducts(queryParams)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.ResponseSuccess(c, data)
}

func (atc *AccessTradeController) CreateTikTokTrackingLink(c *gin.Context) {
	var input struct {
		ProductURL string      `json:"product_url"`
		OfferID    interface{} `json:"offer_id"`
		DetailLink string      `json:"detail_link"`
	}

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

	data, err := atc.AccessTradeService.CreateTikTokTrackingLink(input.DetailLink, affiliateID, offerID, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.ResponseSuccess(c, data)
}
