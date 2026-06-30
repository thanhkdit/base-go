package transforms

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/advertiser/models"
	"go-base-api/global/global_services"
)

func GetAdvertisersByTagTransform(data []models.UserAdvertiser) gin.H {
	var result []gin.H

	for _, item := range data {
		if item.Image != "" {
			item.Image = global_services.StorageService.GetBaseUrl() + "/offers/" + helpers.TrimSlashes(item.Image)
		}

		result = append(result, gin.H{
			"id":        item.ID,
			"firstname": item.FirstName,
			"lastname":  item.LastName,
			"image":     item.Image,
		})
	}

	return gin.H{
		"advertiser": result,
	}
}
