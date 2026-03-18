// logger/logger.go
package logger

import (
	"fmt"
	"os"

	_ "github.com/joho/godotenv/autoload"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// log 全局zap日志实例
var log *zap.SugaredLogger

// logger 底层zap.Logger实例
var logger *zap.Logger

// 导出包级日志方法，直接映射到log实例的方法
var (
	Debug   = log.Debug // 仅开发模式输出
	Debugln = log.Debugln
	Debugf  = log.Debugf
	Info    = log.Info
	Infof   = log.Infof
	Infoln  = log.Infoln
	Warn    = log.Warn
	Warnf   = log.Warnf
	Warnln  = log.Warnln
	Error   = log.Error // 用于记录可恢复的错误，程序能继续运行，但某个功能或请求处理失败
	Errorf  = log.Errorf
	Errorln = log.Errorln
	DPanic  = log.DPanic // 开发模式下触发panic，生产模式下记录错误但不panic
	Panic   = log.Panic  // 记录错误并触发panic，通常用于不可恢复的错误
	Panicf  = log.Panicf
	Panicln = log.Panicln
	Fatal   = log.Fatal // 记录错误并终止程序，通常用于严重错误
	Fatalf  = log.Fatalf
	Fatalln = log.Fatalln
	Sync    = log.Sync // 刷新缓冲区，将日志写入底层存储

)

// 导出常用字段构造方法，便于日志字段创建
var (
	Int32      = zap.Int32
	Int64      = zap.Int64
	Float32    = zap.Float32
	Float64    = zap.Float64
	Bool       = zap.Bool
	String     = zap.String
	ErrorField = zap.Error
	Any        = zap.Any
)

// init 初始化日志实例
func init() {
	var config zap.Config
	if os.Getenv("RUN_MODE") == "debug" {
		config = zap.NewDevelopmentConfig() // 使用开发配置，便于调试
	} else {
		config = zap.NewProductionConfig() // 使用生产配置，适合线上环境
		config.Encoding = "console"        // 不使用json格式
	}

	// 不同日志级别颜色区分
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

	// 自定义时间格式
	config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006/01/02 15:04:05")

	// 构建日志实例
	var err error
	logger, err = config.Build()

	if err != nil {
		fmt.Println("初始化日志失败:", err)
		return
	}

	// 使用sugared logger便于使用
	log = logger.Sugar()

	defer logger.Sync() // 确保日志缓冲区在程序退出前被刷新

	// 初始化后重新绑定方法
	Debug = log.Debug
	Debugln = log.Debugln
	Debugf = log.Debugf
	Info = log.Info
	Infof = log.Infof
	Infoln = log.Infoln
	Warn = log.Warn
	Warnf = log.Warnf
	Warnln = log.Warnln
	Error = log.Error
	Errorf = log.Errorf
	Errorln = log.Errorln
	DPanic = log.DPanic
	Panic = log.Panic
	Panicf = log.Panicf
	Panicln = log.Panicln
	Fatal = log.Fatal
	Fatalf = log.Fatalf
	Fatalln = log.Fatalln
	Sync = log.Sync
}

// GetZapLogger 返回底层的zap.Logger实例
func GetZapLogger() *zap.Logger {
	return logger
}

// ZapWriter 适配器，将 GORM 的日志输出到 zap
type ZapWriter struct {
	logger *zap.Logger
}

func (w *ZapWriter) Printf(format string, args ...interface{}) {
	// 将日志输出到 zap
	w.logger.Info(fmt.Sprintf("数据库查询:\n"+format, args...))
}

// NewZapWriter 创建一个新的ZapWriter实例
func NewZapWriter(zapLogger *zap.Logger) *ZapWriter {
	return &ZapWriter{logger: zapLogger}
}
