package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"git-auto-deploy/pkg/errors"
	"git-auto-deploy/pkg/models"

	"github.com/spf13/viper"
)

// Manager 配置管理器
type Manager struct {
	config *models.Config
	viper  *viper.Viper
}

// NewManager 创建新的配置管理器
func NewManager() *Manager {
	v := viper.New()
	return &Manager{
		viper: v,
	}
}

// LoadFromFile 从文件加载配置
func (m *Manager) LoadFromFile(configPath string) error {
	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return errors.ErrConfigNotFound(configPath)
	}

	// 获取文件信息
	absPath, err := filepath.Abs(configPath)
	if err != nil {
		return errors.ErrConfigInvalid("无法获取配置文件的绝对路径", err)
	}

	dir := filepath.Dir(absPath)
	fileName := filepath.Base(absPath)
	fileExt := filepath.Ext(fileName)
	fileNameWithoutExt := strings.TrimSuffix(fileName, fileExt)

	// 配置viper
	m.viper.SetConfigName(fileNameWithoutExt)
	m.viper.SetConfigType(strings.TrimPrefix(fileExt, "."))
	m.viper.AddConfigPath(dir)

	// 设置环境变量前缀
	m.viper.SetEnvPrefix("GAD")
	m.viper.AutomaticEnv()
	m.viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 设置默认值
	m.setDefaultValues()

	// 读取配置文件
	if err := m.viper.ReadInConfig(); err != nil {
		return errors.ErrConfigInvalid("读取配置文件失败", err)
	}

	// 解析配置到结构体
	config := &models.Config{}
	if err := m.viper.Unmarshal(config); err != nil {
		return errors.ErrConfigInvalid("解析配置文件失败", err)
	}

	// 验证配置
	if err := m.validateConfig(config); err != nil {
		return err
	}

	m.config = config
	return nil
}

// setDefaultValues 设置默认配置值
func (m *Manager) setDefaultValues() {
	// 服务器默认配置
	m.viper.SetDefault("server.host", "0.0.0.0")
	m.viper.SetDefault("server.port", 8080)
	m.viper.SetDefault("server.read_timeout", "30s")
	m.viper.SetDefault("server.write_timeout", "30s")
	m.viper.SetDefault("server.shutdown_timeout", "10s")
	m.viper.SetDefault("server.enable_graceful_stop", true)

	// Webhook默认配置
	m.viper.SetDefault("webhook.endpoint", "/webhook")
	m.viper.SetDefault("webhook.enable_signature_verify", true)

	// 分支过滤默认配置
	m.viper.SetDefault("branch_filter.type", "exact")
	m.viper.SetDefault("branch_filter.pattern", "main")
	m.viper.SetDefault("branch_filter.enabled", true)

	// 命令执行默认配置
	m.viper.SetDefault("commands.git_pull", true)
	m.viper.SetDefault("commands.timeout", "300s")
	m.viper.SetDefault("commands.docker_build.enabled", false)
	m.viper.SetDefault("commands.docker_build.dockerfile", "Dockerfile")
	m.viper.SetDefault("commands.docker_build.tag", "latest")
	m.viper.SetDefault("commands.docker_build.build_context", ".")
	m.viper.SetDefault("commands.docker_build.no_cache", false)
	m.viper.SetDefault("commands.docker_compose.enabled", false)
	m.viper.SetDefault("commands.docker_compose.compose_file", "docker-compose.yml")
	m.viper.SetDefault("commands.docker_compose.force_recreate", false)

	// 仓库默认配置
	m.viper.SetDefault("repository.use_ssh", false)
	m.viper.SetDefault("repository.auto_create_path", true)

	// 日志默认配置
	m.viper.SetDefault("logging.level", "info")
	m.viper.SetDefault("logging.format", "text")
	m.viper.SetDefault("logging.output", "stdout")
}

