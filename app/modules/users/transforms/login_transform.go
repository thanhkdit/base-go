package transforms

import (
	coreModels "go-base-api/core/authentication/models"
)

func LoginResponseToMap(data *coreModels.LoginResponse) interface{} {
	// Return the struct directly - Gin will automatically convert to JSON
	return data
}
