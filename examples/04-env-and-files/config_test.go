package config

import "testing"

func TestProdEnv(t *testing.T) {
	// t.Setenv puts the old value back when the test ends.
	t.Setenv("SHOP_ENV", "prod")

	if got := Env(); got != "prod" {
		t.Errorf("got %q, want %q", got, "prod")
	}
}

func TestDefaultEnv(t *testing.T) {
	if got := Env(); got != "dev" {
		t.Errorf("got %q, want %q", got, "dev")
	}
}

func TestSaveReport(t *testing.T) {
	// t.TempDir gives this test its own folder and removes it at the end.
	dir := t.TempDir()

	if err := SaveReport(dir, "3 orders"); err != nil {
		t.Fatal(err)
	}
	if !HasReport(dir) {
		t.Error("report.txt is missing")
	}
}

func TestNoReportYet(t *testing.T) {
	dir := t.TempDir()

	if HasReport(dir) {
		t.Error("found report.txt from another test")
	}
}
