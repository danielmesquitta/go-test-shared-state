// These two tests fail on purpose in one order (slides 01 to 06).
//
// TestSalePrice sets sale to true and never puts it back. If it runs before
// TestFullPrice, TestFullPrice fails with "got 50, want 100".
//
// To fix it, see examples/02-cleanup and examples/03-no-shared-state.
package pricing

import "testing"

func TestFullPrice(t *testing.T) {
	if got := Price(100); got != 100 {
		t.Errorf("got %d, want 100", got)
	}
}

func TestSalePrice(t *testing.T) {
	sale = true
	if got := Price(100); got != 50 {
		t.Errorf("got %d, want 50", got)
	}
}
