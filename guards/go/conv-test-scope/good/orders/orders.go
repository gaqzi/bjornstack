// Package orders stores orders per tenant in a directory, which stands
// in for the shared infrastructure a black-box suite runs against.
package orders

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

// ErrExists is returned when an order id is taken in the tenant.
var ErrExists = errors.New("order exists")

// Order is one order.
type Order struct {
	Tenant string
	ID     string
	Cents  int64
}

// Store holds orders for every tenant, one file per order. It is safe
// for concurrent use, also by several processes.
type Store struct{ Dir string }

// Create stores o, or returns ErrExists when its id is taken.
func (s Store) Create(o Order) error {
	dir, err := s.tenantDir(o.Tenant)
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	// The id is not trusted: a root refuses one that leads out of the
	// tenant's directory, which joining the paths would follow.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	defer func() { _ = root.Close() }()
	f, err := root.OpenFile(o.ID, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return ErrExists
	}
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	_, err = f.WriteString(strconv.FormatInt(o.Cents, 10))
	if err := errors.Join(err, f.Close()); err != nil {
		return fmt.Errorf("write order: %w", err)
	}
	return nil
}

// Count returns the number of orders in tenant.
func (s Store) Count(tenant string) (int, error) {
	dir, err := s.tenantDir(tenant)
	if err != nil {
		return 0, fmt.Errorf("count orders: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("count orders: %w", err)
	}
	defer func() { _ = root.Close() }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return 0, fmt.Errorf("count orders of %q: %w", tenant, err)
	}
	return len(entries), nil
}

// tenantDir returns the directory of tenant. The tenant is not trusted
// and names the root itself, so it must be one path element: "..", "." or
// "a/b" would put the root somewhere else.
func (s Store) tenantDir(tenant string) (string, error) {
	if tenant == "." || tenant != filepath.Base(tenant) || !filepath.IsLocal(tenant) {
		return "", fmt.Errorf("tenant %q is not a single path element", tenant)
	}
	return filepath.Join(s.Dir, tenant), nil
}
