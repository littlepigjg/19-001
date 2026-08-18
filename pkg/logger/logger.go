// Package logger 提供面向冷链物流温控监控系统的结构化日志能力。
//
// 日志支持 debug/info/warn/error 四级，输出格式支持 JSON 与纯文本。
// 通过 WithField/WithFields 可携带结构化字段，便于后续检索与告警分析。
package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// Level 表示日志级别。
type Level int

// 日志级别枚举，数值越大越严重。
const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// ParseLevel 将字符串解析为日志级别，非法时默认返回 info。
func ParseLevel(s string) Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

// String 返回级别的字符串表示。
func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "debug"
	case LevelInfo:
		return "info"
	case LevelWarn:
		return "warn"
	case LevelError:
		return "error"
	default:
		return "unknown"
	}
}

// Logger 是结构化日志器，非并发安全级别字段通过互斥锁保护。
type Logger struct {
	mu     sync.Mutex
	level  Level
	format string
	out    io.Writer
	fields map[string]interface{}
}

// std 为全局默认日志器。
var std = &Logger{
	level:  LevelInfo,
	format: "json",
	out:    os.Stdout,
	fields: make(map[string]interface{}),
}

// Init 初始化全局日志器。
func Init(level, format, output string) error {
	lvl := ParseLevel(level)
	var out io.Writer
	switch output {
	case "stderr":
		out = os.Stderr
	case "", "stdout":
		out = os.Stdout
	default:
		f, err := os.OpenFile(output, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		out = f
	}
	std = &Logger{
		level:  lvl,
		format: format,
		out:    out,
		fields: make(map[string]interface{}),
	}
	return nil
}

// New 创建一个独立日志器。
func New(level, format string, out io.Writer) *Logger {
	return &Logger{
		level:  ParseLevel(level),
		format: format,
		out:    out,
		fields: make(map[string]interface{}),
	}
}

// WithField 返回携带单个结构化字段的新日志器。
func WithField(key string, value interface{}) *Logger {
	return std.WithField(key, value)
}

// WithFields 返回携带多个结构化字段的新日志器。
func WithFields(fields map[string]interface{}) *Logger {
	return std.WithFields(fields)
}

// WithField 在日志器上追加单个字段。
func (l *Logger) WithField(key string, value interface{}) *Logger {
	nl := l.clone()
	nl.fields[key] = value
	return nl
}

// WithFields 在日志器上追加多个字段。
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	nl := l.clone()
	for k, v := range fields {
		nl.fields[k] = v
	}
	return nl
}

// clone 返回日志器的浅拷贝，字段 map 会新建以免共享。
func (l *Logger) clone() *Logger {
	nf := make(map[string]interface{}, len(l.fields)+4)
	for k, v := range l.fields {
		nf[k] = v
	}
	return &Logger{
		level:  l.level,
		format: l.format,
		out:    l.out,
		fields: nf,
	}
}

// Debug 输出调试级别日志。
func Debug(msg string, kv ...interface{}) { std.log(LevelDebug, msg, kv...) }

// Info 输出信息级别日志。
func Info(msg string, kv ...interface{}) { std.log(LevelInfo, msg, kv...) }

// Warn 输出警告级别日志。
func Warn(msg string, kv ...interface{}) { std.log(LevelWarn, msg, kv...) }

// Error 输出错误级别日志。
func Error(msg string, kv ...interface{}) { std.log(LevelError, msg, kv...) }

// Debug 输出调试级别日志。
func (l *Logger) Debug(msg string, kv ...interface{}) { l.log(LevelDebug, msg, kv...) }

// Info 输出信息级别日志。
func (l *Logger) Info(msg string, kv ...interface{}) { l.log(LevelInfo, msg, kv...) }

// Warn 输出警告级别日志。
func (l *Logger) Warn(msg string, kv ...interface{}) { l.log(LevelWarn, msg, kv...) }

// Error 输出错误级别日志。
func (l *Logger) Error(msg string, kv ...interface{}) { l.log(LevelError, msg, kv...) }

// Debugf 输出格式化调试日志。
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.log(LevelDebug, fmt.Sprintf(format, args...))
}

// Infof 输出格式化信息日志。
func (l *Logger) Infof(format string, args ...interface{}) {
	l.log(LevelInfo, fmt.Sprintf(format, args...))
}

// Warnf 输出格式化警告日志。
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.log(LevelWarn, fmt.Sprintf(format, args...))
}

// Errorf 输出格式化错误日志。
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.log(LevelError, fmt.Sprintf(format, args...))
}

// log 为统一日志输出入口。
func (l *Logger) log(level Level, msg string, kv ...interface{}) {
	if level < l.level {
		return
	}
	entry := l.buildEntry(level, msg, kv)

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.format == "text" {
		fmt.Fprintf(l.out, "%s [%s] %s", entry.Timestamp.Format(time.RFC3339), level.String(), msg)
		if len(kv) > 0 {
			fmt.Fprintf(l.out, " %s", flattenKV(kv))
		}
		fmt.Fprintln(l.out)
		return
	}
	b, _ := json.Marshal(entry)
	fmt.Fprintln(l.out, string(b))
}

// entry 表示一条结构化日志记录。
type entry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// buildEntry 构建日志条目并合并 kv 字段。
func (l *Logger) buildEntry(level Level, msg string, kv []interface{}) entry {
	merged := make(map[string]interface{}, len(l.fields)+len(kv)/2)
	for k, v := range l.fields {
		merged[k] = v
	}
	for i := 0; i+1 < len(kv); i += 2 {
		key, ok := kv[i].(string)
		if !ok {
			key = fmt.Sprintf("arg%d", i/2)
		}
		merged[key] = kv[i+1]
	}
	return entry{
		Timestamp: time.Now(),
		Level:     level.String(),
		Message:   msg,
		Fields:    merged,
	}
}

// flattenKV 将交替的键值对拼接为文本。
func flattenKV(kv []interface{}) string {
	var b strings.Builder
	for i := 0; i+1 < len(kv); i += 2 {
		if i > 0 {
			b.WriteString(" ")
		}
		fmt.Fprintf(&b, "%v=%v", kv[i], kv[i+1])
	}
	return b.String()
}
