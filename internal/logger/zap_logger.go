package logger

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gotest/config"
)

var (
	logger       *zap.Logger
	sugarLogger  *zap.SugaredLogger
	requestLogger *zap.Logger
	once         sync.Once
)

// InitLogger 初始化日志系统
func InitLogger() error {
	var err error
	once.Do(func() {
		err = initLogger()
	})
	return err
}

// initLogger 初始化日志配置
func initLogger() error {
	cfg := config.GetConfig().Log

	// 创建日志目录
	if cfg.Output == "file" || cfg.Output == "both" {
		if err := os.MkdirAll(cfg.FilePath, 0755); err != nil {
			return err
		}
	}

	// 设置日志级别
	var level zapcore.Level
	switch cfg.Level {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	case "fatal":
		level = zapcore.FatalLevel
	default:
		level = zapcore.DebugLevel
	}

	// 创建编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:       "timestamp",
		LevelKey:      "level",
		NameKey:       "logger",
		CallerKey:     "caller",
		MessageKey:    "msg",
		StacktraceKey: "stacktrace",
		LineEnding:    zapcore.DefaultLineEnding,
		EncodeLevel:   zapcore.LowercaseLevelEncoder,
		EncodeTime:    zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:  zapcore.ShortCallerEncoder,
	}

	// 创建编码器
	var encoder zapcore.Encoder
	if cfg.Format == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// 创建写入器
	var cores []zapcore.Core

	// 控制台输出
	if cfg.Output == "console" || cfg.Output == "both" {
		consoleWriter := zapcore.Lock(os.Stdout)
		core := zapcore.NewCore(encoder, consoleWriter, level)
		cores = append(cores, core)
	}

	// 文件输出
	if cfg.Output == "file" || cfg.Output == "both" {
		logFile := filepath.Join(cfg.FilePath, cfg.FileName)
		fileWriter := zapcore.AddSync(&lumberjack.Logger{
			Filename:   logFile,
			MaxSize:    cfg.MaxSize,    // MB
			MaxBackups: cfg.MaxBackups, // 保留旧文件数
			MaxAge:     cfg.MaxAge,     // 保留天数
			Compress:   cfg.Compress,   // 是否压缩
		})

		fileCore := zapcore.NewCore(encoder, fileWriter, level)
		cores = append(cores, fileCore)
	}

	// 合并多个 Core
	core := zapcore.NewTee(cores...)

	// 创建 logger
	opts := []zap.Option{
		zap.AddStacktrace(zapcore.ErrorLevel),
	}

	if cfg.ShowLine {
		opts = append(opts, zap.AddCaller())
		opts = append(opts, zap.AddCallerSkip(1))
	}

	logger = zap.New(core, opts...)
	sugarLogger = logger.Sugar()

	// 初始化请求日志器
	if cfg.RequestLog {
		if err := initRequestLogger(cfg); err != nil {
			return err
		}
	}

	return nil
}

// initRequestLogger 初始化请求日志器
func initRequestLogger(cfg config.LogConfig) error {
	logFile := filepath.Join(cfg.FilePath, cfg.RequestLogFile)

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:       "timestamp",
		LevelKey:      "level",
		NameKey:       "logger",
		CallerKey:     "caller",
		MessageKey:    "msg",
		StacktraceKey: "stacktrace",
		LineEnding:    zapcore.DefaultLineEnding,
		EncodeLevel:   zapcore.LowercaseLevelEncoder,
		EncodeTime:    zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:  zapcore.ShortCallerEncoder,
	}

	encoder := zapcore.NewJSONEncoder(encoderConfig)

	writer := zapcore.AddSync(&lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	})

	core := zapcore.NewCore(encoder, writer, zapcore.InfoLevel)
	requestLogger = zap.New(core, zap.AddCaller())

	return nil
}

// ==================== 全局日志函数 ====================

// Debug 调试日志
func Debug(msg string, fields ...zap.Field) {
	logger.Debug(msg, fields...)
}

// Info 信息日志
func Info(msg string, fields ...zap.Field) {
	logger.Info(msg, fields...)
}

// Warn 警告日志
func Warn(msg string, fields ...zap.Field) {
	logger.Warn(msg, fields...)
}

// Error 错误日志
func Error(msg string, fields ...zap.Field) {
	logger.Error(msg, fields...)
}

// Fatal 致命日志
func Fatal(msg string, fields ...zap.Field) {
	logger.Fatal(msg, fields...)
}

// ==================== SugaredLogger 函数 ====================

// Debugf 格式化调试日志
func Debugf(template string, args ...interface{}) {
	sugarLogger.Debugf(template, args...)
}

// Infof 格式化信息日志
func Infof(template string, args ...interface{}) {
	sugarLogger.Infof(template, args...)
}

// Warnf 格式化警告日志
func Warnf(template string, args ...interface{}) {
	sugarLogger.Warnf(template, args...)
}

// Errorf 格式化错误日志
func Errorf(template string, args ...interface{}) {
	sugarLogger.Errorf(template, args...)
}

// Fatalf 格式化致命日志
func Fatalf(template string, args ...interface{}) {
	sugarLogger.Fatalf(template, args...)
}

// ==================== 结构化日志 ====================

// Debugw 带键值对的调试日志
func Debugw(msg string, keysAndValues ...interface{}) {
	sugarLogger.Debugw(msg, keysAndValues...)
}

// Infow 带键值对的信息日志
func Infow(msg string, keysAndValues ...interface{}) {
	sugarLogger.Infow(msg, keysAndValues...)
}

// Warnw 带键值对的警告日志
func Warnw(msg string, keysAndValues ...interface{}) {
	sugarLogger.Warnw(msg, keysAndValues...)
}

// Errorw 带键值对的错误日志
func Errorw(msg string, keysAndValues ...interface{}) {
	sugarLogger.Errorw(msg, keysAndValues...)
}

// ==================== 请求日志 ====================

// RequestLog 记录请求日志
func RequestLog(msg string, fields ...zap.Field) {
	if requestLogger != nil {
		requestLogger.Info(msg, fields...)
	}
}

// ==================== 工具函数 ====================

// GetLogger 获取原始 zap.Logger
func GetLogger() *zap.Logger {
	return logger
}

// GetSugarLogger 获取 SugaredLogger
func GetSugarLogger() *zap.SugaredLogger {
	return sugarLogger
}

// GetRequestLogger 获取请求日志器
func GetRequestLogger() *zap.Logger {
	return requestLogger
}

// Sync 同步日志缓冲区
func Sync() {
	if logger != nil {
		_ = logger.Sync()
	}
}

// WithFields 添加字段到日志
func WithFields(fields ...zap.Field) *zap.Logger {
	return logger.With(fields...)
}

// ==================== 便捷字段函数 ====================

// String 字符串字段
func String(key, value string) zap.Field {
	return zap.String(key, value)
}

// Int 整型字段
func Int(key string, value int) zap.Field {
	return zap.Int(key, value)
}

// Int64 64位整型字段
func Int64(key string, value int64) zap.Field {
	return zap.Int64(key, value)
}

// Bool 布尔字段
func Bool(key string, value bool) zap.Field {
	return zap.Bool(key, value)
}

// Float64 浮点字段
func Float64(key string, value float64) zap.Field {
	return zap.Float64(key, value)
}

// LogError 错误字段（避免与Error函数重名）
func LogError(err error) zap.Field {
	return zap.Error(err)
}

// Any 任意类型字段
func Any(key string, value interface{}) zap.Field {
	return zap.Any(key, value)
}
