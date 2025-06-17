package executor

import (
	"context"
	"os/exec"
	"time"

	"git-auto-deploy/internal/logger"
	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"
)

// PipelineExecutor 管道执行器，协调整个部署流程
type PipelineExecutor struct {
	config         models.CommandsConfig
	gitExecutor    *GitExecutor
	dockerExecutor *DockerExecutor
	logger         logger.Logger
}

// NewPipelineExecutor 创建管道执行器
func NewPipelineExecutor(config models.Config, log logger.Logger) *PipelineExecutor {
	gitExecutor := NewGitExecutor(config.Repository)
	dockerExecutor := NewDockerExecutor(
		config.Commands.DockerBuild,
		config.Commands.DockerCompose,
		config.Repository.LocalPath,
	)

	return &PipelineExecutor{
		config:         config.Commands,
		gitExecutor:    gitExecutor,
		dockerExecutor: dockerExecutor,
		logger:         log,
	}
}

// ExecuteStep 执行步骤接口
type ExecuteStep interface {
	Execute(ctx context.Context) error
	GetName() string
}

// DeploymentResult 部署结果
type DeploymentResult struct {
	Success      bool          `json:"success"`
	StartTime    time.Time     `json:"start_time"`
	EndTime      time.Time     `json:"end_time"`
	Duration     time.Duration `json:"duration"`
	Steps        []StepResult  `json:"steps"`
	ErrorMessage string        `json:"error_message,omitempty"`
}

// StepResult 步骤结果
type StepResult struct {
	Name      string        `json:"name"`
	Success   bool          `json:"success"`
	StartTime time.Time     `json:"start_time"`
	EndTime   time.Time     `json:"end_time"`
	Duration  time.Duration `json:"duration"`
	Error     string        `json:"error,omitempty"`
}

// Execute 执行整个部署管道
func (p *PipelineExecutor) Execute(ctx context.Context) (*DeploymentResult, error) {
	startTime := time.Now()
	result := &DeploymentResult{
		StartTime: startTime,
		Steps:     make([]StepResult, 0),
	}

	// 创建带超时的上下文
	timeoutCtx, cancel := context.WithTimeout(ctx, p.config.Timeout)
	defer cancel()

	p.logger.Info("开始执行部署管道")

	// 执行Git Pull步骤
	if p.config.GitPull {
		stepResult := p.executeStep(timeoutCtx, "Git Pull", p.gitExecutor)
		result.Steps = append(result.Steps, stepResult)

		if !stepResult.Success {
			result.Success = false
			result.EndTime = time.Now()
			result.Duration = result.EndTime.Sub(result.StartTime)
			result.ErrorMessage = stepResult.Error
			return result, errors.NewCommandError("PIPELINE_FAILED", "Git Pull步骤失败", nil)
		}
	}

	// 执行Docker操作步骤
	if p.config.DockerBuild.Enabled || p.config.DockerCompose.Enabled {
		stepResult := p.executeStep(timeoutCtx, "Docker Operations", p.dockerExecutor)
		result.Steps = append(result.Steps, stepResult)

		if !stepResult.Success {
			result.Success = false
			result.EndTime = time.Now()
			result.Duration = result.EndTime.Sub(result.StartTime)
			result.ErrorMessage = stepResult.Error
			return result, errors.NewCommandError("PIPELINE_FAILED", "Docker操作步骤失败", nil)
		}
	}

	// 执行自定义命令步骤
	for _, customCmd := range p.config.CustomCommands {
		if customCmd.Enabled {
			customExecutor := NewCustomCommandExecutor(customCmd, p.config.WorkingDir)
			stepResult := p.executeStep(timeoutCtx, "Custom: "+customCmd.Name, customExecutor)
			result.Steps = append(result.Steps, stepResult)

			if !stepResult.Success {
				result.Success = false
				result.EndTime = time.Now()
				result.Duration = result.EndTime.Sub(result.StartTime)
				result.ErrorMessage = stepResult.Error
				p.logger.Warnf("自定义命令 '%s' 执行失败，但继续执行后续步骤", customCmd.Name)
				// 注意：自定义命令失败不中断整个流程，只记录警告
			}
		}
	}

	// 完成部署
	result.Success = true
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	p.logger.Infof("部署管道执行完成，耗时: %v", result.Duration)
	return result, nil
}

