// Rule: languages/go.md bb-file-header, catalog b-bb-file-header. This
// comment touches the package clause, so Go parses it as the doc
// comment of package test rather than as a note on this file.
package test

import (
	"testing"

	"example.com/guards/bb-file-header/bad/cart"
)

func TestCheckout_Total(t *testing.T) {
	got := cart.Total(500, 250)

	if got != 750 {
		t.Errorf("expected total 750, got %d", got)
	}
}
