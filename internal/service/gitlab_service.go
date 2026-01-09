package service

import (
	"context" // <--- 1. 导入 context 包
	"fmt"
	"log"
	"strings"

	"github.com/xanzy/go-gitlab"
)

type GitLabService interface {
	GetDiff(token, projectID string, mrNumber int) (string, error)
	PostComment(token, projectID string, mrNumber int, body string) error
}

type gitLabService struct{}

// NewGitLabService 创建一个新的 GitLabService
func NewGitLabService() GitLabService {
	return &gitLabService{}
}

// getClient 创建一个 GitLab 客户端
func (s *gitLabService) getClient(token string) (*gitlab.Client, error) {
	client, err := gitlab.NewClient(token)
	if err != nil {
		log.Printf("ERROR: Failed to create GitLab client: %v", err)
		return nil, fmt.Errorf("failed to create gitlab client: %w", err)
	}
	return client, nil
}

// GetDiff 获取 MR 的 diff 内容
func (s *gitLabService) GetDiff(token, projectID string, mrNumber int) (string, error) {
	client, err := s.getClient(token)
	if err != nil {
		return "", err
	}

	// 2. 添加 context (nil 表示默认选项)
	changes, _, err := client.MergeRequests.GetMergeRequestChanges(projectID, mrNumber, nil, gitlab.WithContext(context.Background()))
	if err != nil {
		log.Printf("ERROR: Failed to get diff from GitLab (Project: %s, MR: %d): %v", projectID, mrNumber, err)
		return "", fmt.Errorf("failed to get diff from gitlab: %w", err)
	}

	// GitLab API 返回的是一个变更列表，我们需要将所有 diff 拼接起来
	var diffBuilder strings.Builder
	for _, change := range changes.Changes {
		diffBuilder.WriteString(change.Diff)
		diffBuilder.WriteString("\n---\n") // 添加分隔符
	}

	log.Printf("INFO: Successfully fetched diff from GitLab (Project: %s, MR: %d)", projectID, mrNumber)
	return diffBuilder.String(), nil
}

// PostComment 将评论 (Note) 发布到 MR
func (s *gitLabService) PostComment(token, projectID string, mrNumber int, body string) error {
	client, err := s.getClient(token)
	if err != nil {
		return err
	}

	noteBody := fmt.Sprintf("🤖 **AI 代码审查**:\n\n%s", body)

	opt := &gitlab.CreateMergeRequestNoteOptions{
		Body: &noteBody,
	}

	// 3. 添加 context
	_, _, err = client.Notes.CreateMergeRequestNote(projectID, mrNumber, opt, gitlab.WithContext(context.Background()))
	if err != nil {
		log.Printf("ERROR: Failed to post comment to GitLab (Project: %s, MR: %d): %v", projectID, mrNumber, err)
		return fmt.Errorf("failed to post comment to gitlab: %w", err)
	}

	log.Printf("INFO: Successfully posted comment to GitLab (Project: %s, MR: %d)", projectID, mrNumber)
	return nil
}
