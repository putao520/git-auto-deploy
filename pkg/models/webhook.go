package models

import (
	"fmt"
	"strings"
	"time"
)

// WebhookEvent 表示从Git平台接收到的webhook事件
type WebhookEvent struct {
	Ref        string      `json:"ref"`
	Repository *Repository `json:"repository"`
	HeadCommit *Commit     `json:"head_commit"`
	Pusher     *Author     `json:"pusher"`
	Platform   string      `json:"platform"`
	EventType  string      `json:"event_type"`
	ReceivedAt time.Time   `json:"received_at"`
	Signature  string      `json:"signature"`
	RawPayload []byte      `json:"raw_payload"`
}

// ExtractBranch 从ref中提取分支名
func (w *WebhookEvent) ExtractBranch() string {
	if w.Ref == "" {
		return ""
	}

	// 处理分支引用: refs/heads/branch-name
	if strings.HasPrefix(w.Ref, "refs/heads/") {
		return strings.TrimPrefix(w.Ref, "refs/heads/")
	}

	// 处理标签引用: refs/tags/tag-name
	if strings.HasPrefix(w.Ref, "refs/tags/") {
		return strings.TrimPrefix(w.Ref, "refs/tags/")
	}

	// 其他情况直接返回
	return w.Ref
}

// IsValidBranch 检查是否为有效的分支引用
func (w *WebhookEvent) IsValidBranch() bool {
	return strings.HasPrefix(w.Ref, "refs/heads/")
}

// GetCommitMessage 获取提交信息
func (w *WebhookEvent) GetCommitMessage() string {
	if w.HeadCommit == nil {
		return ""
	}
	return w.HeadCommit.Message
}

// Repository 表示仓库信息
type Repository struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	CloneURL string `json:"clone_url"`
	SSHURL   string `json:"ssh_url"`
}

// GetProjectName 获取项目名称
func (r *Repository) GetProjectName() string {
	if r.Name != "" {
		return r.Name
	}
	return r.FullName
}

// Commit 表示提交信息
type Commit struct {
	ID      string  `json:"id"`
	Message string  `json:"message"`
	Author  *Author `json:"author"`
}

// GetShortID 获取短提交ID
func (c *Commit) GetShortID() string {
	if len(c.ID) > 7 {
		return c.ID[:7]
	}
	return c.ID
}

// Author 表示提交作者
type Author struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// GetDisplayName 返回作者的显示名称
func (a *Author) GetDisplayName() string {
	if a.Name != "" && a.Email != "" {
		return fmt.Sprintf("%s <%s>", a.Name, a.Email)
	}
	if a.Name != "" {
		return a.Name
	}
	if a.Email != "" {
		return a.Email
	}
	return "未知用户"
}

// WebhookHeaders 表示webhook请求头
type WebhookHeaders struct {
	Signature   string `json:"signature"`
	Event       string `json:"event"`
	Delivery    string `json:"delivery"`
	UserAgent   string `json:"user_agent"`
	ContentType string `json:"content_type"`
}
