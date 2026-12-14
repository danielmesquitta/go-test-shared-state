package pricing

import "testing"

func TestFullPrice(t *testing.T) {
	// The tests share nothing, so they can also run at the same time.
	t.Parallel()

	shop := Shop{}
	if got := shop.Price(100); got != 100 {
		t.Errorf("got %d, want 100", got)
	}
}

func TestSalePrice(t *testing.T) {
	t.Parallel()

	shop := Shop{Sale: true}
	if got := shop.Price(100); got != 50 {
		t.Errorf("got %d, want 50", got)
	}
}
