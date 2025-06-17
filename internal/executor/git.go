package executor

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"

	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"
)

// GitExecutor Git操作执行器
type GitExecutor struct {
	config     models.RepositoryConfig
	workingDir string
}

// NewGitExecutor 创建Git执行器
func NewGitExecutor(config models.RepositoryConfig) *GitExecutor {
	return &GitExecutor{
		config:     config,
		workingDir: config.LocalPath,
	}
}

// Execute 执行Git操作
func (e *GitExecutor) Execute(ctx context.Context) error {
	// 检查本地仓库是否存在
	if !e.isRepositoryExists() {
		// 如果配置允许自动创建，则克隆仓库
		if e.config.AutoCreatePath {
			return e.cloneRepository(ctx)
		}
		return errors.ErrGitRepositoryNotFound(e.workingDir)
	}

	// 执行git pull
	return e.pullRepository(ctx)
}

// isRepositoryExists 检查本地仓库是否存在
func (e *GitExecutor) isRepositoryExists() bool {
	gitDir := filepath.Join(e.workingDir, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		return false
	}
	return true
}

// cloneRepository 克隆仓库
func (e *GitExecutor) cloneRepository(ctx context.Context) error {
	// 确保父目录存在
	parentDir := filepath.Dir(e.workingDir)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return errors.ErrGitPullFailed(e.workingDir, err)
	}

	// 构建git clone命令
	var cmd *exec.Cmd
	if e.config.UseSSH {
		cmd = exec.CommandContext(ctx, "git", "clone", e.config.URL, e.workingDir)
	} else {
		cmd = exec.CommandContext(ctx, "git", "clone", e.config.URL, e.workingDir)
	}

	// 设置环境变量
	if e.config.UseSSH && e.config.SSHKeyPath != "" {
		cmd.Env = append(os.Environ(), "GIT_SSH_COMMAND=ssh -i "+e.config.SSHKeyPath+" -o StrictHostKeyChecking=no")
	}

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return errors.ErrGitPullFailed(e.workingDir, formatCommandError("git clone", output, err))
	}

	return nil
}

// pullRepository 拉取仓库更新
func (e *GitExecutor) pullRepository(ctx context.Context) error {
	// 构建git pull命令
	cmd := exec.CommandContext(ctx, "git", "pull", "origin")
	cmd.Dir = e.workingDir

	// 设置环境变量
	if e.config.UseSSH && e.config.SSHKeyPath != "" {
		cmd.Env = append(os.Environ(), "GIT_SSH_COMMAND=ssh -i "+e.config.SSHKeyPath+" -o StrictHostKeyChecking=no")
	}

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return errors.ErrGitPullFailed(e.workingDir, formatCommandError("git pull", output, err))
	}

	return nil
}

// GetWorkingDirectory 获取工作目录
func (e *GitExecutor) GetWorkingDirectory() string {
	return e.workingDir
}

// GetRemoteURL 获取远程仓库URL
func (e *GitExecutor) GetRemoteURL() string {
	return e.config.URL
}

// CheckRepositoryStatus 检查仓库状态
func (e *GitExecutor) CheckRepositoryStatus(ctx context.Context) (string, error) {
	if !e.isRepositoryExists() {
		return "", errors.ErrGitRepositoryNotFound(e.workingDir)
	}

	// 获取当前分支
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = e.workingDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", errors.ErrGitPullFailed(e.workingDir, formatCommandError("git rev-parse", output, err))
	}

	return string(output), nil
}

// GetLatestCommit 获取最新提交信息
func (e *GitExecutor) GetLatestCommit(ctx context.Context) (string, error) {
	if !e.isRepositoryExists() {
		return "", errors.ErrGitRepositoryNotFound(e.workingDir)
	}

	// 获取最新提交Hash
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "HEAD")
	cmd.Dir = e.workingDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", errors.ErrGitPullFailed(e.workingDir, formatCommandError("git rev-parse HEAD", output, err))
	}

	return string(output), nil
}

// ResetToCommit 重置到指定提交
func (e *GitExecutor) ResetToCommit(ctx context.Context, commitHash string) error {
	if !e.isRepositoryExists() {
		return errors.ErrGitRepositoryNotFound(e.workingDir)
	}

	// 执行git reset
	cmd := exec.CommandContext(ctx, "git", "reset", "--hard", commitHash)
	cmd.Dir = e.workingDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return errors.ErrGitPullFailed(e.workingDir, formatCommandError("git reset", output, err))
	}

	return nil
}

// GetName 获取执行器名称
func (e *GitExecutor) GetName() string {
	return "Git Executor"
}
