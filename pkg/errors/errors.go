package errors

import (
	"fmt"
)

// 定义错误类型常量
const (
	ErrTypeConfig          = "CONFIG_ERROR"
	ErrTypeWebhook         = "WEBHOOK_ERROR"
	ErrTypeSignature       = "SIGNATURE_ERROR"
	ErrTypeBranchFilter    = "BRANCH_FILTER_ERROR"
	ErrTypeGitOperation    = "GIT_OPERATION_ERROR"
	ErrTypeDockerOperation = "DOCKER_OPERATION_ERROR"
	ErrTypeCommand         = "COMMAND_ERROR"
	ErrTypeInternal        = "INTERNAL_ERROR"
)

// AutoDeployError 自定义错误类型
type AutoDeployError struct {
	Type     string `json:"type"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Original error  `json:"original,omitempty"`
}

// Error 实现error接口
func (e *AutoDeployError) Error() string {
	if e.Original != nil {
		return fmt.Sprintf("[%s:%s] %s: %v", e.Type, e.Code, e.Message, e.Original)
	}
	return fmt.Sprintf("[%s:%s] %s", e.Type, e.Code, e.Message)
}

// Unwrap 支持errors.Unwrap
func (e *AutoDeployError) Unwrap() error {
	return e.Original
}

// NewError 创建新的自定义错误
func NewError(errType, code, message string, original error) *AutoDeployError {
	return &AutoDeployError{
		Type:     errType,
		Code:     code,
		Message:  message,
		Original: original,
	}
}

// 配置相关错误
func NewConfigError(code, message string, original error) *AutoDeployError {
	return NewError(ErrTypeConfig, code, message, original)
}

func ErrConfigNotFound(path string) *AutoDeployError {
	return NewConfigError("CONFIG_NOT_FOUND", fmt.Sprintf("配置文件未找到: %s", path), nil)
}

func ErrConfigInvalid(message string, original error) *AutoDeployError {
	return NewConfigError("CONFIG_INVALID", fmt.Sprintf("配置无效: %s", message), original)
}

// Webhook相关错误
func NewWebhookError(code, message string, original error) *AutoDeployError {
	return NewError(ErrTypeWebhook, code, message, original)
}

func ErrWebhookPlatformNotSupported(platform string) *AutoDeployError {
	return NewWebhookError("PLATFORM_NOT_SUPPORTED", fmt.Sprintf("不支持的平台: %s", platform), nil)
}

func ErrWebhookPayloadInvalid(message string, original error) *AutoDeployError {
	return NewWebhookError("PAYLOAD_INVALID", fmt.Sprintf("webhook payload无效: %s", message), original)
}

// 签名验证相关错误
func NewSignatureError(code, message string, original error) *AutoDeployError {
	return NewError(ErrTypeSignature, code, message, original)
}

func ErrSignatureVerificationFailed(platform string) *AutoDeployError {
	return NewSignatureError("VERIFICATION_FAILED", fmt.Sprintf("签名验证失败: %s", platform), nil)
}

func ErrSignatureMissing(platform string) *AutoDeployError {
	return NewSignatureError("SIGNATURE_MISSING", fmt.Sprintf("缺少签名: %s", platform), nil)
}

// 分支过滤相关错误
func NewBranchFilterError(code, message string, original error) *AutoDeployError {
	return NewError(ErrTypeBranchFilter, code, message, original)
}

func ErrBranchFilterNotMatched(branchName, pattern string) *AutoDeployError {
	return NewBranchFilterError("BRANCH_NOT_MATCHED", fmt.Sprintf("分支不匹配: %s (规则: %s)", branchName, pattern), nil)
}

func ErrBranchFilterInvalidPattern(pattern string, original error) *AutoDeployError {
	return NewBranchFilterError("INVALID_PATTERN", fmt.Sprintf("无效的分支匹配规则: %s", pattern), original)
}

// Git操作相关错误
func NewGitError(code, message string, original error) *AutoDeployError {
	return NewError(ErrTypeGitOperation, code, message, original)
}

func ErrGitPullFailed(repoPath string, original error) *AutoDeployError {
	return NewGitError("PULL_FAILED", fmt.Sprintf("Git pull失败: %s", repoPath), original)
}

func ErrGitRepositoryNotFound(repoPath string) *AutoDeployError {
	return NewGitError("REPOSITORY_NOT_FOUND", fmt.Sprintf("Git仓库未找到: %s", repoPath), nil)
}

// Docker操作相关错误
func NewDockerError(code, message string, original error) *AutoDeployError {
	return NewError(ErrTypeDockerOperation, code, message, original)
}

func ErrDockerBuildFailed(tag string, original error) *AutoDeployError {
	return NewDockerError("BUILD_FAILED", fmt.Sprintf("Docker构建失败: %s", tag), original)
}

func ErrDockerComposeFailed(action string, original error) *AutoDeployError {
	return NewDockerError("COMPOSE_FAILED", fmt.Sprintf("Docker Compose %s失败", action), original)
}

// 命令执行相关错误
func NewCommandError(code, message string, original error) *AutoDeployError {
	return NewError(ErrTypeCommand, code, message, original)
}

func ErrCommandExecutionFailed(command string, original error) *AutoDeployError {
	return NewCommandError("EXECUTION_FAILED", fmt.Sprintf("命令执行失败: %s", command), original)
}

func ErrCommandTimeout(command string, timeout string) *AutoDeployError {
	return NewCommandError("TIMEOUT", fmt.Sprintf("命令执行超时: %s (超时时间: %s)", command, timeout), nil)
}

// 内部错误
func NewInternalError(code, message string, original error) *AutoDeployError {
	return NewError(ErrTypeInternal, code, message, original)
}

func ErrInternalServerError(message string, original error) *AutoDeployError {
	return NewInternalError("SERVER_ERROR", fmt.Sprintf("内部服务器错误: %s", message), original)
}
