package logger

import (
	"log/slog"
	"os"
)

var L *slog.Logger

func Init() {
	logLevel := slog.LevelInfo
	if os.Getenv("GIN_MODE") != "release" {
		logLevel = slog.LevelDebug
	}

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	L = slog.New(handler)
	slog.SetDefault(L)
}

func Debug(msg string, args ...any) { L.Debug(msg, args...) }
func Info(msg string, args ...any)  { L.Info(msg, args...) }
func Warn(msg string, args ...any)  { L.Warn(msg, args...) }
func Error(msg string, args ...any) { L.Error(msg, args...) }
