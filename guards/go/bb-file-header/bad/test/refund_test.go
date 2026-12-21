package test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/bb-file-header/bad/cart"
)

// Rule: languages/go.md bb-file-header, catalog b-bb-file-header. This
// file has no header: a reader cannot tell where the refund cases went
// or why only one is here.
func TestRefund_Total(t *testing.T) {
	got := cart.Total(-500)

	if got != -500 {
		t.Errorf("expected total -500, got %d", got)
	}
}
