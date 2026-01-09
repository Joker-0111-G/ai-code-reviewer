package service

import (
	"ai-code-reviewer/internal/config"
	"fmt"
	"gopkg.in/gomail.v2"
	"log"
)

type EmailService interface {
	SendVerificationEmail(toEmail, verificationToken string) error
}

type emailService struct {
	cfg config.EmailConfig
	d   *gomail.Dialer // 可重用的 Dialer
}

// NewEmailService 创建一个新的 EmailService
func NewEmailService() EmailService {
	cfg := config.Cfg.Email
	// 创建一个可重用的 dialer
	d := gomail.NewDialer(cfg.SMTPHost, cfg.SMTPPort, cfg.SenderEmail, cfg.SenderPassword)
	return &emailService{cfg: cfg, d: d}
}

// SendVerificationEmail 发送邮箱验证邮件
func (s *emailService) SendVerificationEmail(toEmail, verificationToken string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", s.cfg.SenderEmail)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "【AI代码审查】请验证您的邮箱地址")

	// 构建验证 URL
	verificationURL := fmt.Sprintf("%s/api/v1/auth/verify-email?token=%s", config.Cfg.Server.BaseURL, verificationToken)

	// 邮件正文 (HTML)
	m.SetBody("text/html", fmt.Sprintf(`
    <div style="font-family: Arial, sans-serif; line-height: 1.6;">
        <h2>欢迎使用 AI 代码审查工具!</h2>
        <p>感谢您的注册。请点击下方的按钮来验证您的邮箱地址：</p>
        <p>
            <a href="%s" style="display: inline-block; padding: 12px 20px; font-size: 16px; color: #ffffff; background-color: #007bff; text-decoration: none; border-radius: 5px;">
                点击这里验证
            </a>
        </p>
        <p>如果按钮无法点击，请复制以下链接到您的浏览器中打开：</p>
        <p>%s</p>
        <p>如果您没有注册此服务，请忽略这封邮件。</p>
    </div>
    `, verificationURL, verificationURL))

	// 发送邮件
	if err := s.d.DialAndSend(m); err != nil {
		log.Printf("ERROR: Failed to send verification email to %s: %v", toEmail, err)
		return err
	}

	log.Printf("INFO: Verification email sent successfully to %s", toEmail)
	return nil
}
