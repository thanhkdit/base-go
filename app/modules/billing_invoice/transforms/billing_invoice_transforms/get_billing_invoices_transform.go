package billing_invoice_transforms

import "github.com/gin-gonic/gin"

func GetBillingInvoicesToMap(data any) gin.H {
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
		"data": info["invoices"],
		"page": dataMap["page"],
	}
}
