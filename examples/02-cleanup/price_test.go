package pricing

import "testing"

func TestFullPrice(t *testing.T) {
	if got := Price(100); got != 100 {
		t.Errorf("got %d, want 100", got)
	}
}

func TestSalePrice(t *testing.T) {
	old := sale
	sale = true
	// Go calls this function when the test ends, so the next test sees
	// the old value again.
	t.Cleanup(func() { sale = old })

	if got := Price(100); got != 50 {
		t.Errorf("got %d, want 50", got)
	}
}
