package models

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"go-base-api/app/helpers"
	affiliateModels "go-base-api/app/modules/affiliate/models"
	"go-base-api/core/database"
	"log"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type LoginResponse struct {
	Role          string                           `json:"role"`
	AccessToken   string                           `json:"access_token"`
	IsNewUser     int                              `json:"is_new_user"`
	UserAffiliate *affiliateModels.UsersAffiliates `json:"user_affiliate"`
	RefreshToken  string                           `json:"refresh_token"`
}

type SessionResult struct {
	AccessToken  string
	RefreshToken *string // pointer => optional
}

const (
	SessionLifeTime = 3600 * 24
	RefreshTokenLifeTime = 30 * 24 * time.Hour
)

const (
	RoleAdmin                 = "admin"
	BaseRoleAdmin             = "base_admin"
	BaseRoleManager           = "base_manager"
	BaseRoleAffiliateManager  = "base_affiliate-manager"
	BaseRoleAdvertiserManager = "base_advertiser-manager"
	BaseAdvertiser            = "advertiser"
	BaseAffiliate             = "affiliate"
)

var RoleIDs = map[string]uint{
	BaseRoleAdmin:             1,
	BaseRoleManager:           2,
	BaseAffiliate:             4,
	BaseAdvertiser:            5,
	BaseRoleAffiliateManager:  6,
	BaseRoleAdvertiserManager: 7,
}

func Login(email string, password string) (*LoginResponse, error) {
	identity, err := FindIDentityByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("email does not exist")
	}

	role, err := GetRoleByEmail(email)

	if err != nil {
		return nil, fmt.Errorf("role does not exist")
	}

	var hashedPassword string

	switch role {
	// case RoleAdmin, BaseRoleAdmin, BaseRoleManager, BaseRoleAdvertiserManager, BaseRoleAffiliateManager:
	// 	manager := identity.(*models.Managers)
	// 	hashedPassword = manager.PasswordHash
	// 	accessToken = manager.AccessToken
	// 	manager.Role = role
	// case BaseAdvertiser:
	// 	advertiser := identity.(*models.Advertisers)
	// 	hashedPassword = advertiser.PasswordHash
	// 	accessToken = advertiser.AccessToken
	// 	advertiser.Role = role
	case BaseAffiliate:
		affiliate := identity
		hashedPassword = affiliate.PasswordHash
	default:
		fmt.Println("Role does not exist")
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("password incorrect")
	}

	res, err := RefreshSession(identity, true)
	if err != nil {
		return nil, err
	}

	var refreshToken string

	if res.RefreshToken != nil {
		parts := strings.Split(*res.RefreshToken, "_")
		refreshToken = parts[0]
	}

	loginResponse := LoginResponse{
		Role:         role,
		AccessToken:  base64.StdEncoding.EncodeToString([]byte(res.AccessToken)),
		RefreshToken: base64.StdEncoding.EncodeToString([]byte(refreshToken)),
	}

	return &loginResponse, err
}

func LoginSso(email string) (*LoginResponse, error) {
	identity, err := FindIDentityByEmail(email)

	if err != nil {
		return nil, fmt.Errorf("email does not exist")
	}

	role, err := GetRoleByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("role does not exist")
	}

	switch role {
	// case RoleAdmin, BaseRoleAdmin, BaseRoleManager, BaseRoleAdvertiserManager, BaseRoleAffiliateManager:
	// 	manager := identity.(*models.Managers)
	// 	accessToken = manager.AccessToken
	// 	manager.Role = role
	// case BaseAdvertiser:
	// 	advertiser := identity.(*models.Advertisers)
	// 	accessToken = advertiser.AccessToken
	// 	advertiser.Role = role
	case BaseAffiliate:
		// affiliate := identity
		// affiliate.Role = role
	default:
		fmt.Println("Role does not exist")
	}

	res, err := RefreshSession(identity, true)
	if err != nil {
		return nil, err
	}

	var refreshToken string
	if res.RefreshToken != nil {
		refreshToken = helpers.EncodeToken(*res.RefreshToken)
	}

	accessToken := helpers.EncodeToken(res.AccessToken)

	loginResponse := LoginResponse{
		Role:          role,
		AccessToken:   accessToken,
		UserAffiliate: identity,
		RefreshToken:  refreshToken,
	}

	return &loginResponse, err
}

