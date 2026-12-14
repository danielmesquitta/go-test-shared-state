// Package config shows two more kinds of shared state: environment variables
// and files (slide 09).
package config

import (
	"os"
	"path/filepath"
)

// Env returns the name of the environment. The default is "dev".
func Env() string {
	if env := os.Getenv("SHOP_ENV"); env != "" {
		return env
	}
	return "dev"
}

// SaveReport writes report.txt in dir.
func SaveReport(dir, text string) error {
	return os.WriteFile(filepath.Join(dir, "report.txt"), []byte(text), 0o644)
}

// HasReport reports whether dir contains report.txt.
func HasReport(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "report.txt"))
	return err == nil
}
