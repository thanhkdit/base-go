package transforms

import (
	"encoding/json"
	"go-base-api/app/modules/offer/models"

	"github.com/gin-gonic/gin"
)

func GetPromptSettingForOfferToMap(offerPromptSetting models.OfferPromptSetting, offerRemaining int, dailyRemaining int) gin.H {
	var contentSettings []map[string]interface{}
	if err := json.Unmarshal([]byte(offerPromptSetting.ContentSettings), &contentSettings); err != nil {
		contentSettings = []map[string]interface{}{}
	}

	return gin.H{
		"id":               offerPromptSetting.ID,
		"offer_id":         offerPromptSetting.OfferID,
		"prompt":           offerPromptSetting.Prompt,
		"content_settings": contentSettings,
		"offer_remaining":  offerRemaining,
		"daily_remaining":  dailyRemaining,
	}
}