func FindIDentityByEmail(email string) (*affiliateModels.UsersAffiliates, error) {
	var role, err = GetRoleByEmail(email)

	model, err := GetUserModelByEmail(role, email)

	if err != nil {

		fmt.Printf("Error find role for email %s: %v\n", email, err)
	}

	return model, err
}

func GetUserModelByEmail(role string, email string) (*affiliateModels.UsersAffiliates, error) {
	model := &affiliateModels.UsersAffiliates{}
	var err error

	switch role {
	// case RoleAdmin, BaseRoleAdmin, BaseRoleManager, BaseRoleAdvertiserManager, BaseRoleAffiliateManager:
	// 	model, err = models.FindManagerByEmail(email)
	// case BaseAdvertiser:
	// 	model, err = models.FindAdvertiserByEmail(email)
	case BaseAffiliate:
		model, err = model.FindAffiliateByEmail(email)

	default:

		return nil, fmt.Errorf("role not supported")
	}

	return model, err
}

func RefreshSession(model interface{}, withRefreshToken bool) (*SessionResult, error) {
	var expirationTime int64
	var accessToken string
	var id uint
	var email string
	var token string

	switch v := model.(type) {
	//case *models.Managers:
	//	expirationTime = v.ExpirationTime
	//	accessToken = v.AccessToken
	//	id = v.ID
	//	email = v.Email
	//case *models.Advertisers:
	//	expirationTime = v.ExpirationTime
	//	accessToken = v.AccessToken
	//	id = v.ID
	//	email = v.Email
	case *affiliateModels.UsersAffiliates:
		expirationTime = v.ExpirationTime
		accessToken = v.AccessToken
		id = v.ID
		email = v.Email
	case affiliateModels.UsersAffiliates:
		expirationTime = v.ExpirationTime
		accessToken = v.AccessToken
		id = v.ID
		email = v.Email
	default:
		return nil, errors.New("invalid user's role")
	}

	now := time.Now().Unix()
	newExpirationTime := now + SessionLifeTime

	token = accessToken
	if expirationTime < now {
		// Update access_token
		token = GenerateToken(id, email)
		err := UpdateToken(accessToken, token)
		if err != nil {
			return nil, err
		}
	}

	var genRefreshToken *string

	if withRefreshToken {
		refreshToken, err := UpdateRefreshToken(id, email)
		if err != nil {
			return nil, err
		}
		genRefreshToken = &refreshToken
	}

	// Update new expiration_time
	switch v := model.(type) {
	case *affiliateModels.UsersAffiliates:
		UpdateSession(v, id, newExpirationTime, now)
	case affiliateModels.UsersAffiliates:
		UpdateSession(v, id, newExpirationTime, now)
	}

	return &SessionResult{
		AccessToken:  token,
		RefreshToken: genRefreshToken,
	}, nil
}

func UpdateRefreshToken(id uint, email string) (string, error) {
	refreshToken := GenerateToken(id, email, "refresh_token")
	refreshExpiresAt := time.Now().Add(RefreshTokenLifeTime).Unix()

	result := database.DB.Model(&Roles{}).
		Where("email = ?", email).
		Updates(map[string]interface{}{
			"refresh_token":      refreshToken,
			"refresh_expires_at": refreshExpiresAt,
		})

	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected == 0 {
		return "", errors.New("no role found for this user_id")
	}

	return refreshToken, nil
}

func UpdateSession(model interface{}, id uint, newExpirationTime int64, now int64) {
	database.DB.Model(model).Where("id = ?", id).Updates(map[string]interface{}{
		"expiration_time": newExpirationTime,
		"visited":         now,
	})
}

func GenerateToken(id uint, email string, tokenType ...string) string {
	salt := "access_token"

	if len(tokenType) > 0 {
		salt = tokenType[0]
	}

	now := time.Now().UnixNano()
	inputData := fmt.Sprintf("%s%s%d%d", email, salt, now, id)
	token := fmt.Sprintf("%x", sha1.Sum([]byte(inputData)))

	return token
}

// GenerateAuthKey tạo ra một chuỗi ngẫu nhiên an toàn (auth_key)
func GenerateAuthKey() string {
	// Tạo mảng byte với độ dài yêu cầu
	bytes := make([]byte, 32)

	// Đọc các byte ngẫu nhiên an toàn
	if _, err := rand.Read(bytes); err != nil {
		log.Fatalf("Can not create auth_key: %v", err)
	}

	// Chuyển bytes thành chuỗi hex
	return hex.EncodeToString(bytes)
}
