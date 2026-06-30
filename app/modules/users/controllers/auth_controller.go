package controllers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"go-base-api/app/configs"
	"go-base-api/app/helpers"
	affiliateModels "go-base-api/app/modules/affiliate/models"
	affiliateTransforms "go-base-api/app/modules/affiliate/transforms"
	settingReferralService "go-base-api/app/modules/setting_referral/services"
	helpers2 "go-base-api/app/modules/users/helpers"
	userModels "go-base-api/app/modules/users/models"
	"go-base-api/app/modules/users/requests"
	"go-base-api/app/modules/users/requests/auth_requests"
	"go-base-api/app/modules/users/services"
	"go-base-api/app/modules/users/transforms"
	"go-base-api/core/authentication/models"
	"go-base-api/core/database"
	"go-base-api/global/global_services"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type MultipleAffiliatesResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type AffiliateSelectionInfo struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Image string `json:"image"`
}

type AuthController struct {
	UserService            *services.UserService
	AuthService            *services.AuthService
	SettingReferralService *settingReferralService.SettingReferralService
}

const MaxTimeDrift = 300 // 5p

// NewAuthController initializes a new AuthController.
func NewAuthController(
	userService *services.UserService,
	authService *services.AuthService,
	settingReferralService *settingReferralService.SettingReferralService,
) *AuthController {
	return &AuthController{
		UserService:            userService,
		AuthService:            authService,
		SettingReferralService: settingReferralService,
	}
}

// ZmaAuthorization Handle login for zl-mini-app
func (ac *AuthController) ZmaAuthorization(c *gin.Context) {
	var input auth_requests.LoginZmaRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	clientTimestampStr := input.Timestamp
	clientSignature := input.Signature

	// Check replay attack
	clientTimestamp, err := strconv.ParseInt(clientTimestampStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid timestamp format"})
		return
	}

	serverNow := time.Now().Unix()
	timeDrift := serverNow - clientTimestamp
	if timeDrift < 0 {
		timeDrift = -timeDrift
	}

	if timeDrift > MaxTimeDrift {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Request has expired or time drift too large"})
		return
	}

	// Verify signature
	rawData := fmt.Sprintf("%s:%s:%s", input.Name, input.Phone, clientTimestampStr)
	zaloSecretKey := os.Getenv("ZALO_SECRET_KEY")
	serverSignature := helpers.GenerateHMAC(rawData, zaloSecretKey)

	if serverSignature != clientSignature {
		fmt.Printf("Signature Mismatch: Server=%s, Client=%s\n", serverSignature, clientSignature)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Signature mismatch. Authentication failed."})
		return
	}

	// If app key existed find affiliate with phone
	affiliates, err := ac.UserService.GetAffiliateByPhone(input.Phone, input.ID)

	// If affiliate not found => create affiliate
	if len(affiliates) == 0 {
		if input.Email == "" {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"success":    false,
				"error_code": "MISSING_EMAIL",
				"message":    "Email is required to complete registration",
			})

			return
		} else {
			newInput := &auth_requests.RegisterZmaRequest{
				Email:           input.Email,
				Phone:           input.Phone,
				Name:            input.Name,
				Password:        "12345678",
				PasswordConfirm: "12345678",
				ReferralBy:      0,
			}

			newAffiliate, _ := ac.AuthService.HandleZmzRegister(newInput)

			if newAffiliate == nil {
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"success":    false,
					"error_code": "EXISTED_EMAIL",
					"message":    "This email already exists",
				})

				return
			}

			findNewAffiliate, _ := ac.UserService.GetAffiliateByPhone(newAffiliate.Phone, input.ID)
			singleAffiliate := findNewAffiliate[0]
			res, _ := models.RefreshSession(singleAffiliate, false)

			createdResponse := models.LoginResponse{
				Role:        "Affiliate",
				AccessToken: base64.StdEncoding.EncodeToString([]byte(res.AccessToken)),
			}

			c.JSON(http.StatusOK, createdResponse)
			return
		}
	}

	if len(affiliates) == 1 {
		singleAffiliate := affiliates[0]

		res, err := models.RefreshSession(singleAffiliate, false)
		if err != nil {
			return
		}

		loginResponse := models.LoginResponse{
			Role:        "Affiliate",
			AccessToken: base64.StdEncoding.EncodeToString([]byte(res.AccessToken)),
		}

		c.JSON(http.StatusOK, loginResponse)
	} else {
		var selectionList []AffiliateSelectionInfo

		for _, aff := range affiliates {
			var imageUrl string

			if aff.Image != "" {
				imageUrl = global_services.StorageService.GetBaseUrl() + "/users/" + helpers.TrimSlashes(aff.Image)
			} else {
				imageUrl = ""
			}

			selectionList = append(selectionList, AffiliateSelectionInfo{
				ID:    aff.ID,
				Name:  aff.CompanyName,
				Email: aff.Email,
				Image: imageUrl,
			})
		}

		response := MultipleAffiliatesResponse{
			Success: true,
			Message: "Multiple affiliates login",
			Data:    selectionList,
		}

		c.JSON(http.StatusOK, response)
	}
}

func (ac *AuthController) LoginSso(c *gin.Context) {
	var input auth_requests.LoginSsoRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))

		return
	}

	loginResponse, err := ac.AuthService.HandleLoginSso(c, &input)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	data := transforms.LoginResponseToMap(loginResponse)

	helpers.ResponseSuccess(c, data)
}

func (ac *AuthController) GetOtpRegister(c *gin.Context) {
	var input auth_requests.RegisterRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))

		return
	}

	err := ac.AuthService.GetOtpRegister(c, input.Email)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	helpers.ResponseSuccess(c, "Success")
}

