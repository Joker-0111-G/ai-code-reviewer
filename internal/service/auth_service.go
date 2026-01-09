package service

import (
	"ai-code-reviewer/internal/models"
	"ai-code-reviewer/internal/repository"
	"ai-code-reviewer/internal/utils"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"gorm.io/gorm"
	"log"
)

type AuthService interface {
	Register(email, password string) error
	VerifyEmail(token string) error
	Login(email, password string) (string, *models.User, error)
}

type authService struct {
	userRepo     repository.UserRepository
	emailService EmailService
}

// NewAuthService 创建一个新的 AuthService
func NewAuthService(userRepo repository.UserRepository, emailService EmailService) AuthService {
	return &authService{
		userRepo:     userRepo,
		emailService: emailService,
	}
}

// Register 处理新用户注册
func (s *authService) Register(email, password string) error {
	// 1. 检查邮箱是否已存在
	if _, err := s.userRepo.GetUserByEmail(email); err == nil {
		log.Printf("WARN: Registration attempt for existing email: %s", email)
		return errors.New("email already exists")
	}

	// 2. 哈希密码
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		log.Printf("ERROR: Failed to hash password: %v", err)
		return errors.New("failed to hash password")
	}

	// 3. 生成 32 字节 (64 字符) 的验证Token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		log.Printf("ERROR: Failed to generate verification token: %v", err)
		return errors.New("failed to generate token")
	}
	token := hex.EncodeToString(tokenBytes)

	// 4. 创建用户实例
	user := &models.User{
		Email:             email,
		PasswordHash:      hashedPassword,
		IsVerified:        false,
		VerificationToken: token,
	}

	// 5. 保存到数据库
	if err := s.userRepo.CreateUser(user); err != nil {
		log.Printf("ERROR: Failed to create user in db: %v", err)
		return errors.New("failed to create user")
	}

	// 6. 异步发送验证邮件
	go func() {
		err := s.emailService.SendVerificationEmail(email, token)
		if err != nil {
			log.Printf("ERROR: Failed to send verification email asynchronously: %v", err)
		}
	}()

	log.Printf("INFO: User registered successfully, verification email pending: %s", email)
	return nil
}

// VerifyEmail 验证邮箱 token
func (s *authService) VerifyEmail(token string) error {
	user, err := s.userRepo.GetUserByVerificationToken(token)
	if err != nil {
		log.Printf("WARN: Invalid or expired verification token used: %s", token)
		return errors.New("invalid or expired token")
	}

	// 标记为已验证，并清除 token
	user.IsVerified = true
	user.VerificationToken = "" // 设为空，防止重复使用

	if err := s.userRepo.UpdateUser(user); err != nil {
		log.Printf("ERROR: Failed to update user verification status for user %d: %v", user.ID, err)
		return errors.New("failed to update user verification status")
	}

	log.Printf("INFO: Email verified successfully for user: %s", user.Email)
	return nil
}

// Login 处理用户登录
func (s *authService) Login(email, password string) (string, *models.User, error) {
	// 1. 查找用户
	user, err := s.userRepo.GetUserByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("WARN: Login attempt for non-existent user: %s", email)
			return "", nil, errors.New("invalid credentials")
		}
		log.Printf("ERROR: Failed to get user by email during login: %v", err)
		return "", nil, err
	}

	// 2. 检查邮箱是否已验证
	if !user.IsVerified {
		log.Printf("WARN: Login attempt from unverified email: %s", email)
		return "", nil, errors.New("email not verified")
	}

	// 3. 验证密码
	if !utils.CheckPasswordHash(password, user.PasswordHash) {
		log.Printf("WARN: Invalid password attempt for user: %s", email)
		return "", nil, errors.New("invalid credentials")
	}

	// 4. 生成 JWT
	token, err := utils.GenerateJWT(user.ID)
	if err != nil {
		log.Printf("ERROR: Failed to generate JWT for user %d: %v", user.ID, err)
		return "", nil, errors.New("failed to generate token")
	}

	log.Printf("INFO: User logged in successfully: %s", email)
	return token, user, nil
}
