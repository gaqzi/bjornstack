// Package file keeps orders as JSON files in a directory. It is the
// edge to the file system, so it formats file-system errors with %v
// (languages/go.md err-wrap-verb).
//
//bs:edge
package file

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
)

// Repository keeps each order in <dir>/<id>.json.
type Repository struct{ Dir string }

// Save stores o, replacing an order with the same ID.
func (r Repository) Save(o order.Order) error {
	b, err := json.Marshal(o)
	if err != nil {
		return fmt.Errorf("save %s: %v", o.ID, err)
	}
	return os.WriteFile(filepath.Join(r.Dir, o.ID+".json"), b, 0o600)
}

// Get returns the order with the id, or order.ErrNotFound.
func (r Repository) Get(id string) (order.Order, error) {
	b, err := os.ReadFile(filepath.Join(r.Dir, id+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return order.Order{}, fmt.Errorf("get %s: %w", id, order.ErrNotFound)
	}
	if err != nil {
		return order.Order{}, fmt.Errorf("get %s: %v", id, err)
	}
	var o order.Order
	if err := json.Unmarshal(b, &o); err != nil {
		return order.Order{}, fmt.Errorf("get %s: %v", id, err)
	}
	return o, nil
}

// Notifier appends a line per order to a file.
type Notifier struct{ Path string }

// Notify appends o's ID to the file.
func (n Notifier) Notify(o order.Order) error {
	f, err := os.OpenFile(n.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("notify %s: %v", o.ID, err)
	}
	if _, err := fmt.Fprintln(f, o.ID); err != nil {
		return errors.Join(fmt.Errorf("notify %s: %v", o.ID, err), f.Close())
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("notify %s: %v", o.ID, err)
	}
	return nil
}
