package initial

import (
  "github.com/gin-contrib/cors"
  "github.com/gin-gonic/gin"
  "go-base-api/infra"
)

func InitRouter() *gin.Engine {
  // Initialize router
  r := gin.New()

  r.Use(cors.New(cors.Config{
    AllowOriginFunc: func(origin string) bool {
      return true
    },
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Auth-Token"},
    ExposeHeaders:    []string{"Content-Length"},
    AllowCredentials: true,
  }))

  // Register routes
  infra.RegisterRoutes(r)

  return r
}
