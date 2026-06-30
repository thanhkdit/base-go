package transforms

import (
	"github.com/gin-gonic/gin"
)

func GetMissionToMap(jsonResponse map[string]interface{}) gin.H {
	tasks, ok := jsonResponse["info"].([]interface{})
	if !ok {
		return gin.H{"tasks": []interface{}{}}
	}

	return gin.H{
		"tasks": tasks,
	}
}

func ChildMissionToMap(jsonResponse map[string]interface{}) gin.H {
	tasks, ok := jsonResponse["info"].([]interface{})

	if !ok {
		return gin.H{"tasks": []interface{}{}}
	}

	return gin.H{
		"tasks": tasks,
	}
}
