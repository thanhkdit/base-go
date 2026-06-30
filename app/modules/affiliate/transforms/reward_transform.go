package transforms

import (
	"github.com/gin-gonic/gin"
)

func GetRewardToMap(jsonResponse map[string]interface{}) gin.H {
	info, ok := jsonResponse["info"].(map[string]interface{})
	if !ok {
		return gin.H{"rewards": []interface{}{}}
	}

	rewards, ok := info["gift"].([]interface{})
	if !ok {
		return gin.H{"rewards": []interface{}{}}
	}

	return gin.H{
		"rewards": rewards,
	}
}

func GetRewardHistoriesToMap(jsonResponse map[string]interface{}) gin.H {
	info, ok := jsonResponse["info"].(map[string]interface{})

	if !ok {
		return gin.H{"reward_histories": []interface{}{}}
	}

	return gin.H{
		"reward_histories": info["data"],
	}
}