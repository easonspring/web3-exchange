// Package logger 日志工具，基于 zerolog 封装。
package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

var log zerolog.Logger

func Init(level, format, output string) {
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.InfoLevel
	}

	zerolog.TimeFieldFormat = time.RFC3339Nano

	var out = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: "2006-01-02 15:04:05.000"}
	if format == "json" {
		log = zerolog.New(os.Stdout).Level(lvl).With().Timestamp().Caller().Logger()
		return
	}
	if output != "" {
		f, err := os.OpenFile(output, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			out = zerolog.ConsoleWriter{Out: f, TimeFormat: "2006-01-02 15:04:05.000"}
		}
	}
	log = zerolog.New(out).Level(lvl).With().Timestamp().Caller().Logger()
}

func Info() *zerolog.Event   { return log.Info() }
func Warn() *zerolog.Event   { return log.Warn() }
func Error() *zerolog.Event  { return log.Error() }
func Debug() *zerolog.Event  { return log.Debug() }
func Fatal() *zerolog.Event  { return log.Fatal() }
