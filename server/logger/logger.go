package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"
)

type contextKey string

const requestIDKey contextKey = "request_id"

func Init(mode string) {
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	if mode == "release" {
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, opts)))
	} else {
		slog.SetDefault(slog.New(newDevHandler(os.Stdout)))
	}
}

//go:noinline
func Info(ctx context.Context, msg string, args ...any) {
	pc, _, _, _ := runtime.Caller(1)
	emit(ctx, slog.LevelInfo, pc, msg, args...)
}

//go:noinline
func Error(ctx context.Context, msg string, args ...any) {
	pc, _, _, _ := runtime.Caller(1)
	emit(ctx, slog.LevelError, pc, msg, args...)
}

//go:noinline
func Warn(ctx context.Context, msg string, args ...any) {
	pc, _, _, _ := runtime.Caller(1)
	emit(ctx, slog.LevelWarn, pc, msg, args...)
}

//go:noinline
func Debug(ctx context.Context, msg string, args ...any) {
	pc, _, _, _ := runtime.Caller(1)
	emit(ctx, slog.LevelDebug, pc, msg, args...)
}

func emit(ctx context.Context, level slog.Level, pc uintptr, msg string, args ...any) {
	if !slog.Default().Enabled(ctx, level) {
		return
	}
	r := slog.NewRecord(time.Now(), level, msg, pc)
	r.Add(args...)
	if ctx != nil {
		r.AddAttrs(slog.String("request_id", GetRequestID(ctx)))
	}
	_ = slog.Default().Handler().Handle(ctx, r)
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func GetRequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

// ── Dev handler (colored console) ──

type devHandler struct {
	w io.Writer
}

func newDevHandler(w io.Writer) *devHandler {
	return &devHandler{w: w}
}

func (h *devHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelDebug
}

func (h *devHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder

	b.WriteString(levelColor(r.Level))

	if r.PC != 0 {
		fn := runtime.FuncForPC(r.PC)
		if fn != nil {
			file, line := fn.FileLine(r.PC)
			b.WriteString(fmt.Sprintf("\033[90m%s:%d\033[0m ", trimPath(file), line))
		}
	}

	b.WriteString(r.Message)

	r.Attrs(func(a slog.Attr) bool {
		b.WriteString(fmt.Sprintf(" \033[90m%s\033[0m=\033[36m%v\033[0m", a.Key, a.Value.Any()))
		return true
	})

	b.WriteString("\n")
	_, err := h.w.Write([]byte(b.String()))
	return err
}

func (h *devHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *devHandler) WithGroup(name string) slog.Handler {
	return h
}

func levelColor(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		return "\033[31mERROR\033[0m "
	case level >= slog.LevelWarn:
		return "\033[33mWARN \033[0m "
	case level >= slog.LevelInfo:
		return "\033[32mINFO \033[0m "
	default:
		return "\033[37mDEBUG\033[0m "
	}
}

func trimPath(path string) string {
	idx := strings.Index(path, "zesty")
	if idx != -1 {
		return path[idx:]
	}
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[i+1:]
		}
	}
	return path
}
