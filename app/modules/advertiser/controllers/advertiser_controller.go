package controllers

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/advertiser/requests"
	"go-base-api/app/modules/advertiser/services"
	"go-base-api/app/modules/advertiser/transforms"
	"net/http"
)

type AdvertiserController struct {
	AdvertiserService *services.AdvertiserService
}

// NewAdvertiserController initializes a new AdvertiserController.
func NewAdvertiserController(advertiserService *services.AdvertiserService) *AdvertiserController {
	return &AdvertiserController{
		AdvertiserService: advertiserService,
	}
}

func (ac *AdvertiserController) GetAdvertisersByTag(c *gin.Context) {
	var input requests.GetAdvertisersByTagRequest

	if err := c.BindQuery(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	advertisers, err := ac.AdvertiserService.GetAdvertisersByTag(input.TagID)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err)
	}

	result := transforms.GetAdvertisersByTagTransform(advertisers)

	helpers.ResponseHttpSuccess(c, result)
}
