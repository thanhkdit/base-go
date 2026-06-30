package transforms

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/offer/models"
	"go-base-api/global/global_services"
)

func GetOfferStepsTransform(steps []models.OfferStep) gin.H {
	var result []gin.H

	for _, item := range steps {

		src := ""
		if item.VideoSrc != "" {
			src = global_services.StorageService.GetBaseUrl() + "/" + helpers.TrimSlashes(item.VideoSrc)
		}
		result = append(result, gin.H{
			"id":          item.ID,
			"description": item.Description,
			"step":        item.Step,
			"video_src":   src,
		})
	}

	return gin.H{
		"steps": result,
	}
}
