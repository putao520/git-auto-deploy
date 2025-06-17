package executor

import (
	"fmt"
	"strings"
)

// formatCommandError 格式化命令执行错误
func formatCommandError(command string, output []byte, err error) error {
	outputStr := strings.TrimSpace(string(output))
	if outputStr != "" {
		return fmt.Errorf("命令 '%s' 执行失败: %v, 输出: %s", command, err, outputStr)
	}
	return fmt.Errorf("命令 '%s' 执行失败: %v", command, err)
}

// trimOutput 清理命令输出
func trimOutput(output []byte) string {
	return strings.TrimSpace(string(output))
}

// buildCommandArgs 构建命令参数
func buildCommandArgs(baseArgs []string, extraArgs []string) []string {
	args := make([]string, 0, len(baseArgs)+len(extraArgs))
	args = append(args, baseArgs...)
	args = append(args, extraArgs...)
	return args
}