func (ac *AuthController) Register(c *gin.Context) {
	var input auth_requests.RegisterOtpRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))

		return
	}

	affiliate, err := ac.AuthService.HandleRegister(c, &input)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	data := affiliateTransforms.AffiliateToMap(affiliate)

	helpers.ResponseSuccess(c, data)
}

func (ac *AuthController) GetProfile(c *gin.Context) {
	currentUser := helpers.GetCurrentUser(c)

	user := affiliateModels.UsersAffiliates{}
	if err := database.DB.
		Select("id, company_name, email, phone, image, address, city, country, postal_code, is_completed_tutorial, favorite_categories, firstname, lastname, region, user_type, created").
		Where("id = ?", currentUser.ID).First(&user).Error; err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var assignments []userModels.UsersManagersAssignment
	if err := database.DB.
		Preload("Manager", "status = ?", userModels.StatusActive).
		Where("user_id = ?", currentUser.ID).
		Where("user_role = ?", models.BaseAffiliate).
		Find(&assignments).Error; err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	result := transforms.GetProfileToMap(user)
	result["managers_assigned"] = assignments

	helpers.ResponseHttpSuccess(c, result)
}

func (ac *AuthController) GetOtpResetPassword(c *gin.Context) {
	var input auth_requests.GenOTPResetPasswordInput

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := input.ValidateGenOTPResetPasswordInput(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}

	if err := ac.AuthService.GetOtpResetPassword(c, &input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	helpers.ResponseSuccess(c, "Success")
}

func (ac *AuthController) ValidateOtpResetPasswordInput(c *gin.Context) {
	var in auth_requests.ValidOTPResetPasswordInput
	if err := c.ShouldBindJSON(&in); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := in.ValidateValidResetPasswordRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}
	token, err := ac.AuthService.ValidateResetPasswordOTP(c, &in)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}
	helpers.ResponseSuccess(c, token)
}

func (ac *AuthController) ResetPassword(c *gin.Context) {
	var in auth_requests.ResetPasswordInput
	if err := c.ShouldBindJSON(&in); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	if err := in.ValidateResetPasswordRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))
		return
	}
	err := ac.AuthService.ResetPasswordOtp(c, &in)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}
	helpers.ResponseSuccess(c, "Success")
}

func (ac *AuthController) UpdateProfile(c *gin.Context) {
	var input requests.UpdateProfileRequest

	if err := c.ShouldBind(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))

		return
	}

	body, err := helpers.StructToMapInterface(&input)
	if err != nil {

		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	firstName, lastName := helpers2.GetFirstNameLastName(input.Name)

	if input.Name != "" {
		body["firstname"] = firstName
		body["lastname"] = lastName
	}
	user := helpers.GetCurrentUser(c)
	body["email"] = user.Email

	response, err := ac.UserService.ApiService.Put(c, "/user/profile", nil, body, nil)

	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())

		return
	}

	jsonResponse := helpers.ResponseToJson(c, response)

	if jsonResponse["code"].(float64) != 200 {
		helpers.ResponseError(c, http.StatusInternalServerError, jsonResponse["message"])

		return
	}

	var profileMap map[string]interface{}
	if info, ok := jsonResponse["info"].(map[string]interface{}); ok {
		if profile, ok := info["profile"].(map[string]interface{}); ok {
			profileMap = profile
		}
	} else if data, ok := jsonResponse["data"].(map[string]interface{}); ok {
		// Fallback/Alternative structure check
		if info, ok := data["info"].(map[string]interface{}); ok {
			if profile, ok := info["profile"].(map[string]interface{}); ok {
				profileMap = profile
			}
		}
	}

	// If navigation failed, try to use jsonResponse directly or handle error?
	// Based on legacy code, it expected jsonResponse["info"]["profile"]
	if profileMap == nil {
		// Try treating jsonResponse as the profile source if fields match, or error?
		// For safety, let's assume jsonResponse is correct if "info" missing
		// But best effort:
		profileMap = jsonResponse
	}

	var userAffiliate affiliateModels.UsersAffiliates

	// Marshal the map to JSON
	jsonBody, _ := json.Marshal(profileMap)
	// Unmarshal back to struct
	json.Unmarshal(jsonBody, &userAffiliate)

	result := transforms.GetProfileToMap(userAffiliate)

	bodyPoint := map[string]interface{}{
		"login":       true,
		"platform_id": uint(configs.PlatformTingX),
		"event":       "completed_profile",
	}

	// Check updated profile
	resp, err := ac.AuthService.ApiService.Post(
		c,
		"/dinos-point/add-dinos-point-affiliate",
		nil,
		bodyPoint,
		nil,
	)

	if err != nil {
		fmt.Println("add dinos point error:", err)
	} else {
		fmt.Println("add dinos point success:", resp)
	}

	helpers.ResponseHttpSuccess(c, result)
}

func (ac *AuthController) UpdatePassword(c *gin.Context) {
	var input requests.UpdatePasswordRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)

		return
	}

	if err := input.ValidateRequest(); err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, helpers.FormatValidationErrors(err))

		return
	}

	err := ac.AuthService.UpdatePassword(c, &input)
	if err != nil {
		helpers.ResponseError(c, http.StatusInternalServerError, err.Error())

		return
	}

	helpers.ResponseHttpSuccess(c, "Update password successfully")
}

func (ac *AuthController) GuestLogin(c *gin.Context) {
	input := &auth_requests.GuestLoginRequest{
		Email:    configs.GuestEmail,
		Password: configs.GuestPassword,
	}

	loginResponse, err := ac.AuthService.HandleGuestLogin(c, input)
	if err != nil {
		helpers.ResponseError(c, http.StatusBadRequest, err)
		return
	}

	data := transforms.LoginResponseToMap(loginResponse)

	helpers.ResponseSuccess(c, data)
}
