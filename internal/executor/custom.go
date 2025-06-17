package executor

import (
	"context"
	"os/exec"
	"path/filepath"

	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"
)

// CustomCommandExecutor 自定义命令执行器
type CustomCommandExecutor struct {
	command    models.CustomCommand
	workingDir string
}

// NewCustomCommandExecutor 创建自定义命令执行器
func NewCustomCommandExecutor(command models.CustomCommand, defaultWorkingDir string) *CustomCommandExecutor {
	workingDir := defaultWorkingDir
	if command.WorkingDir != "" {
		if filepath.IsAbs(command.WorkingDir) {
			workingDir = command.WorkingDir
		} else {
			workingDir = filepath.Join(defaultWorkingDir, command.WorkingDir)
		}
	}

	return &CustomCommandExecutor{
		command:    command,
		workingDir: workingDir,
	}
}

// Execute 执行自定义命令
func (e *CustomCommandExecutor) Execute(ctx context.Context) error {
	// 创建命令
	cmd := exec.CommandContext(ctx, e.command.Command, e.command.Args...)
	cmd.Dir = e.workingDir

	// 设置环境变量
	if len(e.command.Environment) > 0 {
		cmd.Env = append(cmd.Env, e.command.Environment...)
	}

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		commandStr := e.command.Command
		if len(e.command.Args) > 0 {
			commandStr += " " + e.command.Args[0]
		}
		return errors.ErrCommandExecutionFailed(commandStr, formatCommandError(commandStr, output, err))
	}

	return nil
}

// GetName 获取执行器名称
func (e *CustomCommandExecutor) GetName() string {
	return e.command.Name
}
