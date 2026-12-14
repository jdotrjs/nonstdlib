package nscontext

import (
	"context"
	"log/slog"

	"github.com/jdotrjs/nonstdlib/ctxkey"
)

var loggerCtxKey = ctxkey.New[*slog.Logger]("logger")

func GetLogger(ctx context.Context) *slog.Logger {
	logger, ok := loggerCtxKey.Get(ctx)
	if !ok {
		return slog.Default()
	}
	return logger
}

func SetLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return loggerCtxKey.Set(ctx, logger)
}
