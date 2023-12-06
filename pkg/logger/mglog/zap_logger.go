package mglog

import (
	"fmt"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type MGZapLog struct {
	config      *LogConfig
	log         *zap.Logger
	zapLogLevel *zap.AtomicLevel
}

type LogConfig struct {
	ToStdOut          bool   // 日志输出到标准输出
	LogDir            string // 日志路径。例：./log/ 仅在ToStdOut为false时有效
	LogName           string // 日志名称。例：room.log 仅在ToStdOut为false时有效
	LogLevel          string // 日志级别. 例：debug
	WithCaller        bool   // 打印调用者位置
	DisableStacktrace bool   // true：不打印堆栈信息，false：打印堆栈信息
	MaxAge            int    // 日志保留时间，单位：天
	RotateByTime      bool   // true：按时间轮转，false：按日志大小轮转
	RotationMinutes   int    // 轮转时间，单位：分钟。仅在RotateByTime为true时有效
	MaxSize           int    // 日志文件最大大小，单位：M。仅在RotateByTime为false时有效
	MaxBackups        int    // 保留日志文件的最大数量。仅在RotateByTime为false时有效
}

func NewMGZapLog(conf *LogConfig) *MGZapLog {
	zl := &MGZapLog{config: conf}
	zl.initMgLog()
	return zl
}

func (zl *MGZapLog) checkLogConfig() {
	if zl.config.LogDir == "" {
		zl.config.LogDir = fmt.Sprintf("./logs/")
	}

	currentDir, err := os.Getwd()
	if err != nil {
		panic("get current dir failed:" + err.Error())
		return
	}

	// 通过filepath包获取目录名
	dirName := filepath.Base(currentDir)

	if zl.config.LogName == "" {
		zl.config.LogName = dirName
	}

	if !strings.HasSuffix(zl.config.LogName, ".log") {
		zl.config.LogName += ".log"
	}

	if zl.config.RotateByTime {
		if zl.config.RotationMinutes < 1 {
			zl.config.RotationMinutes = 1
		}

		if zl.config.RotationMinutes > 60 {
			zl.config.RotationMinutes = 60
		}
	}
}

func (zl *MGZapLog) initMgLog() {
	encoderCfg := zap.NewProductionEncoderConfig()
	//指定日志时间格式
	encoderCfg.EncodeTime = CustomTimeEncoder

	var out io.Writer
	if zl.config.ToStdOut {
		//日志输出到标准输出
		out = os.Stdout
		encoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder //日志级别大写、加颜色
	} else {
		// 日志输出到文件，并配置轮转策略
		zl.checkLogConfig()
		out = zl.newRotateFile()
		encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder //日志级别大写
	}

	l := zap.NewAtomicLevel()
	zl.zapLogLevel = &l
	zl.setLogLevel(zl.config.LogLevel)

	core := zapcore.NewTee(
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderCfg), //控制台格式输出
			zapcore.AddSync(out),                  //指定日志输出位置
			zl.zapLogLevel),                       //指定日志级别
	)

	var opts []zap.Option
	opts = append(opts, zap.WithCaller(zl.config.WithCaller), zap.AddCallerSkip(1))
	if !zl.config.DisableStacktrace {
		opts = append(opts, zap.AddStacktrace(zapcore.ErrorLevel))
	}

	zl.log = zap.New(core, opts...)
}

func (zl *MGZapLog) GetLogger() *zap.Logger {
	return zl.log
}

func (zl *MGZapLog) setLogLevel(strLevel string) {
	_ = zl.zapLogLevel.UnmarshalText([]byte(strLevel))
}
