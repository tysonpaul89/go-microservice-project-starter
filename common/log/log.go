// Package log is a wrapper around Go's slog package with Datadog and file rotation support.
package log

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/natefinch/lumberjack"
)

// Global logger
var (
	logger     *slog.Logger
	loggerOnce sync.Once
)

// LoggerOptions for configuring slog.
type LoggerOptions struct {
	Filename            string
	MaxSize             int
	MaxAge              int
	MaxBackups          int
	Compress            bool
	Level               string
	LogToConsoleOnly    bool
	LogToConsoleAndFile bool
}

func init() {
	InitializeLogger(&LoggerOptions{LogToConsoleOnly: true})
}

// InitializeLogger configures the global slog.Logger
func InitializeLogger(opts *LoggerOptions) {
	loggerOnce.Do(func() {
		if opts.Filename == "" {
			opts.Filename = "app.log"
		}
		if opts.MaxSize == 0 {
			opts.MaxSize = 10
		}
		if opts.MaxBackups == 0 {
			opts.MaxBackups = 5
		}
		if opts.MaxAge == 0 {
			opts.MaxAge = 5
		}
		if opts.Level == "" {
			opts.Level = "INFO"
		}

		// Configure level
		level := slog.LevelInfo
		switch strings.ToUpper(strings.TrimSpace(opts.Level)) {
		case "DEBUG":
			level = slog.LevelDebug
		case "WARN":
			level = slog.LevelWarn
		case "ERROR":
			level = slog.LevelError
		}

		var handler slog.Handler

		// Console handler (always available)
		consoleHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:     level,
			AddSource: true,
		})

		if opts.LogToConsoleAndFile {
			// File handler with rotation
			fileWriter := &lumberjack.Logger{
				Filename:   opts.Filename,
				MaxSize:    opts.MaxSize,
				MaxBackups: opts.MaxBackups,
				MaxAge:     opts.MaxAge,
				Compress:   opts.Compress,
			}

			fileHandler := slog.NewJSONHandler(fileWriter, &slog.HandlerOptions{
				Level:     level,
				AddSource: true,
			})

			handler = &multiHandler{handlers: []slog.Handler{consoleHandler, fileHandler}}
		} else {
			handler = consoleHandler
		}

		logger = slog.New(handler)
	})
}

// multiHandler writes logs to multiple handlers (console + file)
type multiHandler struct {
	handlers []slog.Handler
}

func (m *multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (m *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	for _, h := range m.handlers {
		_ = h.Handle(ctx, r)
	}
	return nil
}

func (m *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandlers := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		newHandlers[i] = h.WithAttrs(attrs)
	}
	return &multiHandler{handlers: newHandlers}
}

func (m *multiHandler) WithGroup(name string) slog.Handler {
	newHandlers := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		newHandlers[i] = h.WithGroup(name)
	}
	return &multiHandler{handlers: newHandlers}
}

//
// ------------- Logging helper functions ------------------
//

// Debug logs debug-level messages
func Debug(args ...interface{}) {
	logWithCaller(slog.LevelDebug, args...)
}

// Info logs info-level messages
func Info(args ...interface{}) {
	logWithCaller(slog.LevelInfo, args...)
}

// Warn logs warn-level messages
func Warn(args ...interface{}) {
	logWithCaller(slog.LevelWarn, args...)
}

// Error logs error-level messages
func Error(args ...interface{}) {
	logWithCaller(slog.LevelError, args...)
}

// logWithCaller adds caller info and environment
func logWithCaller(level slog.Level, args ...interface{}) {
	file, funcName := getCallerInfo()
	env := os.Getenv("env")

	logger.Log(context.Background(), level,
		strings.TrimSpace(strings.Trim(fmtArgs(args...), "[]")),
		slog.String("caller", file),
		slog.String("function", funcName),
		slog.String("env", env),
	)
}

func fmtArgs(args ...interface{}) string {
	builder := strings.Builder{}
	for _, a := range args {
		builder.WriteString(" ")
		builder.WriteString(strings.TrimSpace(fmt.Sprint(a)))
	}
	return builder.String()
}

// WithFields adds key-value pairs to logger
func WithFields(fields slog.Attr) *slog.Logger {
	return logger.With(fields)
}

// WithError attaches an error field
func WithError(err error) *slog.Logger {
	return logger.With(slog.Any("error", err), slog.String("env", os.Getenv("env")))
}

// helper: capture file and line
func getCallerInfo() (string, string) {
	pc, file, line, ok := runtime.Caller(3)
	if !ok {
		return "unknown", "unknown"
	}
	return filepath.Base(file) + ":" + strconv.Itoa(line), runtime.FuncForPC(pc).Name()
}

// With calls [Logger.With] on the default logger.
func With(args ...any) *slog.Logger {
	return slog.Default().With(args...)
}
