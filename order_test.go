// Package examples checks what the post says about test order.
//
// examples/01-shared-state fails on purpose when TestSalePrice runs before
// TestFullPrice. The tests in this file build each example once, run it in
// many orders, and pass only if:
//
//   - example 01 passes in source order and fails in the other order;
//   - examples 02, 03 and 04 pass in every order.
//
// If someone "fixes" example 01, these tests fail.
package examples

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const (
	sharedState = "examples/01-shared-state"

	// failingSeed is a seed that "go test -shuffle=on" printed for a failed
	// run with Go 1.27. The slides and the README show it. If a new Go version
	// shuffles in a different way, run "go test -shuffle=on" on example 01
	// until it fails, and put the new seed here, in the README and in the
	// Makefile.
	failingSeed = "1797284190425706183"

	// seeds is how many shuffled orders each example runs in.
	seeds = 20
)

// The examples whose tests must pass in every order.
var fixed = []string{
	"examples/02-cleanup",
	"examples/03-no-shared-state",
	"examples/04-env-and-files",
}

// build compiles the tests of one example and returns the path of the binary.
// Building once is much faster than calling "go test" for each order.
func build(t *testing.T, dir string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "example.test")
	out, err := exec.Command("go", "test", "-c", "-o", bin, "./"+dir).CombinedOutput()
	if err != nil {
		t.Fatalf("build %s: %v\n%s", dir, err, out)
	}
	return bin
}

var started = regexp.MustCompile(`(?m)^=== RUN\s+(\S+)$`)

// run runs a test binary with extra flags. It returns the tests in the order
// they started, the full output, and whether every test passed.
func run(t *testing.T, bin, dir string, flags ...string) (order []string, out string, passed bool) {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"-test.v"}, flags...)...)
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	for _, match := range started.FindAllStringSubmatch(string(raw), -1) {
		order = append(order, match[1])
	}
	return order, string(raw), err == nil
}

func TestSharedStatePassesInSourceOrder(t *testing.T) {
	bin := build(t, sharedState)
	order, out, passed := run(t, bin, sharedState)
	if got := strings.Join(order, " "); got != "TestFullPrice TestSalePrice" {
		t.Fatalf("source order = %q, want TestFullPrice first", got)
	}
	if !passed {
		t.Errorf("the tests must pass in source order, got:\n%s", out)
	}
}

func TestSharedStateEachTestPassesAlone(t *testing.T) {
	bin := build(t, sharedState)
	for _, name := range []string{"TestFullPrice", "TestSalePrice"} {
		_, out, passed := run(t, bin, sharedState, "-test.run=^"+name+"$")
		if !passed {
			t.Errorf("%s must pass alone, got:\n%s", name, out)
		}
	}
}

func TestSharedStateFailsWhenSaleRunsFirst(t *testing.T) {
	bin := build(t, sharedState)
	orders := map[string]bool{}
	for seed := 1; seed <= seeds; seed++ {
		order, out, passed := run(t, bin, sharedState, "-test.shuffle="+strconv.Itoa(seed))
		orders[order[0]] = true
		switch order[0] {
		case "TestFullPrice":
			if !passed {
				t.Errorf("seed %d: TestFullPrice ran first, so the tests must pass, got:\n%s", seed, out)
			}
		case "TestSalePrice":
			if passed {
				t.Errorf("seed %d: TestSalePrice ran first, so TestFullPrice must fail", seed)
			}
			if !strings.Contains(out, "--- FAIL: TestFullPrice") || !strings.Contains(out, "got 50, want 100") {
				t.Errorf("seed %d: expected TestFullPrice to fail with %q, got:\n%s", seed, "got 50, want 100", out)
			}
		}
	}
	if len(orders) != 2 {
		t.Errorf("%d seeds gave only one order: %v", seeds, orders)
	}
}

func TestSharedStateFailsWithTheSeedOnTheSlides(t *testing.T) {
	bin := build(t, sharedState)
	// Run twice: the same seed must give the same order and the same result.
	for range 2 {
		order, out, passed := run(t, bin, sharedState, "-test.shuffle="+failingSeed)
		if order[0] != "TestSalePrice" || passed {
			t.Errorf("seed %s must run TestSalePrice first and fail, got:\n%s", failingSeed, out)
		}
		if !strings.Contains(out, "-test.shuffle "+failingSeed) {
			t.Errorf("expected the seed in the output, got:\n%s", out)
		}
	}
}

func TestFixedExamplesPassInEveryOrder(t *testing.T) {
	for _, dir := range fixed {
		t.Run(dir, func(t *testing.T) {
			bin := build(t, dir)
			first := map[string]bool{}
			for seed := 1; seed <= seeds; seed++ {
				order, out, passed := run(t, bin, dir, "-test.shuffle="+strconv.Itoa(seed))
				first[order[0]] = true
				if !passed {
					t.Errorf("seed %d: the tests must pass in every order, got:\n%s", seed, out)
				}
			}
			if len(first) < 2 {
				t.Errorf("%d seeds always started with the same test: %v", seeds, first)
			}
		})
	}
}
