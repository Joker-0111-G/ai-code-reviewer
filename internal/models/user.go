package models

import (
	"gorm.io/gorm"
	"time"
)

// User 定义了用户模型
type User struct {
	ID                uint   `gorm:"primaryKey"`
	Email             string `gorm:"type:varchar(191);uniqueIndex;not null"`
	PasswordHash      string `gorm:"type:varchar(255);not null"`
	IsVerified        bool   `gorm:"default:false"`
	VerificationToken string `gorm:"type:varchar(255);uniqueIndex"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         gorm.DeletedAt `gorm:"index"`

	// 关系：一个用户可以有多个项目
	Projects []Project `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
}
