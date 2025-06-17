package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookEvent_ExtractBranch(t *testing.T) {
	tests := []struct {
		name     string
		ref      string
		expected string
	}{
		{
			name:     "主分支",
			ref:      "refs/heads/main",
			expected: "main",
		},
		{
			name:     "特性分支",
			ref:      "refs/heads/feature/user-auth",
			expected: "feature/user-auth",
		},
		{
			name:     "修复分支",
			ref:      "refs/heads/hotfix/security-fix",
			expected: "hotfix/security-fix",
		},
		{
			name:     "标签引用",
			ref:      "refs/tags/v1.0.0",
			expected: "v1.0.0",
		},
		{
			name:     "空引用",
			ref:      "",
			expected: "",
		},
		{
			name:     "无效格式",
			ref:      "invalid-ref-format",
			expected: "invalid-ref-format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := &WebhookEvent{Ref: tt.ref}
			result := event.ExtractBranch()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestWebhookEvent_IsValidBranch(t *testing.T) {
	tests := []struct {
		name     string
		ref      string
		expected bool
	}{
		{
			name:     "有效分支",
			ref:      "refs/heads/main",
			expected: true,
		},
		{
			name:     "标签不是分支",
			ref:      "refs/tags/v1.0.0",
			expected: false,
		},
		{
			name:     "空引用",
			ref:      "",
			expected: false,
		},
		{
			name:     "无效格式",
			ref:      "invalid-ref",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := &WebhookEvent{Ref: tt.ref}
			result := event.IsValidBranch()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestWebhookEvent_GetCommitMessage(t *testing.T) {
	tests := []struct {
		name     string
		event    *WebhookEvent
		expected string
	}{
		{
			name: "有提交信息",
			event: &WebhookEvent{
				HeadCommit: &Commit{
					Message: "feat: 添加用户认证功能",
				},
			},
			expected: "feat: 添加用户认证功能",
		},
		{
			name: "无提交对象",
			event: &WebhookEvent{
				HeadCommit: nil,
			},
			expected: "",
		},
		{
			name: "空提交信息",
			event: &WebhookEvent{
				HeadCommit: &Commit{
					Message: "",
				},
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.event.GetCommitMessage()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestWebhookEvent_JSONSerialization(t *testing.T) {
	// 创建测试数据
	originalEvent := &WebhookEvent{
		Ref: "refs/heads/main",
		Repository: &Repository{
			Name:     "test-repo",
			FullName: "user/test-repo",
			CloneURL: "https://github.com/user/test-repo.git",
		},
		HeadCommit: &Commit{
			ID:      "abc123",
			Message: "测试提交",
			Author: &Author{
				Name:  "测试用户",
				Email: "test@example.com",
			},
		},
		Pusher: &Author{
			Name:  "推送用户",
			Email: "pusher@example.com",
		},
	}

	// 序列化
	jsonData, err := json.Marshal(originalEvent)
	require.NoError(t, err)

	// 反序列化
	var deserializedEvent WebhookEvent
	err = json.Unmarshal(jsonData, &deserializedEvent)
	require.NoError(t, err)

	// 验证数据完整性
	assert.Equal(t, originalEvent.Ref, deserializedEvent.Ref)
	assert.Equal(t, originalEvent.Repository.Name, deserializedEvent.Repository.Name)
	assert.Equal(t, originalEvent.Repository.FullName, deserializedEvent.Repository.FullName)
	assert.Equal(t, originalEvent.Repository.CloneURL, deserializedEvent.Repository.CloneURL)
	assert.Equal(t, originalEvent.HeadCommit.ID, deserializedEvent.HeadCommit.ID)
	assert.Equal(t, originalEvent.HeadCommit.Message, deserializedEvent.HeadCommit.Message)
	assert.Equal(t, originalEvent.HeadCommit.Author.Name, deserializedEvent.HeadCommit.Author.Name)
	assert.Equal(t, originalEvent.HeadCommit.Author.Email, deserializedEvent.HeadCommit.Author.Email)
	assert.Equal(t, originalEvent.Pusher.Name, deserializedEvent.Pusher.Name)
	assert.Equal(t, originalEvent.Pusher.Email, deserializedEvent.Pusher.Email)
}

func TestRepository_GetProjectName(t *testing.T) {
	tests := []struct {
		name     string
		repo     *Repository
		expected string
	}{
		{
			name: "标准仓库名",
			repo: &Repository{
				Name:     "awesome-project",
				FullName: "user/awesome-project",
			},
			expected: "awesome-project",
		},
		{
			name: "空名称使用FullName",
			repo: &Repository{
				Name:     "",
				FullName: "user/project",
			},
			expected: "user/project",
		},
		{
			name: "都为空",
			repo: &Repository{
				Name:     "",
				FullName: "",
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.repo.GetProjectName()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCommit_GetShortID(t *testing.T) {
	tests := []struct {
		name     string
		commit   *Commit
		expected string
	}{
		{
			name: "完整提交ID",
			commit: &Commit{
				ID: "abc123def456ghi789jkl012mno345pqr678stu901",
			},
			expected: "abc123d",
		},
		{
			name: "短提交ID",
			commit: &Commit{
				ID: "abc123",
			},
			expected: "abc123",
		},
		{
			name: "空提交ID",
			commit: &Commit{
				ID: "",
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.commit.GetShortID()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAuthor_GetDisplayName(t *testing.T) {
	tests := []struct {
		name     string
		author   *Author
		expected string
	}{
		{
			name: "有名称和邮箱",
			author: &Author{
				Name:  "张三",
				Email: "zhangsan@example.com",
			},
			expected: "张三 <zhangsan@example.com>",
		},
		{
			name: "只有名称",
			author: &Author{
				Name:  "李四",
				Email: "",
			},
			expected: "李四",
		},
		{
			name: "只有邮箱",
			author: &Author{
				Name:  "",
				Email: "wangwu@example.com",
			},
			expected: "wangwu@example.com",
		},
		{
			name: "都为空",
			author: &Author{
				Name:  "",
				Email: "",
			},
			expected: "未知用户",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.author.GetDisplayName()
			assert.Equal(t, tt.expected, result)
		})
	}
}
