package platforms

import (
	"encoding/json"
	"strings"

	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"
)

// GitLabVerifier GitLab webhook验证器
type GitLabVerifier struct{}

// NewGitLabVerifier 创建GitLab验证器
func NewGitLabVerifier() *GitLabVerifier {
	return &GitLabVerifier{}
}

// Verify 验证GitLab webhook签名
func (v *GitLabVerifier) Verify(payload []byte, signature string, secret string) error {
	if signature == "" {
		return errors.ErrSignatureMissing("gitlab")
	}

	// GitLab使用简单的token验证
	if signature != secret {
		return errors.ErrSignatureVerificationFailed("gitlab")
	}

	return nil
}

// ParsePayload 解析GitLab webhook payload
func (v *GitLabVerifier) ParsePayload(payload []byte) (*models.WebhookEvent, error) {
	var gitlabPayload GitLabPayload
	if err := json.Unmarshal(payload, &gitlabPayload); err != nil {
		return nil, errors.ErrWebhookPayloadInvalid("GitLab payload解析失败", err)
	}

	// 提取分支名称
	branchName := v.extractBranchName(gitlabPayload.Ref)
	if branchName == "" {
		return nil, errors.ErrWebhookPayloadInvalid("无法提取分支名称", nil)
	}

	// 构建WebhookEvent
	event := &models.WebhookEvent{
		Ref: gitlabPayload.Ref,
		Repository: &models.Repository{
			Name:     gitlabPayload.Project.Name,
			FullName: gitlabPayload.Project.PathWithNamespace,
			CloneURL: gitlabPayload.Project.HTTPSUrl,
			SSHURL:   gitlabPayload.Project.SSHUrl,
		},
		Platform:  "gitlab",
		EventType: "push",
	}

	// 设置提交信息
	if len(gitlabPayload.Commits) > 0 {
		commit := gitlabPayload.Commits[0]
		event.HeadCommit = &models.Commit{
			ID:      commit.ID,
			Message: commit.Message,
			Author: &models.Author{
				Name:  commit.Author.Name,
				Email: commit.Author.Email,
			},
		}
		event.Pusher = &models.Author{
			Name:  commit.Author.Name,
			Email: commit.Author.Email,
		}
	}

	return event, nil
}

// extractBranchName 从ref中提取分支名称
func (v *GitLabVerifier) extractBranchName(ref string) string {
	// GitLab的ref格式: refs/heads/branch-name
	if strings.HasPrefix(ref, "refs/heads/") {
		return strings.TrimPrefix(ref, "refs/heads/")
	}
	return ""
}

// GitLabPayload GitLab webhook payload结构
type GitLabPayload struct {
	Ref     string `json:"ref"`
	Project struct {
		Name              string `json:"name"`
		PathWithNamespace string `json:"path_with_namespace"`
		HTTPSUrl          string `json:"http_url"`
		SSHUrl            string `json:"ssh_url"`
	} `json:"project"`
	Commits []struct {
		ID      string `json:"id"`
		Message string `json:"message"`
		Author  struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`
	} `json:"commits"`
}
