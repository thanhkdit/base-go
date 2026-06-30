package transforms

import (
	"go-base-api/app/helpers"
	"go-base-api/app/modules/offer/models"
	"go-base-api/global/global_services"

	"github.com/gin-gonic/gin"
)

func ShowTransform(data *models.Offer, ecommerceSetting *models.OfferEcommerceSetting) gin.H {
	offerImage := ""
	if data.Image != "" {
		offerImage = global_services.StorageService.GetBaseUrl() + "/offers/" + helpers.TrimSlashes(data.Image)
	}
	advertiserImage := ""
	if data.Advertiser.Image != "" {
		advertiserImage = global_services.StorageService.GetBaseUrl() + "/users/" + helpers.TrimSlashes(data.Advertiser.Image)
	}

	var payout float32 = 0
	var displayPayout = ""
	var goalType uint = 0
	if len(data.OfferGoals) > 0 {
		payout = data.OfferGoals[0].Payout
		displayPayout = data.OfferGoals[0].PayoutForAffiliate
		goalType = data.OfferGoals[0].Type
	}

	categories := make([]gin.H, 0)
	for _, catItem := range data.OfferCategoryItems {
		categories = append(categories, gin.H{
			"id":    catItem.CategoryItemID,
			"title": catItem.CategoryItem.Title,
		})
	}

	offerGroupCategories := make([]gin.H, 0)
	groupMap := make(map[uint]bool)
	isCashback := 0

	for _, catItem := range data.OfferCategoryItems {
		for _, group := range catItem.CategoryItem.CategoryGroups {
			if group.IsCashback == 1 {
				isCashback = 1
			}
			if !groupMap[group.ID] {
				offerGroupCategories = append(offerGroupCategories, gin.H{
					"id":          group.ID,
					"title":       group.Title,
					"is_cashback": group.IsCashback,
				})
				groupMap[group.ID] = true
			}
		}
	}

	isTrackingEcom := 0
	if ecommerceSetting != nil && ecommerceSetting.IsActive == 1 {
		isTrackingEcom = 1
	}

	result := gin.H{
		"id":                   data.ID,
		"title":                data.Title,
		"image":                offerImage,
		"advertiser_firstname": data.Advertiser.FirstName,
		"advertiser_lastname":  data.Advertiser.LastName,
		"advertiser_image":     advertiserImage,
		"advertiser_email":     data.Advertiser.Email,
		"detail":               data.Detail,
		"create_order_api":     data.CreateOrderApi,
		"goal_commission":      payout,
		"display_goal_commission": displayPayout,
		"goal_type":            goalType,
		"visible_type":         data.VisibleType,
		"is_tax":               data.IsTax,
		"tax_percent":          data.TaxPercent,
		"is_featured":          data.IsFeatured,
		"is_cashback":          isCashback,
		"is_tracking_ecom":     isTrackingEcom,
		"category":             categories,
		"offer_group_category": offerGroupCategories,
	}

	return gin.H{
		"offer": result,
	}
}
