package platforms

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"
)

// BitbucketVerifier Bitbucket webhook验证器
type BitbucketVerifier struct{}

// NewBitbucketVerifier 创建Bitbucket验证器
func NewBitbucketVerifier() *BitbucketVerifier {
	return &BitbucketVerifier{}
}

// Verify 验证Bitbucket webhook签名
func (v *BitbucketVerifier) Verify(payload []byte, signature string, secret string) error {
	if signature == "" {
		return errors.ErrSignatureMissing("bitbucket")
	}

	// 计算HMAC-SHA256
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	calculatedSignature := hex.EncodeToString(mac.Sum(nil))

	// 比较签名
	if !hmac.Equal([]byte(signature), []byte(calculatedSignature)) {
		return errors.ErrSignatureVerificationFailed("bitbucket")
	}

	return nil
}

// ParsePayload 解析Bitbucket webhook payload
func (v *BitbucketVerifier) ParsePayload(payload []byte) (*models.WebhookEvent, error) {
	var bitbucketPayload BitbucketPayload
	if err := json.Unmarshal(payload, &bitbucketPayload); err != nil {
		return nil, errors.ErrWebhookPayloadInvalid("Bitbucket payload解析失败", err)
	}

	// 提取分支名称
	branchName := ""
	if len(bitbucketPayload.Push.Changes) > 0 {
		change := bitbucketPayload.Push.Changes[0]
		branchName = v.extractBranchName(change.New.Name)
	}

	if branchName == "" {
		return nil, errors.ErrWebhookPayloadInvalid("无法提取分支名称", nil)
	}

	// 构建WebhookEvent
	event := &models.WebhookEvent{
		Ref: "refs/heads/" + branchName,
		Repository: &models.Repository{
			Name:     bitbucketPayload.Repository.Name,
			FullName: bitbucketPayload.Repository.FullName,
			CloneURL: v.getCloneURL(bitbucketPayload.Repository.Links),
			SSHURL:   v.getSSHURL(bitbucketPayload.Repository.Links),
		},
		Platform:  "bitbucket",
		EventType: "push",
	}

	// 设置提交信息
	if len(bitbucketPayload.Push.Changes) > 0 &&
		len(bitbucketPayload.Push.Changes[0].Commits) > 0 {
		commit := bitbucketPayload.Push.Changes[0].Commits[0]
		event.HeadCommit = &models.Commit{
			ID:      commit.Hash,
			Message: commit.Message,
			Author: &models.Author{
				Name:  commit.Author.User.DisplayName,
				Email: "", // Bitbucket不直接提供邮箱
			},
		}
		event.Pusher = &models.Author{
			Name:  commit.Author.User.DisplayName,
			Email: "",
		}
	}

	return event, nil
}

// extractBranchName 从ref中提取分支名称
func (v *BitbucketVerifier) extractBranchName(name string) string {
	return name
}

// getCloneURL 获取HTTPS克隆URL
func (v *BitbucketVerifier) getCloneURL(links map[string]interface{}) string {
	if clone, ok := links["clone"].([]interface{}); ok && len(clone) > 0 {
		for _, link := range clone {
			if linkMap, ok := link.(map[string]interface{}); ok {
				if name, ok := linkMap["name"].(string); ok && name == "https" {
					if href, ok := linkMap["href"].(string); ok {
						return href
					}
				}
			}
		}
	}
	return ""
}

// getSSHURL 获取SSH克隆URL
func (v *BitbucketVerifier) getSSHURL(links map[string]interface{}) string {
	if clone, ok := links["clone"].([]interface{}); ok && len(clone) > 0 {
		for _, link := range clone {
			if linkMap, ok := link.(map[string]interface{}); ok {
				if name, ok := linkMap["name"].(string); ok && name == "ssh" {
					if href, ok := linkMap["href"].(string); ok {
						return href
					}
				}
			}
		}
	}
	return ""
}

// BitbucketPayload Bitbucket webhook payload结构
type BitbucketPayload struct {
	Repository struct {
		Name     string                 `json:"name"`
		FullName string                 `json:"full_name"`
		Links    map[string]interface{} `json:"links"`
	} `json:"repository"`
	Push struct {
		Changes []struct {
			New struct {
				Name string `json:"name"`
			} `json:"new"`
			Commits []struct {
				Hash    string `json:"hash"`
				Message string `json:"message"`
				Author  struct {
					User struct {
						DisplayName string `json:"display_name"`
					} `json:"user"`
				} `json:"author"`
			} `json:"commits"`
		} `json:"changes"`
	} `json:"push"`
}
