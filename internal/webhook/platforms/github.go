package platforms

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"
)

// GitHubVerifier GitHub webhook验证器
type GitHubVerifier struct{}

// NewGitHubVerifier 创建GitHub验证器
func NewGitHubVerifier() *GitHubVerifier {
	return &GitHubVerifier{}
}

// Verify 验证GitHub webhook签名
func (v *GitHubVerifier) Verify(payload []byte, signature string, secret string) error {
	if signature == "" {
		return errors.ErrSignatureMissing("github")
	}

	// GitHub使用sha256=前缀
	if !strings.HasPrefix(signature, "sha256=") {
		return errors.ErrSignatureVerificationFailed("github")
	}

	// 移除sha256=前缀
	expectedSignature := strings.TrimPrefix(signature, "sha256=")

	// 计算HMAC-SHA256
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	calculatedSignature := hex.EncodeToString(mac.Sum(nil))

	// 比较签名
	if !hmac.Equal([]byte(expectedSignature), []byte(calculatedSignature)) {
		return errors.ErrSignatureVerificationFailed("github")
	}

	return nil
}

// ParsePayload 解析GitHub webhook payload
func (v *GitHubVerifier) ParsePayload(payload []byte) (*models.WebhookEvent, error) {
	var githubPayload GitHubPayload
	if err := json.Unmarshal(payload, &githubPayload); err != nil {
		return nil, errors.ErrWebhookPayloadInvalid("GitHub payload解析失败", err)
	}

	// 提取分支名称
	branchName := v.extractBranchName(githubPayload.Ref)
	if branchName == "" {
		return nil, errors.ErrWebhookPayloadInvalid("无法提取分支名称", nil)
	}

	// 构建WebhookEvent
	event := &models.WebhookEvent{
		Ref: githubPayload.Ref,
		Repository: &models.Repository{
			Name:     githubPayload.Repository.Name,
			FullName: githubPayload.Repository.FullName,
			CloneURL: githubPayload.Repository.CloneURL,
			SSHURL:   githubPayload.Repository.SSHURL,
		},
		HeadCommit: &models.Commit{
			ID:      githubPayload.HeadCommit.ID,
			Message: githubPayload.HeadCommit.Message,
			Author: &models.Author{
				Name:  githubPayload.HeadCommit.Author.Name,
				Email: githubPayload.HeadCommit.Author.Email,
			},
		},
		Pusher: &models.Author{
			Name:  githubPayload.HeadCommit.Author.Name,
			Email: githubPayload.HeadCommit.Author.Email,
		},
		Platform:  "github",
		EventType: "push",
	}

	return event, nil
}

// extractBranchName 从ref中提取分支名称
func (v *GitHubVerifier) extractBranchName(ref string) string {
	// GitHub的ref格式: refs/heads/branch-name
	if strings.HasPrefix(ref, "refs/heads/") {
		return strings.TrimPrefix(ref, "refs/heads/")
	}
	return ""
}

// GitHubPayload GitHub webhook payload结构
type GitHubPayload struct {
	Ref        string `json:"ref"`
	Repository struct {
		Name     string `json:"name"`
		FullName string `json:"full_name"`
		CloneURL string `json:"clone_url"`
		SSHURL   string `json:"ssh_url"`
	} `json:"repository"`
	HeadCommit struct {
		ID      string `json:"id"`
		Message string `json:"message"`
		Author  struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`
	} `json:"head_commit"`
}
