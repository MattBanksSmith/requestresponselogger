package logger

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
)

type Severity int

func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "ERROR"
	case SeverityWarning:
		return "WARN"
	case SeverityInfo:
		return "INFO"
	case SeverityDebug:
		return "DEBUG"
	default:
		return "UNKNOWN"
	}
}

const (
	// Todo export?
	SeverityFatal Severity = iota
	SeverityError
	SeverityWarning
	SeverityInfo
	SeverityDebug
)

type Config struct {
	// Verbosity is the importance of a log
	Verbosity int
	// MaskFunc is checked on every key generated and masks the value
	MaskFunc func(key string, value any) any
	// Writer is where logs are written to
	Writer io.Writer
	// MetaData contains information that is added onto every log. E.g. service name
	MetaData map[string]any
}

func (c *Config) validate() error {
	if c.Verbosity < 0 {
		return errors.New("verbosity must be greater than zero")
	}
	if c.Writer == nil {
		return errors.New("writer must be specified")
	}
	return nil
}

type Logger struct {
	logger    *slog.Logger
	verbosity int
	metaData  []slog.Attr
}

var (
	defaultLogger *Logger
	once          sync.Once
)

func Setup(config Config) {
	if err := config.validate(); err != nil {
		panic(err)
	}
	
	once.Do(func() {
		defaultLogger = NewLogger(config)
	})
}

func getLogger() *Logger {
	if defaultLogger == nil {
		panic("Setup() must be called before logger is used")
	}
	return defaultLogger
}

func NewLogger(config Config) *Logger {
	metaData := make([]slog.Attr, 0, len(config.MetaData))
	for k, v := range config.MetaData {
		metaData = append(metaData, slog.Any(k, v))
	}

	handlerOpts := slog.HandlerOptions{}

	if config.MaskFunc != nil {
		handlerOpts.ReplaceAttr = func(groups []string, a slog.Attr) slog.Attr {
			return slog.Any(a.Key, config.MaskFunc(a.Key, a.Value.Any()))
		}
	}

	return &Logger{
		logger:    slog.New(slog.NewTextHandler(config.Writer, &handlerOpts)),
		verbosity: config.Verbosity,
		metaData:  metaData,
	}
}

func (l *Logger) msg(ctx context.Context, verbosity int, severity Severity, msg string, fields ...any) {
	if verbosity < l.verbosity {
		return
	}
	attrs := make([]slog.Attr, 0, len(fields)/2+4)

	for i := 0; i < len(fields); i += 2 {
		if i+1 >= len(fields) {
			// todo odd number of fields, should we skip or put in arbitrary key/value?
			break
		}
		key, ok := fields[i].(string)
		if !ok {
			// todo enforce string keys only, do we want to skip? Panic?
			continue
		}
		attrs = append(attrs, slog.Any(key, fields[i+1]))
	}
	attrs = append(attrs, l.metaData...)
	attrs = append(attrs,
		slog.String("severity", severity.String()),
		slog.String("msg", msg),
	)

	attrs = append(attrs, LabelsFromContext(ctx)...)

	// Arbitrarily call InfoContext — severity is in attrs
	l.logger.InfoContext(ctx, msg, attrs)
}

func Fatal(ctx context.Context, verbosity int, msg string, fields ...any) {
	getLogger().msg(ctx, verbosity, SeverityFatal, msg, fields)
}
