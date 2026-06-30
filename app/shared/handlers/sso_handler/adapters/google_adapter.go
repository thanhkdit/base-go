package adapters

import (
	"context"
	"errors"
	"firebase.google.com/go/auth"
	"fmt"
	"go-base-api/app/utils"
	"go-base-api/global"
)

type GoogleAdapter struct {
	// Các field cần thiết cho Google OAuth
}

func (ga *GoogleAdapter) ValidateToken(idToken string) (*UserInfo, error) {
	// Firebase Auth instance
	client, err := global.FirebaseApp.Auth(context.Background())
	if err != nil {
		return nil, err
	}
	customToken, err := createCustomToken(client, "AgR62p2etzZK4hOGHDWZDKc8L9o1")
	if err != nil {
	}
	utils.Dump(customToken)

	// Verify the ID token
	token, err := client.VerifyIDToken(context.Background(), idToken)
	if err != nil {
		return nil, err
	}

	// Get user information
	userInfo, err := client.GetUser(context.Background(), token.UID)
	if err != nil {
		return nil, errors.New("failed to retrieve user information")
	}

	return &UserInfo{
			Email:      userInfo.Email,
			Name:       userInfo.DisplayName,
			UID:        userInfo.UID,
			ProviderID: userInfo.ProviderID,
		},
		nil
}

// Tạo Custom Token từ UID người dùng, sau đó dùng custom token để login firebase và lấy được id_token
func createCustomToken(client *auth.Client, uid string) (string, error) {
	customToken, err := client.CustomToken(context.Background(), uid)
	if err != nil {
		return "", fmt.Errorf("error creating custom token: %v", err)
	}
	return customToken, nil
}
