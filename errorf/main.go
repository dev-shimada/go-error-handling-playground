package main

import (
	"fmt"
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}))

	// サンプル：エラー発生
	err := doSomething()
	if err != nil {
		logger.Error("operation failed", "error", err)
	}
}

func doSomething() error {
	err := doSubTask()
	if err != nil {
		return fmt.Errorf("doSomething failed: %w", err)
	}
	return nil
}

func doSubTask() error {
	return &customError{msg: "something went wrong"}
}

type customError struct {
	msg string
}

func (e *customError) Error() string {
	return e.msg
}
