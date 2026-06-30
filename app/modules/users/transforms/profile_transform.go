package transforms

import (
	"go-base-api/app/configs"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/affiliate/models"
	"go-base-api/global/global_services"

	"github.com/gin-gonic/gin"
)

func GetProfileToMap(data models.UsersAffiliates) gin.H {
	image := data.Image
	if image != "" {
		image = global_services.StorageService.GetBaseUrl() + "/users/" + helpers.TrimSlashes(image)
	}

	country := data.Country
	if country == "0" {
		country = configs.CountryVietnam
	}

	isCompletedSurvey := 0
	if data.FavoriteCategories != "" {
		isCompletedSurvey = 1
	}

	return gin.H{
		"id":           data.ID,
		"firstname":    data.FirstName,
		"lastname":     data.LastName,
		"email":        data.Email,
		"address":      data.Address,
		"city":         data.City,
		"company_name": data.CompanyName,
		"country":      country,
		"image":        image,
		"phone":        data.Phone,
		"postal_code":  data.PostalCode,
		"region":       data.Region,
		"user_type":             data.UserType,
		"is_completed_tutorial": data.IsCompletedTutorial,
		"is_completed_survey":   isCompletedSurvey,
		"created":               data.Created,
	}
}
