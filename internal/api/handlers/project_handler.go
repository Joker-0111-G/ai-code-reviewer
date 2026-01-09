package handlers

import (
	"ai-code-reviewer/internal/api/middleware"
	"ai-code-reviewer/internal/models"
	"ai-code-reviewer/internal/repository"
	"ai-code-reviewer/internal/utils"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type ProjectHandler struct {
	projectRepo repository.ProjectRepository
	validate    *validator.Validate
}

func NewProjectHandler(projectRepo repository.ProjectRepository) *ProjectHandler {
	return &ProjectHandler{
		projectRepo: projectRepo,
		validate:    validator.New(),
	}
}

// CreateProjectRequest DTO
type CreateProjectRequest struct {
	Provider     string `json:"provider" validate:"required,oneof=github gitlab"`
	RepoFullName string `json:"repo_full_name" validate:"required"`
	AccessToken  string `json:"access_token" validate:"required"`
}

// CreateProject 处理添加新项目的请求
func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": utils.FormatValidationError(err)})
		return
	}

	// 从中间件获取用户 ID
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user ID from context"})
		return
	}

	// 【安全】加密 Access Token
	encryptedToken, err := utils.Encrypt(req.AccessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt access token"})
		return
	}

	project := &models.Project{
		UserID:               userID.(uint),
		Provider:             req.Provider,
		RepoFullName:         req.RepoFullName,
		EncryptedAccessToken: encryptedToken,
	}

	if err := h.projectRepo.CreateProject(project); err != nil {
		// 检查是否是唯一约束冲突
		if strings.Contains(err.Error(), "Duplicate entry") {
			c.JSON(http.StatusConflict, gin.H{"error": "This repository is already registered."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save project"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Project added successfully",
		"project": gin.H{
			"id":             project.ID,
			"provider":       project.Provider,
			"repo_full_name": project.RepoFullName,
			"created_at":     project.CreatedAt,
		},
	})
}

// GetProjects 获取用户的所有项目
func (h *ProjectHandler) GetProjects(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user ID from context"})
		return
	}

	projects, err := h.projectRepo.GetProjectsByUserID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve projects"})
		return
	}

	// 返回一个简化的项目列表，不包含敏感信息
	type ProjectResponse struct {
		ID           uint      `json:"id"`
		Provider     string    `json:"provider"`
		RepoFullName string    `json:"repo_full_name"`
		CreatedAt    time.Time `json:"created_at"`
	}
	var response []ProjectResponse
	for _, p := range projects {
		response = append(response, ProjectResponse{
			ID:           p.ID,
			Provider:     p.Provider,
			RepoFullName: p.RepoFullName,
			CreatedAt:    p.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, response)
}

// DeleteProject 删除一个项目
func (h *ProjectHandler) DeleteProject(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user ID from context"})
		return
	}

	projectIDStr := c.Param("id")
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID format"})
		return
	}

	// repo.DeleteProject 内部会检查 userID 是否匹配
	err = h.projectRepo.DeleteProject(uint(projectID), userID.(uint))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found or you do not have permission to delete it"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete project"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Project deleted successfully"})
}
