package adapters

import (
	"context"
	"errors"
	"go-base-api/global"
)

type FacebookAdapter struct {
	// Các field cần thiết cho Google OAuth
}

func (ga *FacebookAdapter) ValidateToken(idToken string) (*UserInfo, error) {
	// Firebase Auth instance
	client, err := global.FirebaseApp.Auth(context.Background())
	if err != nil {
		return nil, errors.New("failed to initialize Firebase Auth")
	}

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
