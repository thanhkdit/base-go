package controllers

import (
	"net/http"

	"go-base-api/app/helpers"
	"go-base-api/app/modules/banner/requests/banner_requests"
	"go-base-api/app/modules/banner/services"
	"go-base-api/app/modules/banner/transforms"
	"go-base-api/app/shared/models"

	"github.com/gin-gonic/gin"
)

type BannerController struct {
	BannerService *services.BannerService
}

// NewBannerController initializes a new BannerController.
func NewBannerController(bannerService *services.BannerService) *BannerController {
	return &BannerController{
		BannerService: bannerService,
	}
}

// GetBanners retrieves a paginated list of banners
func (bc *BannerController) GetBanners(c *gin.Context) {
	var request banner_requests.ListBannerRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	request.SetDefaultValues()

	if err := request.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	// Lấy dữ liệu từ service với đầy đủ các tham số request
	banners, total, err := bc.BannerService.GetBanners(&request)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	// Transform dữ liệu trước khi trả về
	transformedBanners := transforms.GetBannersToMap(banners)

	// Tạo response với pagination đã được đơn giản hóa
	helpers.ResponseJsonWithPagination(c, models.PaginationData{
		Data:     transformedBanners,
		Page:     request.Page,
		PageSize: request.PageSize,
		Total:    total,
	})
}
