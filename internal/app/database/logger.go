package database

import (
	"backend-go/internal/logging"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"gorm.io/gorm/logger"
)

const slowQueryThreshold = 200 * time.Millisecond

type dbLogger struct {
	writer *log.Logger
	level  logger.LogLevel
}

func newDBLogger() logger.Interface {
	return newDBLoggerWithWriter(os.Stdout)
}

func newDBLoggerWithWriter(w io.Writer) logger.Interface {
	return &dbLogger{
		writer: log.New(w, logging.Cyan+"[DB]"+logging.Reset+" ", log.LstdFlags),
		level:  logger.Info,
	}
}

func (l *dbLogger) LogMode(level logger.LogLevel) logger.Interface {
	next := *l
	next.level = level
	return &next
}

func (l *dbLogger) Info(_ context.Context, msg string, data ...interface{}) {
	if l.level >= logger.Info {
		l.writer.Printf(logging.Cyan+"i"+logging.Reset+" "+msg, data...)
	}
}

func (l *dbLogger) Warn(_ context.Context, msg string, data ...interface{}) {
	if l.level >= logger.Warn {
		l.writer.Printf(logging.Yellow+"!"+logging.Reset+" "+msg, data...)
	}
}

func (l *dbLogger) Error(_ context.Context, msg string, data ...interface{}) {
	if l.level >= logger.Error {
		l.writer.Printf(logging.Red+"✗"+logging.Reset+" "+msg, data...)
	}
}

func (l *dbLogger) Trace(_ context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.level <= logger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()
	rowsText := fmt.Sprintf("%d", rows)
	if rows < 0 {
		rowsText = "-"
	}

	failed := err != nil && !errors.Is(err, logger.ErrRecordNotFound)
	if failed && l.level >= logger.Error {
		l.writer.Printf(
			"%s✗%s %s%8.2fms%s %srows=%-4s%s %s|%s %s | %serror: %v%s",
			logging.Red, logging.Reset,
			logging.Dim, float64(elapsed.Nanoseconds())/1e6, logging.Reset,
			logging.Dim, rowsText, logging.Reset,
			logging.Cyan, logging.Reset, sql,
			logging.Red, err, logging.Reset,
		)
		return
	}
	if l.level >= logger.Info {
		l.writer.Printf(
			"%s✓%s %s%8.2fms%s %srows=%-4s%s %s|%s %s",
			logging.Green, logging.Reset,
			logging.Dim, float64(elapsed.Nanoseconds())/1e6, logging.Reset,
			logging.Dim, rowsText, logging.Reset,
			logging.Cyan, logging.Reset, sql,
		)
		return
	}
	if elapsed > slowQueryThreshold && l.level >= logger.Warn {
		l.writer.Printf(
			"%s✓%s %s%8.2fms%s %srows=%-4s%s %s|%s %s %s| slow%s",
			logging.Yellow, logging.Reset,
			logging.Dim, float64(elapsed.Nanoseconds())/1e6, logging.Reset,
			logging.Dim, rowsText, logging.Reset,
			logging.Cyan, logging.Reset, sql,
			logging.Yellow, logging.Reset,
		)
	}
}

func (l *dbLogger) ParamsFilter(_ context.Context, sql string, params ...interface{}) (string, []interface{}) {
	return sql, params
}
