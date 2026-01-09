package service

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/google/go-github/v58/github"
	"golang.org/x/oauth2"
)

type GitHubService interface {
	GetDiff(token, owner, repo string, prNumber int) (string, error)
	PostComment(token, owner, repo string, prNumber int, body string) error
	ParseRepoFullName(fullName string) (string, string, error)
}

type gitHubService struct{}

// NewGitHubService 创建一个新的 GitHubService
func NewGitHubService() GitHubService {
	return &gitHubService{}
}

// getClient 使用 Access Token 创建一个 GitHub 客户端
func (s *gitHubService) getClient(token string) *github.Client {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	return github.NewClient(tc)
}

// GetDiff 获取 PR 的 diff 内容
func (s *gitHubService) GetDiff(token, owner, repo string, prNumber int) (string, error) {
	client := s.getClient(token)
	ctx := context.Background()

	// GetRaw API 返回原始的 diff 文本
	diff, _, err := client.PullRequests.GetRaw(ctx, owner, repo, prNumber, github.RawOptions{Type: github.Diff})
	if err != nil {
		log.Printf("ERROR: Failed to get diff from GitHub (Repo: %s/%s, PR: %d): %v", owner, repo, prNumber, err)
		return "", fmt.Errorf("failed to get diff from github: %w", err)
	}

	log.Printf("INFO: Successfully fetched diff from GitHub (Repo: %s/%s, PR: %d)", owner, repo, prNumber)
	return diff, nil
}

// PostComment 将评论发布到 PR
func (s *gitHubService) PostComment(token, owner, repo string, prNumber int, body string) error {
	client := s.getClient(token)
	ctx := context.Background()

	// 格式化评论
	commentBody := fmt.Sprintf("🤖 **AI 代码审查**:\n\n%s", body)
	comment := &github.IssueComment{
		Body: &commentBody,
	}

	_, _, err := client.Issues.CreateComment(ctx, owner, repo, prNumber, comment)
	if err != nil {
		log.Printf("ERROR: Failed to post comment to GitHub (Repo: %s/%s, PR: %d): %v", owner, repo, prNumber, err)
		return fmt.Errorf("failed to post comment to github: %w", err)
	}

	log.Printf("INFO: Successfully posted comment to GitHub (Repo: %s/%s, PR: %d)", owner, repo, prNumber)
	return nil
}

// ParseRepoFullName 将 "owner/repo" 拆分为 "owner" 和 "repo"
func (s *gitHubService) ParseRepoFullName(fullName string) (string, string, error) {
	parts := strings.Split(fullName, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid repo full name format: %s", fullName)
	}
	return parts[0], parts[1], nil
}
