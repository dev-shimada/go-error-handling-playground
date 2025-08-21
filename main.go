package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/pkg/errors"
)

func replaceAttr(groups []string, a slog.Attr) slog.Attr {
	if a.Value.Kind() == slog.KindAny {
		if err, ok := a.Value.Any().(error); ok {
			return slog.Group(a.Key,
				slog.String("msg", err.Error()),
				slog.String("trace", fmt.Sprintf("%+v", err)),
			)
		}
	}
	return a
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:       slog.LevelDebug,
		ReplaceAttr: replaceAttr,
	}))

	ctx := context.Background()

	// サンプル：エラー発生
	err := doSomething()
	if err != nil {
		logger.ErrorContext(ctx, "operation failed", slog.Any("error", err))
	}
}

func doSomething() error {
	err := doSubTask()
	if err != nil {
		return errors.Wrap(err, "doSomething failed")
	}
	return nil
}

func doSubTask() error {
	return errors.New("something went wrong")
}

