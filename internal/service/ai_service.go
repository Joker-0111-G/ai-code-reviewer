package service

import (
	"ai-code-reviewer/internal/config"
	"context"
	"fmt"
	"log"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type AIService interface {
	GenerateCodeReview(diff string) (string, error)
	GenerateCommitMessage(diff string) (string, error)
}

type aiService struct {
	geminiClient *genai.GenerativeModel
}

// NewAIService 创建一个新的 AIService
func NewAIService() AIService {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(config.Cfg.AI.GeminiAPIKey))
	if err != nil {
		log.Fatalf("FATAL: Failed to create Gemini client: %v", err)
	}

	// gemini-1.5-flash 是一个速度快、成本低、上下文窗口大的好选择
	model := client.GenerativeModel("gemini-1.5-flash")
	// 可选：设置安全设置以允许更多内容
	model.SafetySettings = []*genai.SafetySetting{
		{
			Category:  genai.HarmCategoryHarassment,
			Threshold: genai.HarmBlockNone,
		},
		{
			Category:  genai.HarmCategoryHateSpeech,
			Threshold: genai.HarmBlockNone,
		},
		{
			Category:  genai.HarmCategorySexuallyExplicit,
			Threshold: genai.HarmBlockNone,
		},
		{
			Category:  genai.HarmCategoryDangerousContent,
			Threshold: genai.HarmBlockNone,
		},
	}

	return &aiService{geminiClient: model}
}

// callAI 是一个通用的 Gemini 调用函数
func (s *aiService) callAI(prompt string) (string, error) {
	ctx := context.Background()

	log.Println("INFO: Sending request to Gemini AI...")
	resp, err := s.geminiClient.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		log.Printf("ERROR: Gemini API error: %v", err)
		return "", fmt.Errorf("gemini API error: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		log.Println("ERROR: Gemini returned no content")
		return "", fmt.Errorf("gemini returned no content")
	}

	// 提取文本响应
	reviewText, ok := resp.Candidates[0].Content.Parts[0].(genai.Text)
	if !ok {
		log.Println("ERROR: Gemini response format error, expected genai.Text")
		return "", fmt.Errorf("gemini response format error")
	}

	log.Println("INFO: Received response from Gemini AI.")
	return string(reviewText), nil
}

// GenerateCodeReview 使用 AI 分析 diff 并生成代码审查
func (s *aiService) GenerateCodeReview(diff string) (string, error) {
	// 【关键】Prompt Engineering (提示词工程)
	prompt := fmt.Sprintf(`
你是一个资深的软件工程师和代码审查专家。你的任务是审查以下 'git diff' 格式的代码变更。

请遵循以下规则：
1.  **审查重点**: 识别潜在的BUG、性能问题、安全漏洞、可读性差、非最佳实践或不符合通用编码规范的代码。
2.  **提供建议**: 你的评论必须是建设性的、清晰的、并且是中文。如果可能，请提供修改建议。
3.  **简洁明了**: 只输出审查评论。不要包含任何前导或后导的客套话 (如 "你好" 或 "审查完毕")。
4.  **无问题时**: 如果代码质量很好，没有发现任何问题，请回复 "代码质量很好，未发现明显问题。"
5.  **格式**: 使用 Markdown 格式化你的评论，以便在 GitHub/GitLab 上清晰显示。

Git Diff 如下:
---
%s
---
`, diff)

	return s.callAI(prompt)
}

// GenerateCommitMessage 使用 AI 分析 diff 并生成 Commit Message
func (s *aiService) GenerateCommitMessage(diff string) (string, error) {
	// 遵循 "Conventional Commits" 规范的 Prompt
	prompt := fmt.Sprintf(`
根据以下的 'git diff' 内容，严格按照 "Conventional Commits" (https://www.conventionalcommits.org/) 规范，生成一个 Git 提交信息。

你的回复必须严格遵循以下格式 (包括空行)：
<type>(<scope>): <subject>

<body>

<footer>

规则:
1.  **type**: 必须是 feat, fix, docs, style, refactor, perf, test, build, ci, chore 之一。
2.  **scope**: (可选) 括号内是修改的范围，如 "api", "db", "auth"。
3.  **subject**: 简短的描述，小写开头，不要句号。
4.  **body**: (可选) 详细描述变更。
5.  **footer**: (可选) 用于 BREAKING CHANGE 或 "Fixes #123"。
6.  **语言**: 使用中文。
7.  **简洁**: 只输出 commit message 本身，不要包含 "这是 commit message:" 之类的前导词。

Git Diff 如下:
---
%s
---
`, diff)

	return s.callAI(prompt)
}
