// Package testsetup starts the system the black-box tests drive, the
// orders command over one state directory, and builds what they send
// it. It imports no other package of the module.
package testsetup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Shop is the built orders command and the state its runs share.
type Shop struct{ binary, state string }

// Start builds the orders command once, for TestMain; stop removes it
// and its state. It is called from a package in internal/test.
func Start(ctx context.Context) (shop *Shop, stop func() error, err error) {
	dir, err := os.MkdirTemp("", "orders")
	if err != nil {
		return nil, nil, fmt.Errorf("make the shop's directory: %w", err)
	}
	stop = func() error { return os.RemoveAll(dir) }
	shop = &Shop{binary: filepath.Join(dir, "orders"), state: filepath.Join(dir, "state")}
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", shop.binary, "../../cmd/orders").CombinedOutput(); err != nil {
		return nil, nil, errors.Join(fmt.Errorf("build orders: %s: %w", out, err), stop())
	}
	return shop, stop, nil
}

// Create runs orders create.
func (s *Shop) Create(ctx context.Context, r Request) error {
	_, err := s.run(ctx, "create", r.Tenant, r.ID, strconv.FormatInt(r.Cents, 10))
	return err
}

// Count runs orders count.
func (s *Shop) Count(ctx context.Context, tenant string) (int, error) {
	out, err := s.run(ctx, "count", tenant)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 0, fmt.Errorf("read the count: %w", err)
	}
	return n, nil
}

func (s *Shop) run(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, s.binary, append([]string{s.state}, args...)...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("orders %s: %s: %w", args[0], out, err)
	}
	return string(out), nil
}
