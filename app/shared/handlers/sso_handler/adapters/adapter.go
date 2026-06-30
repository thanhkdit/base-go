package adapters

type AuthAdapter interface {
	ValidateToken(token string) (*UserInfo, error)
}

type UserInfo struct {
	ProviderID string
	UID        string
	Email      string
	Name       string
}
