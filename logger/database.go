package logger

import (
	"context"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	gormlogger "gorm.io/gorm/logger"
)

// Database adapts the meshkit logger to GORM's logger.Interface.
type Database struct {
	base  *Logger
	level gormlogger.LogLevel
}

// DatabaseLogger returns a GORM logger that writes through this logger.
// It starts at gormlogger.Info, so every message GORM sends is logged
// until LogMode lowers the level.
func (l *Logger) DatabaseLogger() gormlogger.Interface {
	return &Database{
		base:  l,
		level: gormlogger.Info,
	}
}

// LogMode returns a copy of the logger that only logs messages at or above
// the given level, like GORM's own logger. The receiver is not changed.
func (c *Database) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	newLogger := *c
	newLogger.level = level
	return &newLogger
}

func (c *Database) Info(ctx context.Context, msg string, data ...interface{}) {
	if c.level < gormlogger.Info {
		return
	}
	c.base.defaultHandler.Log(logrus.InfoLevel, formatDatabaseMessage(msg, data...))
}

func (c *Database) Warn(ctx context.Context, msg string, data ...interface{}) {
	if c.level < gormlogger.Warn {
		return
	}
	c.base.defaultHandler.Log(logrus.WarnLevel, formatDatabaseMessage(msg, data...))
}

func (c *Database) Error(ctx context.Context, msg string, data ...interface{}) {
	if c.level < gormlogger.Error {
		return
	}
	c.base.errorHandler.Log(logrus.ErrorLevel, formatDatabaseMessage(msg, data...))
}

func (c *Database) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
}

// formatDatabaseMessage fills in GORM's printf-style message. A message
// without arguments is returned unchanged, so a literal % in it is kept.
func formatDatabaseMessage(msg string, data ...interface{}) string {
	if len(data) == 0 {
		return msg
	}
	return fmt.Sprintf(msg, data...)
}
