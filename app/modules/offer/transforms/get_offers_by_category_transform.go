package transforms

import (
	"go-base-api/app/helpers"
	"go-base-api/app/modules/offer/models"
	"go-base-api/global/global_services"

	"github.com/gin-gonic/gin"
)

func GetOffersByCategoryToMap(data []models.Offer) gin.H {
	var result []gin.H

	for _, item := range data {
		if item.Image != "" {
			item.Image = global_services.StorageService.GetBaseUrl() + "/offers/" + helpers.TrimSlashes(item.Image)
		}

		advertiserImage := ""
		if item.Advertiser.Image != "" {
			advertiserImage = global_services.StorageService.GetBaseUrl() + "/users/" + helpers.TrimSlashes(item.Advertiser.Image)
		}

		var payout float32 = 0
		var displayPayout string = ""
		var goalType uint = 0

		if len(item.OfferGoals) > 0 {
			payout = item.OfferGoals[0].Payout
			displayPayout = item.OfferGoals[0].PayoutForAffiliate
			goalType = item.OfferGoals[0].Type
		}

		categories := make([]gin.H, 0)
		for _, catItem := range item.OfferCategoryItems {
			categories = append(categories, gin.H{
				"id":    catItem.CategoryItemID,
				"title": catItem.CategoryItem.Title,
			})
		}

		isCashback := 0
		for _, catItem := range item.OfferCategoryItems {
			for _, group := range catItem.CategoryItem.CategoryGroups {
				if group.IsCashback == 1 {
					isCashback = 1
					break
				}
			}
			if isCashback == 1 {
				break
			}
		}

		result = append(result, gin.H{
			"id":                   item.ID,
			"title":                item.Title,
			"image":                item.Image,
			"goal_commission":      payout,
			"display_goal_commission": displayPayout,
			"advertiser_id":        item.AdvertiserID,
			"advertiser_firstname": item.Advertiser.FirstName,
			"advertiser_lastname":  item.Advertiser.LastName,
			"advertiser_image":     advertiserImage,
			"advertiser_email":     item.Advertiser.Email,
			"tags":                 item.Tags,
			"status":               item.Status,
			"detail":               item.Detail,
			"create_order_api":     item.CreateOrderApi,
			"short_description":    getShortDescription(item.Detail),
			"goal_type":            goalType,
			"visible_type":         item.VisibleType,
			"is_tax":               item.IsTax,
			"tax_percent":          item.TaxPercent,
			"is_featured":          item.IsFeatured,
			"is_cashback":          isCashback,
			"category":             categories,
		})
	}

	return gin.H{
		"offers": result,
	}
}
