# Performance

go2js compiles Go to JavaScript and runs it on Node. It is not a native
compiler, and the numbers below say so plainly. They are wall-clock times for
whole programs, measured from outside the program so that nothing depends on
`time.Now`, and they include process start-up in both columns.

Reproduce them with:

```sh
go build -o bin/go2js ./cmd/go2js
GO2JS=bin/go2js ./bench/time.sh
```

Each program under `bench/` is built once with the Go toolchain (the native
baseline) and once with go2js, then run on Node. A program that takes longer
than `TIMEOUT` seconds (120 by default) is reported as a timeout rather than a
number.

## Current snapshot

Machine: Linux, amd64, Node 22, Go 1.24. The same run produced both columns.

| Benchmark | Go (ms) | go2js+node (ms) | Ratio |
|---|---:|---:|---:|
| any_boxing | 2 | 73 | 36.5x |
| binary_trees | 2 | 72 | 36.0x |
| equal_iface | 3 | 51 | 17.0x |
| fannkuch | 2 | 34 | 17.0x |
| fib | 5 | 54 | 10.8x |
| json_roundtrip | 60 | 563 | 9.4x |
| mandelbrot | 15 | 59 | 3.9x |
| map_insert | 9 | 70 | 7.8x |
| nbody | 9 | 1936 | 215.1x |
| slice_sort | 15 | 209 | 13.9x |
| spectral_norm | 20 | 258 | 12.9x |
| string_builder | 8 | 130 | 16.2x |
| struct_sum | 3 | 154 | 51.3x |

Small programs are dominated by Node's start-up (tens of milliseconds) and by
the runtime bundle, so their ratios are not a measure of the loop itself. The
large numeric and structure-heavy programs are.

## Where the time goes

The cost is in the runtime, not in the parsing of the source. The pieces that
show up again and again in profiles:

- **Pointers are proxies.** A Go pointer is a JavaScript `Proxy` whose getter
  reads the value behind it. Taking the address of a slice element caches one
  proxy per element, but reading and writing fields through it still crosses a
  trap for every access. This is why `nbody`, which is a tight loop over a
  handful of structs held in a slice, is the slowest entry by a wide margin.
- **Integers are checked.** `int`, `int64`, `uint64` and the other fixed-width
  kinds go through helpers such as `go2jsWideAdd` so that an operation that
  overflows a double stays exact. The common case is answered in doubles and
  never reaches `BigInt`, but the check is still a call.
- **Goroutines are generators.** A goroutine is a generator that yields at
  every point where it could wait. A program that never starts one still pays
  for the generator wrapper around `main`.
- **Maps are `Map`s with Go's ordering rules.** Iteration is collected and
  sorted where Go would randomise, which is a cost per range loop over a map.

## What was improved

- `go2jsIndexPtr` no longer builds a fresh slice description for every element
  of a plain array or typed array, which removed a large amount of garbage from
  inner loops.
- An element pointer's getter and setter are marked direct, so a read through
  the pointer does not run the generator check that a computed pointer needs.

These are correctness-preserving changes; the meaning of a pointer, an index
or an overflow is unchanged.

## What is not claimed

This is not a claim that go2js is fast, and no number here is a promise about
another machine. Nothing in the table compares generated code with hand-written
JavaScript, and nothing measures compile time. The corpus and the real-library
labs measure parity, not speed.
