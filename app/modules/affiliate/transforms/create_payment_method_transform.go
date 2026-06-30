package transforms

import (
	"github.com/gin-gonic/gin"
)

func CreatePaymentMethodToMap(data any) gin.H {
	return gin.H{
		"message": "Payment Method has been added successfully",
	}
}
