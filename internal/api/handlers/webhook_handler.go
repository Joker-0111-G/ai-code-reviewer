package handlers

import (
	"ai-code-reviewer/internal/config"
	"ai-code-reviewer/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/go-github/v58/github" // <--- 关键导入
	"github.com/xanzy/go-gitlab"
	"io"
	"log"
	"net/http"
)

type WebhookHandler struct {
	reviewService service.ReviewService
}

func NewWebhookHandler(reviewService service.ReviewService) *WebhookHandler {
	return &WebhookHandler{
		reviewService: reviewService,
	}
}

// HandleGitHubWebhook 处理 GitHub Webhook
func (h *WebhookHandler) HandleGitHubWebhook(c *gin.Context) {
	// 1. 验证 Webhook Secret
	payload, err := github.ValidatePayload(c.Request, []byte(config.Cfg.Webhook.GitHub))
	if err != nil {
		log.Printf("ERROR: Invalid GitHub webhook signature: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
		return
	}

	// 2. 解析事件
	// WebHookType 会从 X-GitHub-Event header 中获取事件类型
	event, err := github.ParseWebHook(github.WebHookType(c.Request), payload) // <--- 错误行 94 在这里
	if err != nil {
		log.Printf("ERROR: Failed to parse GitHub webhook: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse webhook"})
		return
	}

	// 3. 判断事件类型
	switch e := event.(type) {
	case *github.PullRequestEvent:
		// 4. 只处理 "opened" (新PR) 或 "synchronize" (提交更新)
		action := e.GetAction()
		if action == "opened" || action == "synchronize" {
			log.Printf("INFO: Received GitHub PR event: %s, Number: %d", action, e.GetNumber())

			go h.reviewService.ProcessGitHubPR(e)

			c.JSON(http.StatusOK, gin.H{"status": "received", "action": "processing"})
			return
		}

		log.Printf("INFO: Ignoring GitHub PR event with action: %s", action)

	default:
		log.Printf("INFO: Received unhandled GitHub event type: %T", e)
	}

	// 5. 对所有其他情况立即响应 OK
	c.JSON(http.StatusOK, gin.H{"status": "received", "action": "ignored"})
}

// HandleGitLabWebhook 处理 GitLab Webhook
func (h *WebhookHandler) HandleGitLabWebhook(c *gin.Context) {
	// 1. 验证 GitLab Secret Token
	token := c.GetHeader("X-Gitlab-Token")
	if token != config.Cfg.Webhook.GitLab {
		log.Printf("ERROR: Invalid GitLab webhook token. Got: %s", token)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	// 2. 解析事件
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		log.Printf("ERROR: Failed to read GitLab webhook body: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read body"})
		return
	}

	// WebHookType 会从 X-Gitlab-Event header 中获取事件类型
	event, err := gitlab.ParseWebhook(gitlab.WebhookEventType(c.Request), payload)
	if err != nil {
		log.Printf("ERROR: Failed to parse GitLab webhook: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse webhook"})
		return
	}

	// 3. 判断事件类型
	switch e := event.(type) {
	case *gitlab.MergeEvent:
		// 4. 只处理 "open", "reopen", "update"
		action := e.ObjectAttributes.Action
		if action == "open" || action == "reopen" || action == "update" {
			log.Printf("INFO: Received GitLab MR event: %s, IID: %d", action, e.ObjectAttributes.IID)

			go h.reviewService.ProcessGitLabMR(e)

			c.JSON(http.StatusOK, gin.H{"status": "received", "action": "processing"})
			return
		}

		log.Printf("INFO: Ignoring GitLab MR event with action: %s", action)

	default:
		log.Printf("INFO: Received unhandled GitLab event type: %T", e)
	}

	// 5. 立即响应
	c.JSON(http.StatusOK, gin.H{"status": "received", "action": "ignored"})
}
