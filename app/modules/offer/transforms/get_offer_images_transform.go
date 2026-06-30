package transforms

import (
	"go-base-api/app/helpers"
	"go-base-api/app/modules/offer/models"
	"go-base-api/global/global_services"

	"github.com/gin-gonic/gin"
)

func GetOfferImagesTransform(images []models.OfferImage) gin.H {
	result := make([]gin.H, 0, len(images))

	for _, img := range images {
		image := img.ImageUrl
		if img.ImageUrl != "" {
			image = global_services.StorageService.GetBaseUrl() + "/" + helpers.TrimSlashes(image)
		}

		result = append(result, gin.H{
			"id":        img.ID,
			"offer_id":  img.OfferID,
			"image_url": image,
			"type":      img.Type,
		})
	}
	return gin.H{"images": result}
}
