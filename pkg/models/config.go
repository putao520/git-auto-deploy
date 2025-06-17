package models

import "time"

// Config 表示应用程序配置
type Config struct {
	Server       ServerConfig       `json:"server" mapstructure:"server"`
	Repository   RepositoryConfig   `json:"repository" mapstructure:"repository"`
	Webhook      WebhookConfig      `json:"webhook" mapstructure:"webhook"`
	BranchFilter BranchFilterConfig `json:"branch_filter" mapstructure:"branch_filter"`
	Commands     CommandsConfig     `json:"commands" mapstructure:"commands"`
	Logging      LoggingConfig      `json:"logging" mapstructure:"logging"`
}

// ServerConfig 表示服务器配置
type ServerConfig struct {
	Host               string        `json:"host" mapstructure:"host"`
	Port               int           `json:"port" mapstructure:"port"`
	ReadTimeout        time.Duration `json:"read_timeout" mapstructure:"read_timeout"`
	WriteTimeout       time.Duration `json:"write_timeout" mapstructure:"write_timeout"`
	ShutdownTimeout    time.Duration `json:"shutdown_timeout" mapstructure:"shutdown_timeout"`
	EnableGracefulStop bool          `json:"enable_graceful_stop" mapstructure:"enable_graceful_stop"`
}

// RepositoryConfig 表示仓库配置
type RepositoryConfig struct {
	URL            string `json:"url" mapstructure:"url"`
	LocalPath      string `json:"local_path" mapstructure:"local_path"`
	Platform       string `json:"platform" mapstructure:"platform"`
	SSHKeyPath     string `json:"ssh_key_path" mapstructure:"ssh_key_path"`
	UseSSH         bool   `json:"use_ssh" mapstructure:"use_ssh"`
	AutoCreatePath bool   `json:"auto_create_path" mapstructure:"auto_create_path"`
}

// WebhookConfig 表示webhook配置
type WebhookConfig struct {
	Secret                string `json:"secret" mapstructure:"secret"`
	Endpoint              string `json:"endpoint" mapstructure:"endpoint"`
	EnableSignatureVerify bool   `json:"enable_signature_verify" mapstructure:"enable_signature_verify"`
}

// BranchFilterConfig 表示分支过滤配置
type BranchFilterConfig struct {
	Type    string `json:"type" mapstructure:"type"`       // exact, prefix, suffix, regex
	Pattern string `json:"pattern" mapstructure:"pattern"` // 匹配模式
	Enabled bool   `json:"enabled" mapstructure:"enabled"` // 是否启用过滤
}

// CommandsConfig 表示命令执行配置
type CommandsConfig struct {
	GitPull        bool                `json:"git_pull" mapstructure:"git_pull"`
	DockerBuild    DockerBuildConfig   `json:"docker_build" mapstructure:"docker_build"`
	DockerCompose  DockerComposeConfig `json:"docker_compose" mapstructure:"docker_compose"`
	CustomCommands []CustomCommand     `json:"custom_commands" mapstructure:"custom_commands"`
	WorkingDir     string              `json:"working_dir" mapstructure:"working_dir"`
	Timeout        time.Duration       `json:"timeout" mapstructure:"timeout"`
}

// DockerBuildConfig 表示Docker构建配置
type DockerBuildConfig struct {
	Enabled      bool     `json:"enabled" mapstructure:"enabled"`
	Dockerfile   string   `json:"dockerfile" mapstructure:"dockerfile"`
	Tag          string   `json:"tag" mapstructure:"tag"`
	BuildArgs    []string `json:"build_args" mapstructure:"build_args"`
	BuildContext string   `json:"build_context" mapstructure:"build_context"`
	NoCache      bool     `json:"no_cache" mapstructure:"no_cache"`
}

// DockerComposeConfig 表示Docker Compose配置
type DockerComposeConfig struct {
	Enabled       bool     `json:"enabled" mapstructure:"enabled"`
	ComposeFile   string   `json:"compose_file" mapstructure:"compose_file"`
	ServiceName   string   `json:"service_name" mapstructure:"service_name"`
	ExtraArgs     []string `json:"extra_args" mapstructure:"extra_args"`
	ForceRecreate bool     `json:"force_recreate" mapstructure:"force_recreate"`
}

// CustomCommand 表示自定义命令
type CustomCommand struct {
	Name        string   `json:"name" mapstructure:"name"`
	Command     string   `json:"command" mapstructure:"command"`
	Args        []string `json:"args" mapstructure:"args"`
	WorkingDir  string   `json:"working_dir" mapstructure:"working_dir"`
	Environment []string `json:"environment" mapstructure:"environment"`
	Enabled     bool     `json:"enabled" mapstructure:"enabled"`
}

// LoggingConfig 表示日志配置
type LoggingConfig struct {
	Level  string `json:"level" mapstructure:"level"`   // debug, info, warn, error
	Format string `json:"format" mapstructure:"format"` // text, json
	Output string `json:"output" mapstructure:"output"` // stdout, stderr, file
	File   string `json:"file" mapstructure:"file"`     // 日志文件路径（当output为file时）
}
