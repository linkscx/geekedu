package db

import (
	"common/logger"
	"fmt"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

// DB 全局数据库连接
var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB() {
	logger.Info("初始化数据库连接...")

	// 获取数据库配置信息
	dbUser := getEnv("DB_USER", "root")
	dbPassword := getEnv("DB_PASSWORD", "")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "geekedu")
	dbCharset := getEnv("DB_CHARSET", "utf8mb4")

	// 调试信息：打印环境变量
	logger.Debugf("数据库配置 - 用户: %s, 主机: %s, 端口: %s, 名称: %s, 字符集: %s",
		dbUser, dbHost, dbPort, dbName, dbCharset)

	// 构建DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName, dbCharset)

	// 打印构建的DSN (隐藏密码)
	dsnLog := fmt.Sprintf("%s:***@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		dbUser, dbHost, dbPort, dbName, dbCharset)
	logger.Debugf("数据库DSN: %s", dsnLog)

	// 配置gorm日志记录器
	newLogger := gormLogger.New(
		logger.NewZapWriter(logger.GetZapLogger()),
		gormLogger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  gormLogger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	// 连接数据库
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})

	if err != nil {
		logger.Fatal("数据库连接失败:", logger.ErrorField(err))
	}

	// 设置连接池
	sqlDB, err := DB.DB()
	if err != nil {
		logger.Fatal("获取数据库连接池失败:", logger.ErrorField(err))
	}

	// 设置空闲连接池中的最大连接数
	sqlDB.SetMaxIdleConns(10)

	// 设置打开数据库连接的最大数量
	sqlDB.SetMaxOpenConns(100)

	// 设置连接可复用的最大时间
	sqlDB.SetConnMaxLifetime(time.Hour)

	logger.Info("数据库连接成功")
}

// 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
