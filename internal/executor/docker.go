package executor

import (
	"context"
	"os/exec"
	"path/filepath"

	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"
)

// DockerExecutor Docker操作执行器
type DockerExecutor struct {
	buildConfig   models.DockerBuildConfig
	composeConfig models.DockerComposeConfig
	workingDir    string
}

// NewDockerExecutor 创建Docker执行器
func NewDockerExecutor(buildConfig models.DockerBuildConfig, composeConfig models.DockerComposeConfig, workingDir string) *DockerExecutor {
	return &DockerExecutor{
		buildConfig:   buildConfig,
		composeConfig: composeConfig,
		workingDir:    workingDir,
	}
}

// Execute 执行Docker操作
func (e *DockerExecutor) Execute(ctx context.Context) error {
	// 执行Docker构建
	if e.buildConfig.Enabled {
		if err := e.buildImage(ctx); err != nil {
			return err
		}
	}

	// 执行Docker Compose
	if e.composeConfig.Enabled {
		if err := e.deployWithCompose(ctx); err != nil {
			return err
		}
	}

	return nil
}

// buildImage 构建Docker镜像
func (e *DockerExecutor) buildImage(ctx context.Context) error {
	// 构建docker build命令参数
	args := []string{"build"}

	// 添加Dockerfile路径
	if e.buildConfig.Dockerfile != "" {
		args = append(args, "-f", e.buildConfig.Dockerfile)
	}

	// 添加镜像标签
	if e.buildConfig.Tag != "" {
		args = append(args, "-t", e.buildConfig.Tag)
	}

	// 添加构建参数
	for _, buildArg := range e.buildConfig.BuildArgs {
		args = append(args, "--build-arg", buildArg)
	}

	// 添加no-cache选项
	if e.buildConfig.NoCache {
		args = append(args, "--no-cache")
	}

	// 添加构建上下文
	buildContext := e.buildConfig.BuildContext
	if buildContext == "" {
		buildContext = "."
	}

	// 如果构建上下文是相对路径，则与工作目录组合
	if !filepath.IsAbs(buildContext) {
		buildContext = filepath.Join(e.workingDir, buildContext)
	}
	args = append(args, buildContext)

	// 创建命令
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = e.workingDir

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return errors.ErrDockerBuildFailed(e.buildConfig.Tag, formatCommandError("docker build", output, err))
	}

	return nil
}

// deployWithCompose 使用Docker Compose部署
func (e *DockerExecutor) deployWithCompose(ctx context.Context) error {
	// 构建docker-compose命令参数
	args := []string{"compose"}

	// 添加compose文件
	if e.composeConfig.ComposeFile != "" {
		composeFile := e.composeConfig.ComposeFile
		if !filepath.IsAbs(composeFile) {
			composeFile = filepath.Join(e.workingDir, composeFile)
		}
		args = append(args, "-f", composeFile)
	}

	// 添加up参数
	args = append(args, "up", "-d")

	// 添加强制重新创建选项
	if e.composeConfig.ForceRecreate {
		args = append(args, "--force-recreate")
	}

	// 添加额外参数
	args = append(args, e.composeConfig.ExtraArgs...)

	// 添加服务名称（如果指定）
	if e.composeConfig.ServiceName != "" {
		args = append(args, e.composeConfig.ServiceName)
	}

	// 创建命令
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = e.workingDir

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return errors.ErrDockerComposeFailed("up", formatCommandError("docker compose up", output, err))
	}

	return nil
}

// StopServices 停止Docker Compose服务
func (e *DockerExecutor) StopServices(ctx context.Context) error {
	if !e.composeConfig.Enabled {
		return nil
	}

	// 构建docker-compose命令参数
	args := []string{"compose"}

	// 添加compose文件
	if e.composeConfig.ComposeFile != "" {
		composeFile := e.composeConfig.ComposeFile
		if !filepath.IsAbs(composeFile) {
			composeFile = filepath.Join(e.workingDir, composeFile)
		}
		args = append(args, "-f", composeFile)
	}

	// 添加down参数
	args = append(args, "down")

	// 添加服务名称（如果指定）
	if e.composeConfig.ServiceName != "" {
		args = append(args, e.composeConfig.ServiceName)
	}

	// 创建命令
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = e.workingDir

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return errors.ErrDockerComposeFailed("down", formatCommandError("docker compose down", output, err))
	}

	return nil
}

// RestartServices 重启Docker Compose服务
func (e *DockerExecutor) RestartServices(ctx context.Context) error {
	if !e.composeConfig.Enabled {
		return nil
	}

	// 先停止服务
	if err := e.StopServices(ctx); err != nil {
		return err
	}

	// 再启动服务
	return e.deployWithCompose(ctx)
}

// GetImageInfo 获取镜像信息
func (e *DockerExecutor) GetImageInfo(ctx context.Context) (string, error) {
	if !e.buildConfig.Enabled || e.buildConfig.Tag == "" {
		return "", nil
	}

	// 构建docker inspect命令
	cmd := exec.CommandContext(ctx, "docker", "inspect", e.buildConfig.Tag)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", errors.ErrDockerBuildFailed(e.buildConfig.Tag, formatCommandError("docker inspect", output, err))
	}

	return trimOutput(output), nil
}

// GetComposeStatus 获取Compose服务状态
func (e *DockerExecutor) GetComposeStatus(ctx context.Context) (string, error) {
	if !e.composeConfig.Enabled {
		return "", nil
	}

	// 构建docker-compose命令参数
	args := []string{"compose"}

	// 添加compose文件
	if e.composeConfig.ComposeFile != "" {
		composeFile := e.composeConfig.ComposeFile
		if !filepath.IsAbs(composeFile) {
			composeFile = filepath.Join(e.workingDir, composeFile)
		}
		args = append(args, "-f", composeFile)
	}

	// 添加ps参数
	args = append(args, "ps")

	// 创建命令
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = e.workingDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", errors.ErrDockerComposeFailed("ps", formatCommandError("docker compose ps", output, err))
	}

	return trimOutput(output), nil
}

// GetName 获取执行器名称
func (e *DockerExecutor) GetName() string {
	return "Docker Executor"
}
