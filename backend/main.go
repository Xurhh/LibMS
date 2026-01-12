package main

import (
	"Lib-system/router"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// --- 添加 CORS 中间件 ---
	// 这是一个宽松的配置，允许所有来源，适用于开发环境
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.ExposeHeaders = []string{"Content-Length"}
	config.AllowCredentials = true
	config.MaxAge = 12 * time.Hour
	
	r.Use(cors.New(config))

	router.SetupRouter(r)

	r.Run("127.0.0.1:8080")
}
