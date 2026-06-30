package billing_invoice_transforms

import "github.com/gin-gonic/gin"

func SendPaymentRequestToMap(data any) gin.H {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return gin.H{
			"error": "Invalid data format",
		}
	}

	return gin.H{
		"message": dataMap["message"].(string),
	}
}
