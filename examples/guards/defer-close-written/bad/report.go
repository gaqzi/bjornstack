// Package bad breaks languages/go.md err-check (catalog row
// b-defer-close-written, docs/guards/go-catalog.md): a bare defer
// f.Close() on a file it writes. On a full disk or a network file
// system the write can succeed into a buffer and fail only at Close,
// so SaveReport returns nil for a report that was never stored.
package bad

import (
	"fmt"
	"os"
)

// SaveReport writes body to path.
func SaveReport(path, body string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	defer f.Close()

	if _, err := f.WriteString(body); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// AppendLog adds line to the log at path.
func AppendLog(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	defer f.Close()

	_, err = fmt.Fprintln(f, line)
	return err
}
