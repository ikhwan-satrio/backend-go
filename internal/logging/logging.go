package logging

import (
	"fmt"
	"log"
	"os"
)

const (
	Reset        = "\033[0m"
	Red          = "\033[31m"
	Green        = "\033[32m"
	Yellow       = "\033[33m"
	Blue         = "\033[34m"
	Magenta      = "\033[35m"
	Cyan         = "\033[36m"
	White        = "\033[37m"
	Dim          = "\033[2m"
	BrightBlue   = "\033[94m"
	BrightYellow = "\033[93m"
)

type Logger struct {
	prefix string
}

func New(name, color string) *Logger {
	return &Logger{prefix: color + "[" + name + "]" + Reset}
}

func (l *Logger) Infof(format string, args ...interface{}) {
	log.Printf("%s %s", l.prefix, fmt.Sprintf(format, args...))
}

func (l *Logger) Successf(format string, args ...interface{}) {
	log.Printf("%s %s%s%s", l.prefix, Green, fmt.Sprintf(format, args...), Reset)
}

func (l *Logger) Warnf(format string, args ...interface{}) {
	log.Printf("%s %s%s%s", l.prefix, Yellow, fmt.Sprintf(format, args...), Reset)
}

func (l *Logger) Errorf(format string, args ...interface{}) {
	log.Printf("%s %s%s%s", l.prefix, Red, fmt.Sprintf(format, args...), Reset)
}

func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.Errorf(format, args...)
	os.Exit(1)
}

var (
	App   = New("APP", Blue)
	Auth  = New("AUTH", BrightYellow)
	HTTP  = New("HTTP", BrightBlue)
	Redis = New("REDIS", Magenta)
)
