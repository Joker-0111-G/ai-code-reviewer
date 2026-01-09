# AI 代码审查与提交信息生成工具



本项目是一个 Go 后端服务，它同时托管一个简单的前端页面。它可以接收来自 GitHub 或 GitLab 的 Webhook。当有新的 Pull Request (PR) 或 Merge Request (MR) 创建时，服务会自动拉取 `diff` 信息，调用 AI (Gemini) 进行分析，并将审查评论（Code Review）自动发回 PR/MR 中。



## ✨ 功能特性



- **自动化代码审查**：在 PR/MR 创建或更新时，自动触发 AI 进行代码分析。
- **多平台支持**：通过 Webhook 同时支持 GitHub 和 GitLab。
- **Web 界面**：内置简单的 Web 页面，用于用户注册、登录和添加新项目。
- **安全认证**：基于 JWT 的用户注册、登录和邮箱验证流程。
- **安全存储**：用户的 Git Access Token (PAT) 在存入数据库前经过 AES-32 加密。
- **同源部署**：Go 后端直接提供前端页面，规避了复杂的 CORS 配置。



## 🛠️ 技术栈



- **后端框架**: `gin-gonic/gin`
- **数据库 ORM**: `gorm.io/gorm`
- **数据库**: `gorm.io/driver/mysql` (MySQL)
- **配置管理**: `github.com/spf13/viper`
- **AI SDK**: `github.com/google/generative-ai-go/genai` (Google Gemini)
- **Git API 客户端**:
  - `github.com/google/go-github/v58`
  - `github.com/xanzy/go-gitlab`
- **认证**: `github.com/golang-jwt/jwt/v5`
- **邮件发送**: `gopkg.in/gomail.v2`
- **密码哈希**: `golang.org/x/crypto/bcrypt`
- **请求校验**: `github.com/go-playground/validator/v10`



## 🚀 快速上手与本地部署





### 1. 项目设置



**1.1 创建项目目录结构**

在您的工作区运行以下命令来创建项目骨架：

Bash

```
# 1. 创建主目录
mkdir ai-code-reviewer
cd ai-code-reviewer

# 2. 初始化 Go Module
go mod init ai-code-reviewer

# 3. 创建所有目录
mkdir -p cmd/server
mkdir -p configs
mkdir -p frontend
mkdir -p internal/api/handlers
mkdir -p internal/api/middleware
mkdir -p internal/config
mkdir -p internal/models
mkdir -p internal/repository
mkdir -p internal/service
mkdir -p internal/utils
```

**1.2 添加前端文件**

将您的 `index.html` 文件 放入 `frontend/` 目录中。

**1.3 安装所有 Go 依赖**

运行以下命令来安装项目所需的所有 Go 模块：

Bash

```
# Gin Web 框架
go get github.com/gin-gonic/gin

# GORM (ORM) 和 MySQL 驱动
go get gorm.io/gorm
go get gorm.io/driver/mysql

# Viper (配置管理)
go get github.com/spf13/viper

# Gemini AI SDK
go get github.com/google/generative-ai-go/genai

# GitHub 和 GitLab API 客户端
go get github.com/google/go-github/v58
go get github.com/xanzy/go-gitlab

# JWT (Token 认证)
go get github.com/golang-jwt/jwt/v5

# Bcrypt (密码哈希)
go get golang.org/x/crypto/bcrypt

# Gomail (邮件发送)
go get gopkg.in/gomail.v2

# Validator (请求体验证)
go get github.com/go-playground/validator/v10
```



### 2. 项目配置 (关键步骤)



在运行服务之前，您**必须**在 `configs/` 目录下创建一个 `config.yaml` 文件。

**`configs/config.yaml` 模板：**

```
server:
  port: "8080"
  # 这一项在运行 ngrok 后需要修改
  base_url: "http://localhost:8080" 

database:
  # 确保替换为您的 MySQL 用户、密码和数据库名
  dsn: "root:YOUR_MYSQL_PASSWORD@tcp(127.0.0.1:3306)/ai_code_reviewer?charset=utf8mb4&parseTime=True&loc=Local"

jwt:
  # 必须是32个字符长 (或更长)
  secret: "YOUR_SUPER_SECRET_JWT_KEY_32_CHARS"
  expires_in_hours: 72

email:
  smtp_host: "smtp.gmail.com"
  smtp_port: 587
  sender_email: "YOUR_EMAIL@gmail.com" # 【您的发件箱】
  sender_password: "YOUR_16_CHAR_GMAIL_APP_PASSWORD" # 【您的邮箱应用专用密码】

ai:
  gemini_api_key: "YOUR_GEMINI_API_KEY" # 【您的 Gemini API Key】

webhook_secrets:
  github: "YOUR_STRONG_GITHUB_WEBHOOK_SECRET" # 【用于 GitHub Webhook 的密钥】
  gitlab: "YOUR_STRONG_GITLAB_WEBHOOK_SECRET" # 【用于 GitLab Webhook 的密钥】

encryption:
  # 必须是 32 字节 (32 字符) 长
  aes_key: "YOUR_32_CHAR_ENCRYPTION_KEY_AES" 
```



### 3. 运行项目



**3.1 启动 Go 后端服务**

确保您位于 `ai-code-reviewer` 根目录：

```
# 1. 整理所有依赖
go mod tidy

# 2. 运行服务器
go run ./cmd/server/main.go
```

**3.2 使用 `ngrok` 暴露本地服务**

**这一步是必需的**，因为 GitHub/GitLab 的服务器需要一个公网 URL 才能向您的服务发送 Webhook。

