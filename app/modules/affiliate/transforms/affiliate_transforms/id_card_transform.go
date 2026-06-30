package affiliate_transforms

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/affiliate/models"
	"go-base-api/global/global_services"
)

func IDCardToMap(affiliate *models.UsersAffiliates) gin.H {
	imageFront := ""
	imageBack := ""

	if affiliate.ImageFrontIDCard != "" {
		imageFront = global_services.StorageService.GetBaseUrl() + "/users/" + helpers.TrimSlashes(affiliate.ImageFrontIDCard)
	}
	if affiliate.ImageBackIDCard != "" {
		imageBack = global_services.StorageService.GetBaseUrl() + "/users/" + helpers.TrimSlashes(affiliate.ImageBackIDCard)
	}

	return gin.H{
		"image_back_id_card":    imageBack,
		"image_front_id_card":   imageFront,
		"birth_day":             helpers.FormatDate(affiliate.BirthDay),
		"issue_date":            helpers.FormatDate(affiliate.IssueDate),
		"place_of_issue":        affiliate.PlaceOfIssue,
		"identification_number": affiliate.IdentificationNumber,
	}
}