// validateConfig 验证配置
func (m *Manager) validateConfig(config *models.Config) error {
	// 验证服务器配置
	if config.Server.Port <= 0 || config.Server.Port > 65535 {
		return errors.ErrConfigInvalid("端口号必须在1-65535范围内", nil)
	}

	// 验证仓库配置
	if config.Repository.URL == "" {
		return errors.ErrConfigInvalid("仓库URL不能为空", nil)
	}

	if config.Repository.LocalPath == "" {
		return errors.ErrConfigInvalid("本地仓库路径不能为空", nil)
	}

	if config.Repository.Platform == "" {
		return errors.ErrConfigInvalid("Git平台不能为空", nil)
	}

	// 验证平台支持
	supportedPlatforms := []string{"github", "gitlab", "bitbucket"}
	platformSupported := false
	for _, platform := range supportedPlatforms {
		if strings.ToLower(config.Repository.Platform) == platform {
			platformSupported = true
			break
		}
	}
	if !platformSupported {
		return errors.ErrConfigInvalid(fmt.Sprintf("不支持的平台: %s，支持的平台: %v",
			config.Repository.Platform, supportedPlatforms), nil)
	}

	// 验证webhook配置
	if config.Webhook.EnableSignatureVerify && config.Webhook.Secret == "" {
		return errors.ErrConfigInvalid("启用签名验证时，webhook secret不能为空", nil)
	}

	// 验证分支过滤配置
	if config.BranchFilter.Enabled {
		validTypes := []string{"exact", "prefix", "suffix", "regex"}
		typeValid := false
		for _, validType := range validTypes {
			if config.BranchFilter.Type == validType {
				typeValid = true
				break
			}
		}
		if !typeValid {
			return errors.ErrConfigInvalid(fmt.Sprintf("无效的分支过滤类型: %s，支持的类型: %v",
				config.BranchFilter.Type, validTypes), nil)
		}

		if config.BranchFilter.Pattern == "" {
			return errors.ErrConfigInvalid("分支过滤模式不能为空", nil)
		}
	}

	// 验证日志配置
	validLogLevels := []string{"debug", "info", "warn", "warning", "error", "fatal"}
	logLevelValid := false
	for _, level := range validLogLevels {
		if config.Logging.Level == level {
			logLevelValid = true
			break
		}
	}
	if !logLevelValid {
		return errors.ErrConfigInvalid(fmt.Sprintf("无效的日志级别: %s，支持的级别: %v",
			config.Logging.Level, validLogLevels), nil)
	}

	// 验证超时配置
	if config.Server.ReadTimeout <= 0 {
		config.Server.ReadTimeout = 30 * time.Second
	}
	if config.Server.WriteTimeout <= 0 {
		config.Server.WriteTimeout = 30 * time.Second
	}
	if config.Server.ShutdownTimeout <= 0 {
		config.Server.ShutdownTimeout = 10 * time.Second
	}
	if config.Commands.Timeout <= 0 {
		config.Commands.Timeout = 300 * time.Second
	}

	return nil
}

// GetConfig 获取配置
func (m *Manager) GetConfig() *models.Config {
	return m.config
}

// GetString 获取字符串配置值
func (m *Manager) GetString(key string) string {
	return m.viper.GetString(key)
}

// GetInt 获取整数配置值
func (m *Manager) GetInt(key string) int {
	return m.viper.GetInt(key)
}

// GetBool 获取布尔配置值
func (m *Manager) GetBool(key string) bool {
	return m.viper.GetBool(key)
}

// GetDuration 获取时间间隔配置值
func (m *Manager) GetDuration(key string) time.Duration {
	return m.viper.GetDuration(key)
}

// WatchConfig 监听配置文件变化
func (m *Manager) WatchConfig(callback func()) {
	// 暂时不实现配置文件监听功能
	// 需要时可以通过fsnotify包实现
	// m.viper.WatchConfig()
	// m.viper.OnConfigChange(func(e fsnotify.Event) {
	//     if callback != nil {
	//         callback()
	//     }
	// })
}

// ReloadConfig 重新加载配置
func (m *Manager) ReloadConfig() error {
	if err := m.viper.ReadInConfig(); err != nil {
		return errors.ErrConfigInvalid("重新加载配置文件失败", err)
	}

	config := &models.Config{}
	if err := m.viper.Unmarshal(config); err != nil {
		return errors.ErrConfigInvalid("重新解析配置文件失败", err)
	}

	if err := m.validateConfig(config); err != nil {
		return err
	}

	m.config = config
	return nil
}
