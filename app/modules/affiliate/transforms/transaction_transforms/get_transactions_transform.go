package transaction_transforms

import "github.com/gin-gonic/gin"

func GetTransactionsToMap(data any) gin.H {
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

	return gin.H{
		"data": info,
		"page": dataMap["page"],
	}
}
