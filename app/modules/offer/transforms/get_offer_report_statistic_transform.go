package transforms

import (
	"github.com/gin-gonic/gin"
)

func GetOfferReportStatisticToMap(data any) gin.H {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid data format",
		}
	}

	dataBody, ok := dataMap["data"].(map[string]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid 'data' structure",
		}
	}

	info, ok := dataBody["info"].(map[string]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid 'data' structure",
		}
	}

	infoRows, ok := info["rows"].(map[string]interface{})
	if !ok {
		return gin.H{
			"approved_payout": 0,
		}
	}

	totals, ok := infoRows["totals"].(map[string]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid 'data' structure",
		}
	}

	return gin.H{
		"approved_payout": totals["approved_payout"],
	}
}
