package main

import (
	"ai-code-reviewer/internal/api"
	"ai-code-reviewer/internal/config"
	"ai-code-reviewer/internal/repository"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 加载配置 (从 configs/config.yaml)
	// 这必须是第一步
	config.LoadConfig()

	// 2. 初始化数据库 (使用 GORM)
	repository.InitDB()

	// 3. 运行自动迁移 (创建/更新数据表)
	repository.AutoMigrate()

	// 4. 初始化 Gin 引擎
	// gin.SetMode(gin.ReleaseMode) // (可选) 在生产环境中设置为 Release
	r := gin.Default()

	// 5. 设置中间件 (例如: CORS)
	// r.Use(cors.Default()) // (可选) 如果你的前端在不同域
	// --- 2. 添加 CORS 中间件 ---
	// 允许所有来源 (在生产中应更严格)
	//r.Use(cors.New(cors.Config{
	//	AllowOrigins:     []string{"*"}, // 允许所有来源 (或 "file://", "http://localhost:3000")
	//	AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
	//	AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
	//	ExposeHeaders:    []string{"Content-Length"},
	//	AllowCredentials: true,
	//}))

	// 6. 注册所有路由
	// 我们将 *gorm.DB 实例传递给路由设置函数，以便它可以被注入到 repositories
	api.SetupRoutes(r, repository.DB)

	// 7. 启动服务
	serverPort := fmt.Sprintf(":%s", config.Cfg.Server.Port)
	log.Printf("INFO: Starting server on port %s", serverPort)

	if err := r.Run(serverPort); err != nil {
		log.Fatalf("FATAL: Failed to start server: %v", err)
	}
}
