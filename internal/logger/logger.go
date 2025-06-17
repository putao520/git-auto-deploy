package logger

import (
	"io"
	"os"
	"path/filepath"

	"git-auto-deploy/pkg/models"

	"github.com/sirupsen/logrus"
)

// Logger 日志记录器接口
type Logger interface {
	Debug(args ...interface{})
	Info(args ...interface{})
	Warn(args ...interface{})
	Error(args ...interface{})
	Fatal(args ...interface{})

	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})

	WithField(key string, value interface{}) Logger
	WithFields(fields map[string]interface{}) Logger
}

// AppLogger 应用日志记录器
type AppLogger struct {
	logger *logrus.Logger
	entry  *logrus.Entry
}

// NewLogger 创建新的日志记录器
func NewLogger(config models.LoggingConfig) (Logger, error) {
	logger := logrus.New()

	// 设置日志级别
	level, err := parseLogLevel(config.Level)
	if err != nil {
		return nil, err
	}
	logger.SetLevel(level)

	// 设置日志格式
	if err := setLogFormatter(logger, config.Format); err != nil {
		return nil, err
	}

	// 设置输出目标
	if err := setLogOutput(logger, config); err != nil {
		return nil, err
	}

	return &AppLogger{
		logger: logger,
		entry:  logrus.NewEntry(logger),
	}, nil
}

// parseLogLevel 解析日志级别
func parseLogLevel(level string) (logrus.Level, error) {
	switch level {
	case "debug":
		return logrus.DebugLevel, nil
	case "info":
		return logrus.InfoLevel, nil
	case "warn", "warning":
		return logrus.WarnLevel, nil
	case "error":
		return logrus.ErrorLevel, nil
	case "fatal":
		return logrus.FatalLevel, nil
	default:
		return logrus.InfoLevel, nil
	}
}

// setLogFormatter 设置日志格式化器
func setLogFormatter(logger *logrus.Logger, format string) error {
	switch format {
	case "json":
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	case "text":
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			ForceColors:     true,
		})
	default:
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			ForceColors:     true,
		})
	}
	return nil
}

// setLogOutput 设置日志输出目标
func setLogOutput(logger *logrus.Logger, config models.LoggingConfig) error {
	switch config.Output {
	case "stdout":
		logger.SetOutput(os.Stdout)
	case "stderr":
		logger.SetOutput(os.Stderr)
	case "file":
		if config.File == "" {
			logger.SetOutput(os.Stdout)
			break
		}

		// 确保日志目录存在
		logDir := filepath.Dir(config.File)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return err
		}

		// 打开日志文件
		file, err := os.OpenFile(config.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return err
		}

		// 同时输出到文件和控制台
		multiWriter := io.MultiWriter(os.Stdout, file)
		logger.SetOutput(multiWriter)
	default:
		logger.SetOutput(os.Stdout)
	}
	return nil
}

// Debug 记录调试级别日志
func (l *AppLogger) Debug(args ...interface{}) {
	l.entry.Debug(args...)
}

// Info 记录信息级别日志
func (l *AppLogger) Info(args ...interface{}) {
	l.entry.Info(args...)
}

// Warn 记录警告级别日志
func (l *AppLogger) Warn(args ...interface{}) {
	l.entry.Warn(args...)
}

// Error 记录错误级别日志
func (l *AppLogger) Error(args ...interface{}) {
	l.entry.Error(args...)
}

// Fatal 记录致命错误级别日志
func (l *AppLogger) Fatal(args ...interface{}) {
	l.entry.Fatal(args...)
}

// Debugf 格式化记录调试级别日志
func (l *AppLogger) Debugf(format string, args ...interface{}) {
	l.entry.Debugf(format, args...)
}

// Infof 格式化记录信息级别日志
func (l *AppLogger) Infof(format string, args ...interface{}) {
	l.entry.Infof(format, args...)
}

// Warnf 格式化记录警告级别日志
func (l *AppLogger) Warnf(format string, args ...interface{}) {
	l.entry.Warnf(format, args...)
}

// Errorf 格式化记录错误级别日志
func (l *AppLogger) Errorf(format string, args ...interface{}) {
	l.entry.Errorf(format, args...)
}

// Fatalf 格式化记录致命错误级别日志
func (l *AppLogger) Fatalf(format string, args ...interface{}) {
	l.entry.Fatalf(format, args...)
}

// WithField 添加单个字段
func (l *AppLogger) WithField(key string, value interface{}) Logger {
	return &AppLogger{
		logger: l.logger,
		entry:  l.entry.WithField(key, value),
	}
}

// WithFields 添加多个字段
func (l *AppLogger) WithFields(fields map[string]interface{}) Logger {
	return &AppLogger{
		logger: l.logger,
		entry:  l.entry.WithFields(logrus.Fields(fields)),
	}
}

// DefaultLogger 默认日志记录器
var DefaultLogger Logger

// InitDefaultLogger 初始化默认日志记录器
func InitDefaultLogger(config models.LoggingConfig) error {
	logger, err := NewLogger(config)
	if err != nil {
		return err
	}
	DefaultLogger = logger
	return nil
}

// 便捷函数，使用默认日志记录器
func Debug(args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Debug(args...)
	}
}

func Info(args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Info(args...)
	}
}

func Warn(args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Warn(args...)
	}
}

func Error(args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Error(args...)
	}
}

func Fatal(args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Fatal(args...)
	}
}

func Debugf(format string, args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Debugf(format, args...)
	}
}

func Infof(format string, args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Infof(format, args...)
	}
}

func Warnf(format string, args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Warnf(format, args...)
	}
}

func Errorf(format string, args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Errorf(format, args...)
	}
}

func Fatalf(format string, args ...interface{}) {
	if DefaultLogger != nil {
		DefaultLogger.Fatalf(format, args...)
	}
}
