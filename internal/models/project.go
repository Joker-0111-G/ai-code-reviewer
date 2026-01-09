package models

import (
	"gorm.io/gorm"
	"time"
)

// Project 定义了用户连接的 Git 仓库
type Project struct {
	ID           uint   `gorm:"primaryKey"`
	UserID       uint   `gorm:"not null;index"`                         // 关联到 User.ID
	Provider     string `gorm:"type:varchar(50);not null"`              // "github" or "gitlab"
	RepoFullName string `gorm:"type:varchar(255);not null;uniqueIndex"` // "owner/repo_name"

	// 【安全】存储加密后的 Access Token
	EncryptedAccessToken string `gorm:"type:text;not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
