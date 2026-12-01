package loggerutils

import (
	"context"

	"github.com/rs/zerolog"
	"github.com/teadove/teasutils/serviceutils/settingsutils"
)

func AddLoggerToCtx(ctx context.Context) context.Context {
	settings := settingsutils.ServiceSettings.Log
	logger := makeLogger(settings.Level, settings.Factory)

	return logger.WithContext(ctx)
}

// WithValue returns a context whose logger carries the given key/value string
// fields. kv is read in pairs; a trailing unpaired element is ignored.
func WithValue(ctx context.Context, kv ...string) context.Context {
	logger := zerolog.Ctx(ctx).With()
	for idx := 0; idx < len(kv)-1; idx += 2 {
		logger = logger.Str(kv[idx], kv[idx+1])
	}

	return logger.Ctx(ctx).Logger().WithContext(ctx)
}

type loggerCtxKey string

// WithReadableValue adds key/value to the logger (like WithValue) and also
// stores it on the context so it can be retrieved later with ReadValue.
func WithReadableValue(ctx context.Context, key string, value string) context.Context {
	return WithValue(context.WithValue(ctx, loggerCtxKey(key), value), key, value)
}

// ReadValue returns the value stored by WithReadableValue for key, or "" if
// absent. It panics if a value is present but is not a string.
func ReadValue(ctx context.Context, key string) string {
	v := ctx.Value(loggerCtxKey(key))
	if v == nil {
		return ""
	}

	res, ok := v.(string)
	if !ok {
		panic("value is not a string")
	}

	return res
}