1. 下载并安装 [ngrok](https://ngrok.com/download)。

2. 在**新的**终端窗口中运行 `ngrok`：

   ```
   ngrok http 8080
   ```

3. `ngrok` 会给您一个 `Forwarding` URL，例如：`https://random-string.ngrok-free.app`。

4. **重要：** 回到您的 `configs/config.yaml` 文件，将 `server.base_url` 更新为这个 ngrok URL。

   - **原因：** 这是为了确保发送到用户邮箱的“验证链接”指向公网 URL，而不是 `localhost`。

5. **重启您的 Go 服务** (Ctrl+C 然后 `go run ./cmd/server/main.go`) 以加载新的 `base_url`。



## 📖 使用与测试指南



### 步骤 1：注册、登录并添加项目 (Web 界面)

现在您的服务已在运行，您可以通过**本地浏览器**访问它。

1. **访问 Web 界面**：
   - 打开浏览器，访问 `http://localhost:8080/`
   - （**注意：** 访问 `localhost` 而不是 `ngrok` URL，以确保同源策略生效）。
2. **注册用户**：
   - 在网页的“注册”表单中，输入您的邮箱和密码，然后点击“注册”。
3. **验证邮箱**：
   - 检查您的收件箱 (以及垃圾邮件箱)。
   - 点击邮件中的验证链接。它会打开一个 `ngrok` URL (例如 `https://.../api/v1/auth/verify-email?token=...`)。
   - 浏览器会显示 "邮箱验证成功!"。
4. **登录**：
   - 返回 `http://localhost:8080/`。
   - 使用网页上的“登录”表单进行登录。
   - 登录成功后，您的 JWT Token 会被自动保存在浏览器中。



### 步骤 2：获取 PAT (手动)



这一步仍然**必须手动**在 GitHub/GitLab 网站上完成。

- **GitHub:** 前往 `Settings` > `Developer settings` > `Tokens (classic)` > `Generate new token`。
  - **权限 (Scopes):** 必须勾选 **`repo`**。
- **GitLab:** 前往 `Preferences` > `Access Tokens` > `Add new token`。
  - **权限 (Scopes):** 必须勾选 **`api`**。
- **（关键）** 复制新生成的 PAT (例如 `ghp_...` 或 `glpat-...`)。



### 步骤 3：添加项目 (Web 界面)



1. 返回 `http://localhost:8080/` (确保您已登录)。
2. 在网页的“添加新项目”表单中：
   - 选择**平台** (GitHub/GitLab)。
   - 填入**仓库全名** (例如: `your-username/your-test-repo`)。
   - 在 **Access Token (PAT)** 字段中，粘贴您在**步骤 2**中复制的 PAT。
3. 点击“添加项目”。
4. **结果**：页面会提示“项目添加成功！下一步请手动配置 Webhook。”。



### 步骤 4：配置 Webhook (手动)



这一步是告诉 GitHub/GitLab 如何通知您的服务。

**4.1 GitHub Webhook**

1. 进入您的测试仓库 -> Settings -> Webhooks -> Add webhook。
2. **Payload URL:** 填入您的 **`ngrok`** URL (例如: `https://random-string.ngrok-free.app/api/v1/webhooks/github`)。
3. **Content type:** `application/json`。
4. **Secret:** 填入您在 `config.yaml` 中设置的 `webhook_secrets.github` 值。
5. **Events:** 选择 "Let me select individual events." -> **只勾选 "Pull requests"**。
6. 点击 "Add webhook"。

**4.2 GitLab Webhook**

1. 进入您的测试项目 -> Settings -> Webhooks。
2. **URL:** 填入您的 **`ngrok`** URL (例如: `https://random-string.ngrok-free.app/api/v1/webhooks/gitlab`)。
3. **Secret token:** 填入您在 `config.yaml` 中设置的 `webhook_secrets.gitlab` 值。
4. **Trigger:** **只勾选 "Merge request events"**。
5. 点击 "Add webhook"。



### 步骤 5：最终测试



1. 在您配置好的测试仓库中，创建一个新分支 (`git checkout -b ai-test`)。
2. 修改一些代码，然后 `git add .`, `git commit -m "test"`。
3. Push 分支 (`git push -u origin ai-test`)。
4. 在 GitHub/GitLab 上发起一个新的 Pull Request (或 Merge Request)。
5. **观察：**
   - `ngrok` 终端应该会显示一个 `POST /api/v1/webhooks/github 200 OK`。
   - 您的 Go 服务日志应该会显示 `INFO: Received GitHub PR event...`，然后是 `INFO: [GitHub] Processing PR...`。
   - 几秒钟后，刷新您的 PR 页面。您应该会看到一个来自您的机器人（使用您的 PAT）发布的、带有 AI 审查结果的评论。

恭喜！您已成功构建了一个功能完整的 AI 代码审查服务。



## 📄 API 概览



（所有 API 均通过 `http://localhost:8080` 上的 Web 界面自动调用）



### Auth



- `POST /api/v1/auth/register`：注册新用户。
- `POST /api/v1/auth/login`：用户登录，返回 JWT。
- `GET /api/v1/auth/verify-email`：处理来自邮件的验证 token。
- `POST /api/v1/auth/logout`：(需 JWT) 注销（占位符，需配合黑名单）。



### Projects (需 JWT 认证)



- `POST /api/v1/projects`：添加一个新的 Git 仓库。
- `GET /api/v1/projects`：获取当前用户的所有项目。
- `DELETE /api/v1/projects/:id`：删除一个项目。



### Webhooks (由 Git 平台调用)



- `POST /api/v1/webhooks/github`：接收来自 GitHub 的 PR 事件。
- `POST /api/v1/webhooks/gitlab`：接收来自 GitLab 的 MR 事件。

------



## 📄 许可



本项目采用 MIT 许可。