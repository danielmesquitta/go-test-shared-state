// Package pricing has a bug on purpose: its tests share the variable sale.
//
// The tests pass in source order and fail when TestSalePrice runs first.
// See the README, section "Intentional errors".
package pricing

// sale is a package variable. Every test in this package reads and writes
// the same one.
var sale bool

// Price returns the price in cents. During a sale, everything is half price.
func Price(cents int) int {
	if sale {
		return cents / 2
	}
	return cents
}
