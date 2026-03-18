package config

import (
	"common/logger"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// AppConfig 应用配置
type AppConfig struct {
	ServerPort string
	Mode       string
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
		logger.Warnf("警告: 无法获取工作目录: %v", err)
	}

	// 基础配置文件路径
	baseEnvPath := filepath.Join(workDir, ".env")

	// 首先加载基础配置
	err = godotenv.Load(baseEnvPath)
	if nil == err {
		logger.Info("成功加载基础配置文件(.env)")
	}

	// 加载本地覆盖配置
	localEnvPath := filepath.Join(workDir, ".env.local")
	if _, err := os.Stat(localEnvPath); err == nil {
		// .env.local 文件存在，加载它以覆盖基础配置
		err = godotenv.Overload(localEnvPath)
		if nil == err {
			logger.Info("成功加载覆盖配置文件(.env.local)")
		}
	}
}

// GetConfig 获取应用配置
func GetConfig() *AppConfig {
	return &AppConfig{
		// 从环境变量中读取，如果不存在则使用默认值
		ServerPort: GetEnv("SERVER_PORT", ":8080"),
		Mode:       GetEnv("GIN_MODE", "debug"),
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
