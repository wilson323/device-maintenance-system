package logger

import (
	"context"
	"log"
	"os"
)

type Logger interface {
	Debug(message string, fields ...interface{})
	Info(message string, fields ...interface{})
	Warn(message string, fields ...interface{})
	Error(message string, fields ...interface{})
	Fatal(message string, fields ...interface{})
}

type StdLogger struct {
	debugLogger *log.Logger
	infoLogger  *log.Logger
	warnLogger  *log.Logger
	errorLogger *log.Logger
	fatalLogger *log.Logger
}

func NewStdLogger() *StdLogger {
	return &StdLogger{
		debugLogger: log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile),
		infoLogger:  log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile),
		warnLogger:  log.New(os.Stdout, "WARN: ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLogger: log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile),
		fatalLogger: log.New(os.Stderr, "FATAL: ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

func (l *StdLogger) Debug(message string, fields ...interface{}) {
	l.debugLogger.Printf(message, fields...)
}

func (l *StdLogger) Info(message string, fields ...interface{}) {
	l.infoLogger.Printf(message, fields...)
}

func (l *StdLogger) Warn(message string, fields ...interface{}) {
	l.warnLogger.Printf(message, fields...)
}

func (l *StdLogger) Error(message string, fields ...interface{}) {
	l.errorLogger.Printf(message, fields...)
}

func (l *StdLogger) Fatal(message string, fields ...interface{}) {
	l.fatalLogger.Printf(message, fields...)
	os.Exit(1)
}