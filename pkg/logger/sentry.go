package logger

import (
	"time"

	"github.com/ariefsn/cadel/pkg/models"
	"github.com/getsentry/sentry-go"
)

func InitSentry(dsn, environment string) error {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:         dsn,
		Environment: environment,
	})

	return err
}

type SentrySendOptions struct {
	Level          *sentry.Level
	Message        string
	Service        string
	Function       string
	AdditionalInfo models.M
	Error          error
	StackTrace     []byte
}

func SentrySend(opt SentrySendOptions) {
	// Skip if message is empty or Sentry is not initialized
	if opt.Message == "" {
		return
	}

	// Set default level if not provided
	level := sentry.LevelDebug
	if opt.Level != nil {
		level = *opt.Level
	}

	sentry.ConfigureScope(func(scope *sentry.Scope) {
		// Set the error level
		scope.SetLevel(level)

		// Create details map with service and function info
		details := models.M{}
		if opt.Service != "" {
			details["service"] = opt.Service
		}
		if opt.Function != "" {
			details["function"] = opt.Function
		}

		// Add stack trace if provided
		if len(opt.StackTrace) > 0 {
			details["stackTrace"] = string(opt.StackTrace)
		}

		// Add additional info if provided
		if len(opt.AdditionalInfo) > 0 {
			for k, v := range opt.AdditionalInfo {
				details[k] = v
			}
		}

		// Only set context if we have details
		if len(details) > 0 {
			scope.SetContext("Details", details)
		}
	})

	// Send error or message to Sentry
	if opt.Error != nil {
		sentry.CaptureException(opt.Error)
	} else {
		sentry.CaptureMessage(opt.Message)
	}

	// Flush events in case of fatal errors
	if opt.Level != nil && *opt.Level == sentry.LevelFatal {
		// Use a 2 second timeout for flushing events
		sentry.Flush(2 * time.Second)
	}
}
