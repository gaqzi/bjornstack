package a

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

func save() error { return errors.New("disk full") }

func logsAndReturns() error {
	err := save()
	slog.Error("save order", "err", err)
	return err // want `err is logged under the err attribute at line 14 and also returned: handle it once, log it or return it \(log-style\)`
}

func logsAndWraps() error {
	if err := save(); err != nil {
		slog.Error("save order", "err", err)
		return fmt.Errorf("save: %w", err) // want `err is logged under the err attribute at line 20 and also returned`
	}
	return nil
}

func logsWithAny(ctx context.Context, log *slog.Logger) error {
	err := save()
	log.ErrorContext(ctx, "save order", slog.Any("err", err))
	return err // want `err is logged under the err attribute at line 28 and also returned`
}

func logsWithLoggerMethod(log *slog.Logger) (int, error) {
	err := save()
	log.Warn("save order", "id", 7, "err", err)
	return 0, err // want `err is logged under the err attribute at line 34 and also returned`
}

func logsAndHandles() {
	if err := save(); err != nil {
		slog.Error("save order", "err", err)
	}
}

func returnsWithoutLogging() error {
	return fmt.Errorf("save: %w", save())
}

func returnsAnotherError() error {
	err := save()
	slog.Error("save order", "err", err)
	other := errors.New("retry later")
	return other
}

func wrapsWithV() error {
	err := save()
	slog.Error("save order", "err", err)
	return fmt.Errorf("save: %v", err)
}

func logsUnderOtherKey() error {
	err := save()
	slog.Error("save order", "error", err)
	return err
}

func literalIsItsOwnFunction() error {
	err := save()
	go func() {
		slog.Error("save order", "err", err)
	}()
	return err
}
