// Package pricing still has the shared variable sale. Its tests put the old
// value back with t.Cleanup, so they pass in any order (slide 07).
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
