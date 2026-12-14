# Why your Go test fails only in CI

[![CI](https://github.com/danielmesquitta/go-test-shared-state/actions/workflows/ci.yml/badge.svg)](https://github.com/danielmesquitta/go-test-shared-state/actions/workflows/ci.yml)

## What this shows

Two Go tests share one package variable. They pass in source order, which is
the default order of `go test`. They fail when the order changes, for example
when CI runs `go test -shuffle=on`.

This repository shows the bug, how to replay the failing order with the seed
that Go prints, and two ways to fix the tests.

## Requirements

- Go 1.27 or later. I tested with `go1.27.5` on Linux.
- `make` is optional. The section "Check everything" lists the same steps
  without it.

## Run an example

```sh
git clone https://github.com/danielmesquitta/go-test-shared-state.git
cd go-test-shared-state
go test -count=1 ./examples/01-shared-state
```

The tests pass, because Go runs them in source order:

```text
ok  	github.com/danielmesquitta/go-test-shared-state/examples/01-shared-state	0.002s
```

`-count=1` tells Go to run the tests again and not reuse a cached result.

Now run the same tests in the order that failed. The long number is a seed:
it selects one order. See "Intentional errors" below.

```sh
go test -count=1 -shuffle=1797284190425706183 ./examples/01-shared-state
```

## The examples

Each example is a small package with its tests. Run one with
`go test -count=1 -shuffle=on ./examples/<name>`.

| Example | Slide | What it shows |
| --- | --- | --- |
| `examples/01-shared-state` | 01 to 06 | Two tests share the package variable `sale`. They fail when `TestSalePrice` runs first. |
| `examples/02-cleanup` | 07 | `TestSalePrice` puts the old value back with `t.Cleanup`. The tests pass in every order. |
| `examples/03-no-shared-state` | 08 | No package variable. Each test builds its own `Shop`, so the tests can also run in parallel. |
| `examples/04-env-and-files` | 09 | `t.Setenv` restores an environment variable. `t.TempDir` gives each test its own folder. |

`order_test.go` checks all of this. It builds each example once and runs it in
20 shuffled orders. Example 01 must fail when `TestSalePrice` runs first and
pass in the other order. Examples 02, 03 and 04 must pass in every order.

## Intentional errors

| File | Slide | Why it fails | Expected error |
| --- | --- | --- | --- |
| `examples/01-shared-state/price_test.go` | 01 to 06 | `TestSalePrice` sets `sale` to `true` and never puts it back. If it runs first, `TestFullPrice` gets half the price. | `--- FAIL: TestFullPrice` with `got 50, want 100` |

This failure happens only in one order, so `go test ./...` still passes. To see
the failure, give Go the seed of a failing order:

```sh
go test -count=1 -shuffle=1797284190425706183 ./examples/01-shared-state
```

```text
-test.shuffle 1797284190425706183
--- FAIL: TestFullPrice (0.00s)
    price_test.go:13: got 50, want 100
FAIL
FAIL	github.com/danielmesquitta/go-test-shared-state/examples/01-shared-state	0.002s
FAIL
```

With `-shuffle=on`, Go picks a new seed for each run. About half of the runs
fail, and each failed run prints its seed in the first line.

Each test passes when it runs alone:

```sh
go test -count=1 -run '^TestFullPrice$' ./examples/01-shared-state
```

## Check everything

```sh
make check
```

The same steps without `make`:

```sh
test -z "$(gofmt -l .)"
go vet ./...
go test -count=1 ./...
go test -count=1 -shuffle=on ./examples/02-cleanup ./examples/03-no-shared-state ./examples/04-env-and-files
```

`make check` also runs example 01 with the failing seed and expects it to fail.

## Sources

- [Testing flags of the `go` command, including `-shuffle`](https://pkg.go.dev/cmd/go#hdr-Testing_flags)
- [`testing.T.Cleanup`](https://pkg.go.dev/testing#T.Cleanup)
- [`testing.T.Setenv`](https://pkg.go.dev/testing#T.Setenv)
- [`testing.T.TempDir`](https://pkg.go.dev/testing#T.TempDir)

## License

[MIT](LICENSE)
