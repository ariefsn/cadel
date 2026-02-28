package logger

import (
	"errors"
	"os"
	"runtime"

	"github.com/ariefsn/cadel/pkg/models"
	"github.com/getsentry/sentry-go"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
)

func sendToSentry(level sentry.Level, message string, err error, additionalInfo ...models.M) {
	// Skip if message is empty
	if message == "" {
		return
	}

	// Only send to Sentry in production or staging mode
	mode := os.Getenv("MODE")
	if mode == "PRODUCTION" || mode == "STAGING" {
		// Prepare Sentry options
		opt := SentrySendOptions{
			Level:   &level,
			Message: message,
			Error:   err,
		}

		// Capture stack trace for errors and fatal levels
		if level == sentry.LevelError || level == sentry.LevelFatal {
			buf := make([]byte, 1024*64)
			n := runtime.Stack(buf, false)
			opt.StackTrace = buf[:n]
		}

		// Add additional info if provided
		if len(additionalInfo) > 0 {
			opt.AdditionalInfo = additionalInfo[0]
		}

		// Send to Sentry
		SentrySend(opt)
	}
}

func InitLogger(sentryDsn, environment string) error {
	// Configure zerolog
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack

	// Configure console output for development
	if environment == "DEBUG" || environment == "DEVELOPMENT" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	// Initialize Sentry for production mode
	if environment == "PRODUCTION" || environment == "STAGING" {
		dsn := sentryDsn
		if dsn == "" {
			log.Warn().Msg("SENTRY_DSN not set, Sentry integration disabled")
			return errors.New("SENTRY_DSN not set")
		}

		err := InitSentry(dsn, environment)
		if err != nil {
			log.Error().Err(err).Msg("Failed to initialize Sentry")
		} else {
			log.Info().Str("environment", environment).Msg("Sentry initialized successfully")
		}
	}

	return nil
}

func toDict(m models.M) *zerolog.Event {
	res := zerolog.Dict()
	for k, v := range m {
	SWT:
		switch t := v.(type) {
		case string:
			res.Str(k, t)
			break SWT
		case int:
			res.Int(k, t)
			break SWT
		case int8:
			res.Int8(k, t)
			break SWT
		case int16:
			res.Int16(k, t)
			break SWT
		case int32:
			res.Int32(k, t)
			break SWT
		case int64:
			res.Int64(k, t)
			break SWT
		case bool:
			res.Bool(k, t)
			break SWT
		case float32:
			res.Float32(k, t)
			break SWT
		case float64:
			res.Float64(k, t)
			break SWT
		default:
			res.Interface(k, t)
			break SWT
		}
	}

	return res
}

func Info(message string, additionalInfo ...models.M) {
	l := log.Info()

	if len(additionalInfo) > 0 {
		l.Dict("additionalInfo", toDict(additionalInfo[0]))
	}

	l.Msg(message)

	sendToSentry(sentry.LevelInfo, message, nil, additionalInfo...)
}

func Warning(message string, additionalInfo ...models.M) {
	l := log.Warn()

	if len(additionalInfo) > 0 {
		l.Dict("additionalInfo", toDict(additionalInfo[0]))
	}

	l.Msg(message)

	sendToSentry(sentry.LevelWarning, message, nil, additionalInfo...)
}

func Error(err error, additionalInfo ...models.M) {
	l := log.Error().Stack()

	if len(additionalInfo) > 0 {
		l.Dict("additionalInfo", toDict(additionalInfo[0]))
	}

	l.Err(err).Msg("")

	if err != nil {
		sendToSentry(sentry.LevelError, err.Error(), err, additionalInfo...)
	}
}

func Fatal(err error, additionalInfo ...models.M) {
	l := log.Fatal().Stack()

	if len(additionalInfo) > 0 {
		l.Dict("additionalInfo", toDict(additionalInfo[0]))
	}

	l.Err(err).Msg("")

	if err != nil {
		sendToSentry(sentry.LevelFatal, err.Error(), err, additionalInfo...)
	}
}
