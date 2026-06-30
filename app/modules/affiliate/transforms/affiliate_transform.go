package transforms

import (
	"go-base-api/app/modules/affiliate/models"

	"github.com/gin-gonic/gin"
)

func AffiliateToMap(affiliate *models.UsersAffiliates) gin.H {
	return gin.H{
		"id":        affiliate.ID,
		"email":     affiliate.Email,
		"firstname": affiliate.FirstName,
		"lastname":  affiliate.LastName,
		"phone":     affiliate.Phone,
		"user_type": affiliate.UserType,
	}
}

func AffiliateCollectionToMap(affiliates []*models.UsersAffiliates) []gin.H {
	var affiliateMaps []gin.H
	for _, affiliate := range affiliates {
		affiliateMaps = append(affiliateMaps, gin.H{
			"id":    affiliate.ID,
			"email": affiliate.Email,
		})
	}

	return affiliateMaps
}
