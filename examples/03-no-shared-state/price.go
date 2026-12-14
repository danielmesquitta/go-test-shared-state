// Package pricing has no package variable. Each caller builds its own Shop,
// so the tests share nothing and pass in any order (slide 08).
package pricing

// Shop holds the settings that Price needs.
type Shop struct {
	Sale bool
}

// Price returns the price in cents. During a sale, everything is half price.
func (s Shop) Price(cents int) int {
	if s.Sale {
		return cents / 2
	}
	return cents
}
