package webhook

import (
	"git-auto-deploy/internal/webhook/platforms"
	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"
)

// WebhookVerifier webhook验证器接口
type WebhookVerifier interface {
	Verify(payload []byte, signature string, secret string) error
	ParsePayload(payload []byte) (*models.WebhookEvent, error)
}

// VerifierFactory 验证器工厂
type VerifierFactory struct {
	verifiers map[string]WebhookVerifier
}

// NewVerifierFactory 创建验证器工厂
func NewVerifierFactory() *VerifierFactory {
	factory := &VerifierFactory{
		verifiers: make(map[string]WebhookVerifier),
	}

	// 注册各平台的验证器
	factory.verifiers["github"] = platforms.NewGitHubVerifier()
	factory.verifiers["gitlab"] = platforms.NewGitLabVerifier()
	factory.verifiers["bitbucket"] = platforms.NewBitbucketVerifier()

	return factory
}

// GetVerifier 获取指定平台的验证器
func (f *VerifierFactory) GetVerifier(platform string) (WebhookVerifier, error) {
	verifier, exists := f.verifiers[platform]
	if !exists {
		return nil, errors.ErrWebhookPlatformNotSupported(platform)
	}
	return verifier, nil
}

// RegisterVerifier 注册新的验证器
func (f *VerifierFactory) RegisterVerifier(platform string, verifier WebhookVerifier) {
	f.verifiers[platform] = verifier
}

// GetSupportedPlatforms 获取支持的平台列表
func (f *VerifierFactory) GetSupportedPlatforms() []string {
	platforms := make([]string, 0, len(f.verifiers))
	for platform := range f.verifiers {
		platforms = append(platforms, platform)
	}
	return platforms
}
