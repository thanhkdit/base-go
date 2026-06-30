package helpers

import (
	"github.com/gin-gonic/gin"
	"go-base-api/app/modules/affiliate/models"
	"go-base-api/core/middlewares/context_middlewares"
)

func GetContext() *gin.Context {
	return context_middlewares.GetContextOnlyToTest()
}

func GetCurrentUserToTest() models.UsersAffiliates {
	c := context_middlewares.GetContextOnlyToTest()

	user, err := c.Get("user")
	if err {
		return models.UsersAffiliates{}
	}

	return user.(models.UsersAffiliates)
}

func GetCurrentUser(c *gin.Context) *models.UsersAffiliates {
	user, isExist := c.Get("user")
	if !isExist {
		return &models.UsersAffiliates{}
	}

	userAffiliates, ok := user.(*models.UsersAffiliates)
	if !ok {
		return &models.UsersAffiliates{}
	}

	return userAffiliates
}
