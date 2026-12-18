package logger

import (
	"io"

	"github.com/rs/zerolog"
)

func NewLoggerConfig(writer io.Writer, level zerolog.Level) *LoggerConfig {
	return &LoggerConfig{
		writer: writer,
		level:  level,
	}
}

type LoggerConfig struct {
	writer io.Writer
	level  zerolog.Level
}

func (lc *LoggerConfig) GetWriter() io.Writer {
	return lc.writer
}

func (lc *LoggerConfig) GetLevel() zerolog.Level {
	return lc.level
}
