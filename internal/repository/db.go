package repository

import (
	"ai-code-reviewer/internal/config"
	"ai-code-reviewer/internal/models"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB() {
	dsn := config.Cfg.Database.DSN

	// 配置 GORM 日志
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second, // 慢 SQL 阈值
			LogLevel:                  logger.Info, // 日志级别
			IgnoreRecordNotFoundError: false,       // 忽略 ErrRecordNotFound 错误
			Colorful:                  true,        // 启用彩色打印
		},
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})

	if err != nil {
		log.Fatalf("FATAL: Failed to connect to database: %v", err)
	}

	log.Println("Database connection established successfully.")
	DB = db

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("FATAL: Failed to get underlying sql.DB: %v", err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
}

// AutoMigrate 运行 GORM 自动迁移
func AutoMigrate() {
	if DB == nil {
		log.Fatalln("FATAL: Database not initialized before migration.")
	}

	log.Println("Running database migrations...")
	// 自动迁移 (创建/更新表)
	// 注意：GORM 的 AutoMigrate 只会添加缺失的表、列和索引，
	// 它不会更改现有列的类型或删除未使用的列以保护数据。
	err := DB.AutoMigrate(
		&models.User{},
		&models.Project{},
	)
	if err != nil {
		log.Fatalf("FATAL: Failed to migrate database: %v", err)
	}
	log.Println("Database migration completed.")
}
