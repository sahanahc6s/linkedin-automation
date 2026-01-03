package logger

import (
	"log"
	"os"
)

type Logger struct {
	*log.Logger
	level string
}

func New(level string) *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, "", log.LstdFlags),
		level:  level,
	}
}

func (l *Logger) Info(msg string) {
	if l.level == "info" || l.level == "debug" {
		l.Println("[INFO]", msg)
	}
}

func (l *Logger) Debug(msg string) {
	if l.level == "debug" {
		l.Println("[DEBUG]", msg)
	}
}

func (l *Logger) Warn(msg string) {
	l.Println("[WARN]", msg)
}

func (l *Logger) Error(msg string) {
	l.Println("[ERROR]", msg)
}
