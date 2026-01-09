package middleware

import (
	"ai-code-reviewer/internal/utils"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

const (
	// UserIDKey 是存储在 Gin Context 中的用户 ID 的键
	UserIDKey = "userID"
)

// AuthMiddleware 是一个 JWT 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		// "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := utils.ValidateJWT(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// 将用户 ID 存储在上下文中，以便后续 handler 使用
		c.Set(UserIDKey, claims.UserID)

		c.Next()
	}
}