// executeStep 执行单个步骤
func (p *PipelineExecutor) executeStep(ctx context.Context, stepName string, executor ExecuteStep) StepResult {
	startTime := time.Now()
	stepResult := StepResult{
		Name:      stepName,
		StartTime: startTime,
	}

	p.logger.Infof("开始执行步骤: %s", stepName)

	// 执行步骤
	err := executor.Execute(ctx)

	stepResult.EndTime = time.Now()
	stepResult.Duration = stepResult.EndTime.Sub(stepResult.StartTime)

	if err != nil {
		stepResult.Success = false
		stepResult.Error = err.Error()
		p.logger.Errorf("步骤 '%s' 执行失败: %v", stepName, err)
	} else {
		stepResult.Success = true
		p.logger.Infof("步骤 '%s' 执行成功，耗时: %v", stepName, stepResult.Duration)
	}

	return stepResult
}

// Rollback 回滚部署
func (p *PipelineExecutor) Rollback(ctx context.Context, commitHash string) error {
	p.logger.Infof("开始回滚到提交: %s", commitHash)

	// 停止当前服务
	if err := p.dockerExecutor.StopServices(ctx); err != nil {
		p.logger.Warnf("停止服务失败: %v", err)
	}

	// 重置Git仓库到指定提交
	if err := p.gitExecutor.ResetToCommit(ctx, commitHash); err != nil {
		return errors.NewGitError("ROLLBACK_FAILED", "重置仓库失败", err)
	}

	// 重新构建和部署
	if err := p.dockerExecutor.Execute(ctx); err != nil {
		return errors.NewDockerError("ROLLBACK_FAILED", "重新部署失败", err)
	}

	p.logger.Info("回滚完成")
	return nil
}

// GetStatus 获取当前状态
func (p *PipelineExecutor) GetStatus(ctx context.Context) (map[string]interface{}, error) {
	status := make(map[string]interface{})

	// 获取Git状态
	gitStatus, err := p.gitExecutor.CheckRepositoryStatus(ctx)
	if err != nil {
		status["git_error"] = err.Error()
	} else {
		status["git_branch"] = gitStatus
	}

	// 获取最新提交
	latestCommit, err := p.gitExecutor.GetLatestCommit(ctx)
	if err != nil {
		status["commit_error"] = err.Error()
	} else {
		status["latest_commit"] = latestCommit
	}

	// 获取Docker镜像信息
	if p.config.DockerBuild.Enabled {
		imageInfo, err := p.dockerExecutor.GetImageInfo(ctx)
		if err != nil {
			status["docker_image_error"] = err.Error()
		} else {
			status["docker_image_info"] = imageInfo
		}
	}

	// 获取Compose服务状态
	if p.config.DockerCompose.Enabled {
		composeStatus, err := p.dockerExecutor.GetComposeStatus(ctx)
		if err != nil {
			status["compose_error"] = err.Error()
		} else {
			status["compose_status"] = composeStatus
		}
	}

	return status, nil
}

// ValidateEnvironment 验证运行环境
func (p *PipelineExecutor) ValidateEnvironment(ctx context.Context) error {
	p.logger.Info("开始验证运行环境")

	// 检查Git命令是否可用
	if err := p.checkCommand(ctx, "git", "--version"); err != nil {
		return errors.NewCommandError("ENV_CHECK_FAILED", "Git命令不可用", err)
	}

	// 检查Docker命令是否可用（如果需要）
	if p.config.DockerBuild.Enabled || p.config.DockerCompose.Enabled {
		if err := p.checkCommand(ctx, "docker", "--version"); err != nil {
			return errors.NewCommandError("ENV_CHECK_FAILED", "Docker命令不可用", err)
		}
	}

	p.logger.Info("运行环境验证通过")
	return nil
}

// checkCommand 检查命令是否可用
func (p *PipelineExecutor) checkCommand(ctx context.Context, command string, args ...string) error {
	cmd := exec.CommandContext(ctx, command, args...)
	_, err := cmd.CombinedOutput()
	return err
}
