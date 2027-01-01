# 💩 poop

The idea of chained or wrapped errors in Go have been around for a long time and have been in the standard library since Go 1.13. However, there seems to be some reluctance in the standard library to capturing caller information. But caller information is kind of awesome. This library is a chained error library with no such hesitation.

## Status

Alpha, First Draft, Used by me and me only ... for now.

## Installation

The library requires Go 1.24.1 or later.

```bash
go get github.com/kellegous/poop@latest
```

## Usage

Most common use is to simply capture the current caller and wrap an error that was produced by another call.

```go
if err != nil {
	return poop.Chain(err)
}
```

Use `WithMessage` to add a literal message or `WithMessagef` to format one.
`ChainWith` and `ChainWithf` are also available for message-only calls.

```go
if err != nil {
	return poop.Chain(err, poop.WithMessagef("unable to fetch object id=%d", id))
}
```

Use `WithSkippedFrames(1)` in a wrapper to capture the wrapper’s caller.
You can combine it with a message option in the same call.

`ChainVal` wraps the error and passes the accompanying value through unchanged.
For example, in a function returning `(*Object, error)`, you can write
`return poop.ChainVal(fetchObject(id))` when `fetchObject` returns the same types.
`Fling`, `FlingVal`, `FlingWith`, and `FlingWithf` have the same behavior as
their respective `Chain` counterparts.

### Reporting fatal errors

By default, `HitFan` reports the error to stderr and exits with status 1.

```go
if err != nil {
	poop.HitFan(err)
}
```

![default reporter output](img/hit-fan-example.svg)

Run `go run ./examples/hitfan` to see how the default reporter displays
four kinds of error chains. The example passes a no-op terminator to
`HitFan` through `UsingTerminator` so it can print all four reports in one run.

### Structured logging with `log/slog`

Use `ChainAttr` to add caller locations and messages from the error chain to a
log record.

```go
logger.Error("request failed", "error", err, poop.ChainAttr("chain", err))
```

The text handler renders the chain as an arrow-separated string, and the JSON
handler renders it as an array of objects with `location` and `message` fields
when present. `ChainAttr` omits the attribute for nil errors and errors whose
unwrap chain contains no `*poop.ChainedError`. Use `ChainValue` when you need
the lazy `slog.Value` directly. Both accept `ChainValueWithLocationFormatter`
to customize caller locations.

Run `go run ./examples/slog` to see both output formats.

## Development

Run `make test` to test the library and compile the examples, `make lint` to
run `golangci-lint`, and `make fmt` to apply `goimports`. The default `make`
target runs all three.

`golangci-lint` and `goimports` are managed in the separate `tools` module.
The lint and formatting targets use the Go toolchain specified in
[`tools/go.mod`](tools/go.mod).
