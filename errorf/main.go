package main

import (
	"errors"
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
	logger.Error("unwrapped error example", "error", fmt.Errorf("an error occurred: %w", err))

	var unwrapped *customError
	if ok := errors.As(err, &unwrapped); ok {
		logger.Error("extracted unwrapped error", "error", unwrapped)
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
	err error
}

func (e *customError) Error() string {
	return e.msg
}

func (e *customError) Unwrap() error {
	return e.err
}
