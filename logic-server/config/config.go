package config

import (
	"common/logger"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// AppConfig 应用配置
type AppConfig struct {
	DB DBConfig
}

// DBConfig 数据库配置
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	Charset  string
}

// 初始化环境变量
func init() {
	loadEnvFiles()
}

// loadEnvFiles 按顺序加载环境变量文件
// 首先加载 .env 基础配置，然后加载 .env.local 覆盖配置（如果存在）
func loadEnvFiles() {
	// 获取当前工作目录
	workDir, err := os.Getwd()
	if err != nil {
		logger.Warn("警告: 无法获取工作目录:", logger.ErrorField(err))
	}

	// 基础配置文件路径
	baseEnvPath := filepath.Join(workDir, ".env")

	// 首先加载基础配置
	err = godotenv.Load(baseEnvPath)
	if err == nil {
		logger.Info("成功加载基础配置文件(.env)")
	}

	// 加载本地覆盖配置
	localEnvPath := filepath.Join(workDir, ".env.local")
	if _, err := os.Stat(localEnvPath); err == nil {
		// .env.local 文件存在，加载它以覆盖基础配置
		err = godotenv.Overload(localEnvPath)
		if err == nil {
			logger.Info("成功加载覆盖配置文件(.env.local)")
		}
	}
}

// GetConfig 获取应用配置
func GetConfig() *AppConfig {
	return &AppConfig{
		// 从环境变量中读取，如果不存在则使用默认值
		DB: DBConfig{
			Host:     GetEnv("DB_HOST", "localhost"),
			Port:     GetEnv("DB_PORT", "3306"),
			User:     GetEnv("DB_USER", "root"),
			Password: GetEnv("DB_PASSWORD", ""),
			Name:     GetEnv("DB_NAME", "geekedu"),
			Charset:  GetEnv("DB_CHARSET", "utf8mb4"),
		},
	}
}

// GetEnv 获取环境变量，如果不存在则返回默认值
func GetEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
