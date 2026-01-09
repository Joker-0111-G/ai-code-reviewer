package api

import (
	"ai-code-reviewer/internal/api/handlers"
	"ai-code-reviewer/internal/api/middleware"
	"ai-code-reviewer/internal/repository"
	"ai-code-reviewer/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log"
	"net/http"
)

// SetupRoutes 设置所有 API 路由
func SetupRoutes(r *gin.Engine, db *gorm.DB) {

	// 1. 初始化所有 Repositories (依赖 *gorm.DB)
	userRepo := repository.NewUserRepository(db)
	projectRepo := repository.NewProjectRepository(db)

	// 2. 初始化所有 Services (依赖 Repositories 和其他 Services)
	emailService := service.NewEmailService()
	authService := service.NewAuthService(userRepo, emailService)
	aiService := service.NewAIService()
	githubService := service.NewGitHubService()
	gitlabService := service.NewGitLabService()

	reviewService := service.NewReviewService(
		projectRepo,
		aiService,
		githubService,
		gitlabService,
	)

	// 3. 初始化所有 Handlers (依赖 Services)
	authHandler := handlers.NewAuthHandler(authService)
	projectHandler := handlers.NewProjectHandler(projectRepo)
	webhookHandler := handlers.NewWebhookHandler(reviewService)

	// 4. 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	//  新增：托管前端静态页面
	// 当用户访问根目录 "/" 时，返回 frontend/index.html 文件
	r.GET("/", func(c *gin.Context) {
		c.File("./frontend/index.html")
	})

	// 5. 定义路由组
	api := r.Group("/api/v1")
	{
		// 认证路由 (不需要 JWT)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/verify-email", authHandler.VerifyEmail) // 邮箱验证

			// 需要认证的注销
			auth.POST("/logout", middleware.AuthMiddleware(), authHandler.Logout)
		}

		// 项目管理路由 (需要 JWT 认证)
		projects := api.Group("/projects", middleware.AuthMiddleware())
		{
			projects.POST("/", projectHandler.CreateProject)
			projects.GET("/", projectHandler.GetProjects)
			projects.DELETE("/:id", projectHandler.DeleteProject)
		}

		// Webhook 路由 (不需要 JWT，它们有自己的 secret 验证)
		webhooks := api.Group("/webhooks")
		{
			webhooks.POST("/github", webhookHandler.HandleGitHubWebhook)
			webhooks.POST("/gitlab", webhookHandler.HandleGitLabWebhook)
		}
	}

	log.Println("Routes setup complete.")
}
