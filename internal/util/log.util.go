package util

import (
    "fmt"
    "log"
    "os"
)

type LogLevel int

const (
    Debug LogLevel = iota
    Info
    Warn
    Error
    Fatal
)

var logLevel = Info

func Log(level LogLevel, msg string, args ...interface{}) {
    if level < logLevel {
        return 
    }

    prefix := ""
    switch level {
    case Debug:
        prefix = "DEBUG"
    case Info:
        prefix = "INFO"
    case Warn:
        prefix = "WARN"
    case Error:
        prefix = "ERROR"
    case Fatal:
        prefix = "FATAL"
    }

    log.Printf("[%s] %s", prefix, fmt.Sprintf(msg, args...))

    if level == Fatal {
        os.Exit(1) 
    }
}