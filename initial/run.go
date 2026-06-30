package initial

import (
	"fmt"
	shopeeCron "go-base-api/app/modules/shopee_affiliate/cron"
	"go-base-api/global"
	"go-base-api/initial/services"
	"log"

	"github.com/gin-gonic/gin"
)

func Run() *gin.Engine {
	LoadConfig()
	fmt.Println("Loading configuration mysql ...", global.Config.Mysql.Host)
	gin.SetMode(global.Config.Server.GinMode)
	InitDB()
	// InitClickhouse()
	InitFirebase()
	services.InitCacheService()
	services.InitEmailService()
	services.InitStorageService()
	services.InitAIService()

	// Start background Shopee sync tasks
	shopeeCron.StartShopeeCron()

	r := InitRouter()
	return r
}

func checkErrorPanic(err error, errString string) {
	if err != nil {
		log.Fatalf("%s: %v", errString, err)
		panic(err)
	}
}
