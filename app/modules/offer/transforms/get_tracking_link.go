package transforms

import "github.com/gin-gonic/gin"

func GetTrackingLinkToMap(trackingLink string, shortLink string) gin.H {
	return gin.H{
		"tracking_link": trackingLink,
		"short_link":    shortLink,
	}
}
