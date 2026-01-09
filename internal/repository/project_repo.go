package repository

import (
	"ai-code-reviewer/internal/models"
	"gorm.io/gorm"
)

// ProjectRepository 定义了项目仓库的接口
type ProjectRepository interface {
	CreateProject(project *models.Project) error
	GetProjectByID(id uint) (*models.Project, error)
	GetProjectByRepoFullName(repoFullName string) (*models.Project, error)
	GetProjectsByUserID(userID uint) ([]models.Project, error)
	DeleteProject(id uint, userID uint) error // 确保用户只能删除自己的项目
}

// projectRepository 实现了 ProjectRepository 接口
type projectRepository struct {
	db *gorm.DB
}

// NewProjectRepository 创建一个新的 projectRepository 实例
func NewProjectRepository(db *gorm.DB) ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) CreateProject(project *models.Project) error {
	return r.db.Create(project).Error
}

func (r *projectRepository) GetProjectByID(id uint) (*models.Project, error) {
	var project models.Project
	if err := r.db.Where("id = ?", id).First(&project).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *projectRepository) GetProjectByRepoFullName(repoFullName string) (*models.Project, error) {
	var project models.Project
	if err := r.db.Where("repo_full_name = ?", repoFullName).First(&project).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *projectRepository) GetProjectsByUserID(userID uint) ([]models.Project, error) {
	var projects []models.Project
	if err := r.db.Where("user_id = ?", userID).Find(&projects).Error; err != nil {
		return nil, err
	}
	return projects, nil
}

func (r *projectRepository) DeleteProject(id uint, userID uint) error {
	// 使用带条件的删除，确保用户只能删除自己的项目
	result := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Project{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound // 或者一个自定义的 "not found or not allowed" 错误
	}
	return nil
}
