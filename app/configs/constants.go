package configs

import (
	"os"
)

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

const PageSize1 = 10
const PageSize2 = 20

const (
	StatusOn     = 1
	WireTransfer = 3 // Payment method id for currency VND
)

const (
	FolderIDCard = "users"
)

const (
	ConversionStatusApproved = 2
)

const (
	DefaultTimezone = "Asia/Bangkok"
	CountryVietnam  = "1562822" // ID of country Vietnam
)

// Guest account credentials - loaded from env
var (
	GuestEmail    = getEnvWithDefault("GUEST_EMAIL", "guest_tingx_dev@gmail.com")
	GuestPassword = getEnvWithDefault("GUEST_PASSWORD", "Admin@123")
)

const (
	LimitGeneratePostPerOffer = 3  // Max 3 times per offer
	LimitGeneratePostPerDay   = 30 // Max 10 times per day
)
