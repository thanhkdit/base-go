package controllers

import (
	"encoding/base64"
	"github.com/gin-gonic/gin"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/users/requests"
	"go-base-api/app/modules/users/services"
	"go-base-api/app/modules/users/transforms"
	"go-base-api/core/authentication/models"
	"net/http"
	"time"
)

type UserController struct {
	UserService *services.UserService
}

// NewUserController initializes a new UserController.
func NewUserController(userService *services.UserService) *UserController {
	return &UserController{
		UserService: userService,
	}
}

func (uc *UserController) Login(c *gin.Context) {
	var input *requests.LoginRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	loginResponse, err := uc.UserService.Login(input.Email, input.Password)

	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err, "Invalid Email or Password")

		return
	}

	data := transforms.LoginResponseToMap(loginResponse)

	helpers.ResponseSuccess(c, data)
}

func (uc *UserController) RefreshToken(c *gin.Context) {
	var input *requests.RefreshToken

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, "Refresh token is required")
		return
	}

	decodedTokenBytes, err := base64.StdEncoding.DecodeString(input.RefreshToken)

	if err != nil {
		helpers.ResponseError(c, http.StatusUnauthorized, "Invalid token")
		return
	}

	valid, role, err := models.CheckRefreshTokenValid(string(decodedTokenBytes))
	if err != nil {
		c.JSON(500, gin.H{"message": "server error"})
		return
	}

	if !valid {
		c.JSON(401, gin.H{"message": "refresh token invalid or expired"})
		return
	}

	// If valid, response new refresh token
	newRefreshToken, err := models.UpdateRefreshToken(role.UserId, role.Email)
	if err != nil {
		c.JSON(500, gin.H{"message": "update refresh token error"})
		return
	}

	// If valid, response new access token
	token := models.GenerateToken(role.UserId, role.Email)
	err = models.UpdateToken(role.AccessToken, token)

	// Update expiration time
	identity, err := models.FindIDentityByEmail(role.Email)
	now := time.Now().Unix()
	newExpirationTime := now + models.SessionLifeTime
	models.UpdateSession(identity, role.UserId, newExpirationTime, now)

	if err != nil {
		c.JSON(500, gin.H{"message": "update access token error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"refresh_token": base64.StdEncoding.EncodeToString([]byte(newRefreshToken)),
		"token":         base64.StdEncoding.EncodeToString([]byte(token)),
	})
}
