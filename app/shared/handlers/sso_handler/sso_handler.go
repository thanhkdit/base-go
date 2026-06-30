package sso_handler

import (
	"go-base-api/app/shared/handlers/sso_handler/adapters"
)

type AuthHandler struct {
	googleAdapter *adapters.GoogleAdapter
	appleAdapter  *adapters.AppleAdapter
}

func (h *AuthHandler) Authenticate(token string, service string) (*adapters.UserInfo, error) {
	var adapter adapters.AuthAdapter

	switch service {
	case "google":
		adapter = h.googleAdapter
	case "apple":
		adapter = h.appleAdapter
	}

	userInfo, err := adapter.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	return userInfo, nil
}
