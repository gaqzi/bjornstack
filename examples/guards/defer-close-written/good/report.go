// Package good follows languages/go.md err-check (catalog row
// b-defer-close-written, docs/guards/go-catalog.md): a written file is
// closed on the success path, or in a deferred function that returns
// the error; a bare defer f.Close() is kept for a file only read.
package good

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// SaveReport writes body to path.
func SaveReport(path, body string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	if _, err := f.WriteString(body); err != nil {
		return errors.Join(fmt.Errorf("write report: %w", err), f.Close())
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close report: %w", err)
	}
	return nil
}

// AppendLog adds line to the log at path.
func AppendLog(path, line string) (err error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close log: %w", cerr)
		}
	}()

	_, err = fmt.Fprintln(f, line)
	return err
}

// ReadReport returns the report at path. The file is only read, so a
// bare deferred Close loses nothing.
func ReadReport(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open report: %w", err)
	}
	defer f.Close()

	body, err := io.ReadAll(f)
	if err != nil {
		return "", fmt.Errorf("read report: %w", err)
	}
	return string(body), nil
}
