package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Log      LogConfig      `mapstructure:"log"`
	App      AppConfig      `mapstructure:"app"`
}

type ServerConfig struct {
	Port     string `mapstructure:"port"`
	Mode     string `mapstructure:"mode"`
	BasePath string `mapstructure:"base_path"`
}

type DatabaseConfig struct {
	Type     string `mapstructure:"type"`
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	Charset  string `mapstructure:"charset"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
	Secret  string `mapstructure:"secret"`
	Expires int    `mapstructure:"expires"`
}

type LogConfig struct {
	Level          string `mapstructure:"level"`
	Format         string `mapstructure:"format"`
	Output         string `mapstructure:"output"`
	FilePath       string `mapstructure:"file_path"`
	FileName       string `mapstructure:"file_name"`
	MaxSize        int    `mapstructure:"max_size"`
	MaxBackups     int    `mapstructure:"max_backups"`
	MaxAge         int    `mapstructure:"max_age"`
	Compress       bool   `mapstructure:"compress"`
	ShowLine       bool   `mapstructure:"show_line"`
	RequestLog     bool   `mapstructure:"request_log"`
	RequestLogFile string `mapstructure:"request_log_file"`
}

type AppConfig struct {
	Local string `mapstructure:"local"`
	Debug bool   `mapstructure:"debug"`
}

var C *Config

func InitConfig() error {
	viper.SetConfigName("app")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")

	// 设置默认值
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("server.base_path", "/api/v1")
	viper.SetDefault("database.type", "mysql")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "3306")
	viper.SetDefault("database.charset", "utf8mb4")
	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("jwt.expires", 7200)
	viper.SetDefault("app.local", "en")
	viper.SetDefault("app.debug", false)

	if err := viper.ReadInConfig(); err != nil {
		fmt.Println("配置文件读取失败:", err)
	}

	C = &Config{}
	if err := viper.Unmarshal(C); err != nil {
		return fmt.Errorf("解析配置文件失败: %v", err)
	}

	return nil
}

func GetConfig() *Config {
	if C == nil {
		InitConfig()
	}
	return C
}

func LoadAllYamlConfigs(configDir string) error {
	// 设置基础配置
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configDir)
	viper.AddConfigPath(".") // 当前目录作为备用

	// 读取目录下所有文件
	files, err := os.ReadDir(configDir)
	if err != nil {
		return fmt.Errorf("读取配置目录失败: %w", err)
	}

	loadedCount := 0

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		filename := file.Name()
		// 只处理 .yaml 和 .yml 文件
		if !(strings.HasSuffix(filename, ".yaml") || strings.HasSuffix(filename, ".yml")) {
			continue
		}

		// 设置当前要读取的文件名（不带后缀）
		configName := strings.TrimSuffix(filename, filepath.Ext(filename))
		viper.SetConfigName(configName)

		// 合并配置（重要！使用 MergeInConfig 而不是 ReadInConfig）
		if err := viper.MergeInConfig(); err != nil {
			fmt.Printf("⚠️ 加载配置文件 %s 失败: %v\n", filename, err)
			continue
		}

		loadedCount++
		fmt.Printf("✅ 已加载配置: %s\n", filename)
	}

	if loadedCount == 0 {
		fmt.Println("⚠️ 警告：目录下没有找到任何 .yaml/.yml 配置文件")
	} else {
		fmt.Printf("🎉 共加载 %d 个配置文件\n", loadedCount)
	}

	return nil
}
