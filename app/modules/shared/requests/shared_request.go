package requests

type TrackingAppRequest struct {
	UtmSource   string `form:"utm_source" json:"utm_source"`
	UtmMedium   string `form:"utm_medium" json:"utm_medium"`
	UtmCampaign string `form:"utm_campaign" json:"utm_campaign"`
	UtmContent  string `form:"utm_content" json:"utm_content"`
	UtmTerm     string `form:"utm_term" json:"utm_term"`

	// Facebook Click ID
	Fbclid   string `form:"fbclid" json:"fbclid"`

	// Google Click ID
	Gclid string `form:"gclid" json:"gclid"`
	Wbraid string `form:"wbraid" json:"wbraid"`
	Gbraid string `form:"gbraid" json:"gbraid"`

	// TikTok Click ID
	Ttclid string `form:"ttclid" json:"ttclid"`
}
