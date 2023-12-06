package mglog

import (
	"io"
	"strings"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"gopkg.in/natefinch/lumberjack.v2"
)

func (zl *MGZapLog) newRotateFile() io.Writer {
	if zl.config.RotateByTime {
		return zl.newProductionRotateByTime()
	}
	return zl.newProductionRotateBySize()
}

// NewProductionRotateByTime 创建按时间轮转的 io.Writer
func (zl *MGZapLog) newProductionRotateByTime() io.Writer {
	return zl.newRotateByTime()
}

// NewProductionRotateBySize 创建按大小轮转的 io.Writer
func (zl *MGZapLog) newProductionRotateBySize() io.Writer {
	return zl.newRotateBySize()
}

func (zl *MGZapLog) newRotateByTime() io.Writer {
	cfg := zl.config
	opts := []rotatelogs.Option{
		rotatelogs.WithMaxAge(time.Duration(cfg.MaxAge) * time.Hour * 24),
		rotatelogs.WithRotationTime(time.Duration(cfg.RotationMinutes) * time.Minute),
		rotatelogs.WithLinkName(cfg.LogDir + cfg.LogName),
	}

	filename := strings.SplitN(cfg.LogName, ".", 2)
	l, _ := rotatelogs.New(
		cfg.LogDir+filename[0]+".%Y-%m-%d-%H-%M-%S."+filename[1],
		opts...,
	)
	return l
}

func (zl *MGZapLog) newRotateBySize() io.Writer {
	cfg := zl.config
	return &lumberjack.Logger{
		Filename:   cfg.LogDir + cfg.LogName,
		MaxSize:    cfg.MaxSize,
		MaxAge:     cfg.MaxAge,
		MaxBackups: cfg.MaxBackups,
		LocalTime:  true, // 是否对日志文件进行压缩归档
		Compress:   true, // 是否使用本地时间，默认 UTC 时间
	}
}
