package service

import (
	"ai-code-reviewer/internal/repository"
	"ai-code-reviewer/internal/utils"
	"log"

	"github.com/google/go-github/v58/github"
	"github.com/xanzy/go-gitlab"
)

type ReviewService interface {
	ProcessGitHubPR(event *github.PullRequestEvent)
	ProcessGitLabMR(event *gitlab.MergeEvent)
}

type reviewService struct {
	projectRepo   repository.ProjectRepository
	aiService     AIService
	githubService GitHubService
	gitlabService GitLabService
}

// NewReviewService 创建一个新的 ReviewService
func NewReviewService(
	projectRepo repository.ProjectRepository,
	aiService AIService,
	githubService GitHubService,
	gitlabService GitLabService,
) ReviewService {
	return &reviewService{
		projectRepo:   projectRepo,
		aiService:     aiService,
		githubService: githubService,
		gitlabService: gitlabService,
	}
}

// ProcessGitHubPR (在 goroutine 中异步运行)
func (s *reviewService) ProcessGitHubPR(event *github.PullRequestEvent) {
	repoFullName := event.Repo.GetFullName()
	prNumber := event.GetNumber()
	log.Printf("[GitHub] Processing PR #%d for repo %s", prNumber, repoFullName)

	// 1. 从数据库中查找这个项目，看它是否被我们的用户注册了
	project, err := s.projectRepo.GetProjectByRepoFullName(repoFullName)
	if err != nil {
		log.Printf("[GitHub] WARN: Repo %s not found in database. Ignoring webhook. %v", repoFullName, err)
		return
	}

	// 2. 解密存储的 Access Token
	accessToken, err := utils.Decrypt(project.EncryptedAccessToken)
	if err != nil {
		log.Printf("[GitHub] ERROR: Failed to decrypt access token for %s: %v", repoFullName, err)
		return
	}

	// 3. 解析 Owner 和 Repo
	owner, repo, err := s.githubService.ParseRepoFullName(repoFullName)
	if err != nil {
		log.Printf("[GitHub] ERROR: Invalid repo name %s: %v", repoFullName, err)
		return
	}

	// 4. 从 GitHub API 获取 Diff
	log.Printf("[GitHub] Fetching diff for PR #%d...", prNumber)
	diff, err := s.githubService.GetDiff(accessToken, owner, repo, prNumber)
	if err != nil {
		log.Printf("[GitHub] ERROR: Failed to get diff for PR #%d: %v", prNumber, err)
		return
	}

	// 限制 diff 长度，防止 AI API 超限或费用过高
	// Gemini 1.5 Flash 有 1M token (约 4M 字符) 上下文，但我们仍应设一个合理的限制
	if len(diff) > 100000 { // 限制 100k 字符
		log.Printf("[GitHub] Diff for PR #%d is too long (%d chars), posting truncated warning.", prNumber, len(diff))
		errMsg := "本次提交的 diff 过大 (超过 100k 字符)，AI 审查已跳过。请分批提交。"
		s.githubService.PostComment(accessToken, owner, repo, prNumber, errMsg)
		return
	}

	// 5. 调用 AI 服务
	log.Printf("[GitHub] Calling AI service for PR #%d...", prNumber)
	reviewComment, err := s.aiService.GenerateCodeReview(diff)
	if err != nil {
		log.Printf("[GitHub] ERROR: AI service failed for PR #%d: %v", prNumber, err)
		// (可选) 仍然可以发一个评论说 AI 失败了
		s.githubService.PostComment(accessToken, owner, repo, prNumber, "AI 审查时遇到一个内部错误。")
		return
	}

	// 6. 将评论发回 PR
	if err := s.githubService.PostComment(accessToken, owner, repo, prNumber, reviewComment); err != nil {
		log.Printf("[GitHub] ERROR: Failed to post comment for PR #%d: %v", prNumber, err)
	}

	log.Printf("[GitHub] Successfully processed PR #%d for repo %s", prNumber, repoFullName)
}

// ProcessGitLabMR (在 goroutine 中异步运行)
func (s *reviewService) ProcessGitLabMR(event *gitlab.MergeEvent) {
	// GitLab 使用 ProjectID (数字) 或 PathWithNamespace (user/repo)
	repoFullName := event.Project.PathWithNamespace
	mrNumber := event.ObjectAttributes.IID       // IID 是 MR 在项目内的编号
	projectID := event.Project.PathWithNamespace // 我们可以直接使用 "user/repo" 字符串作为 ID

	log.Printf("[GitLab] Processing MR !%d for repo %s", mrNumber, repoFullName)

	// 1. 查找项目
	project, err := s.projectRepo.GetProjectByRepoFullName(repoFullName)
	if err != nil {
		log.Printf("[GitLab] WARN: Repo %s not found in database. Ignoring webhook. %v", repoFullName, err)
		return
	}

	// 2. 解密 Token
	accessToken, err := utils.Decrypt(project.EncryptedAccessToken)
	if err != nil {
		log.Printf("[GitLab] ERROR: Failed to decrypt access token for %s: %v", repoFullName, err)
		return
	}

	// 3. 获取 Diff
	log.Printf("[GitLab] Fetching diff for MR !%d...", mrNumber)
	diff, err := s.gitlabService.GetDiff(accessToken, projectID, mrNumber)
	if err != nil {
		log.Printf("[GitLab] ERROR: Failed to get diff for MR !%d: %v", mrNumber, err)
		return
	}

	if len(diff) > 100000 {
		log.Printf("[GitLab] Diff for MR !%d is too long (%d chars), posting truncated warning.", mrNumber, len(diff))
		errMsg := "本次提交的 diff 过大 (超过 100k 字符)，AI 审查已跳过。请分批提交。"
		s.gitlabService.PostComment(accessToken, projectID, mrNumber, errMsg)
		return
	}

	// 4. 调用 AI
	log.Printf("[GitLab] Calling AI service for MR !%d...", mrNumber)
	reviewComment, err := s.aiService.GenerateCodeReview(diff)
	if err != nil {
		log.Printf("[GitLab] ERROR: AI service failed for MR !%d: %v", mrNumber, err)
		s.gitlabService.PostComment(accessToken, projectID, mrNumber, "AI 审查时遇到一个内部错误。")
		return
	}

	// 5. 发回评论
	if err := s.gitlabService.PostComment(accessToken, projectID, mrNumber, reviewComment); err != nil {
		log.Printf("[GitLab] ERROR: Failed to post comment for MR !%d: %v", mrNumber, err)
	}

	log.Printf("[GitLab] Successfully processed MR !%d for repo %s", mrNumber, repoFullName)
}
