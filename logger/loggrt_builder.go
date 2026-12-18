package logger

import "github.com/rs/zerolog"

func NewLogger(config *LoggerConfig) *zerolog.Logger {
	t_logger := zerolog.New(config.GetWriter()).Level(config.GetLevel()).With().Timestamp().Logger()
	return &t_logger
}
