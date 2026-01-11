package log

import (
	"admin-go-api/common/config"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/rifflock/lfshook"
	"github.com/sirupsen/logrus"
	"os"
	"path/filepath"
	"time"
)

var log *logrus.Logger       //控制台日志实例
var logToFile *logrus.Logger //文件日志实例

var loggerFile string

func setLogFile(file string) {
	loggerFile = file
}
func init() {
	setLogFile(filepath.Join(config.Config.Log.Path, config.Config.Log.Name))
}

// 方法调用
func Log() *logrus.Logger {
	if config.Config.Log.Model == "file" {
		//调用logFile 返回文件日志对象(带轮转)
		return logFile()
	} else {
		if log == nil {
			//创建一个 logrus.Logger 实例
			log = logrus.New()
			//输出到os.stdout(终端)
			log.Out = os.Stdout
			//使用 JSON 格式（便于日志收集系统解析）时间格式：2006-01-02 15:04:05（Go 的固定时间模板）
			log.Formatter = &logrus.JSONFormatter{TimestampFormat: "2006-01-02 15:04:05"}
			//日志级别：DebugLevel（输出所有级别日志）
			log.Level = logrus.DebugLevel
		}
	}
	return log
}

// 日志方法
func logFile() *logrus.Logger {
	if logToFile == nil {
		logToFile = logrus.New()
		logToFile.SetLevel(logrus.DebugLevel)
		// 1. 创建轮转日志写入器
		logWriter, _ := rotatelogs.New(
			//分割后的文件名称
			loggerFile+"_%Y-%m-%d.log",
			rotatelogs.WithMaxAge(30*24*time.Hour),    //保留30天
			rotatelogs.WithRotationTime(24*time.Hour), //每24小时切分一次
		)
		// 2. 配置哪些日志级别写入这个文件
		wirteMap := lfshook.WriterMap{
			logrus.InfoLevel:  logWriter,
			logrus.FatalLevel: logWriter,
			logrus.DebugLevel: logWriter,
			logrus.WarnLevel:  logWriter,
			logrus.ErrorLevel: logWriter,
			logrus.PanicLevel: logWriter,
		}
		//设置时间格式
		lfHook := lfshook.NewHook(wirteMap, &logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
		logToFile.AddHook(lfHook)
	}
	return logToFile
}
