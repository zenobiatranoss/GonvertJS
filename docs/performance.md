# performance

go2js turns go into javascript and runs it on node. its not a native compiler, so dont expect native speed. the numbers below are wall-clock times for whole programs, measured from outside so nothing depends on `time.Now`. both columns include process startup.

to run it yourself:

```sh
go build -o bin/go2js ./cmd/go2js
GO2JS=bin/go2js ./bench/time.sh
```

every program in `bench/` gets built once with the go toolchain (the native baseline) and once with go2js, then run on node. if something takes longer than `TIMEOUT` seconds (120 by default) it just says timeout instead of a number.

## current numbers

linux, amd64, node 22, go 1.24. same run made both columns.

| benchmark | go (ms) | go2js+node (ms) | ratio |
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

the small ones are mostly node startup (tens of ms) plus the runtime bundle, so the ratio there says nothing about the loop. the big numeric and struct heavy ones are the real picture, and yeah nbody is bad.

## where the time goes

its the runtime, not parsing. stuff that shows up in every profile:

- **pointers are proxies.** a go pointer is a js `Proxy` and every read goes through a trap. taking the address of a slice element caches one proxy per element, but reading and writing fields through it still hits a trap each time. thats why `nbody` (tight loop over a few structs in a slice) is the slowest by far.
- **integers are checked.** `int`, `int64`, `uint64` and friends go through helpers like `go2jsWideAdd` so overflow stays exact. most of the time it stays in doubles and never touches `BigInt`, but its still a function call.
- **goroutines are generators.** a goroutine yields everywhere it could wait. even a program with no goroutines pays for the generator around `main`.
- **maps are `Map`s with go's ordering rules.** go randomizes iteration, so we collect and sort per range loop. costs something.

## what got better

- `go2jsIndexPtr` doesnt build a new slice description for every element of a plain array or typed array anymore. way less garbage in inner loops.
- an element pointer's getter and setter are marked direct, so reading through it skips the generator check a computed pointer needs.

none of that changes what a pointer, an index or an overflow means.

## what this doesnt say

this is not a claim that go2js is fast and none of it applies to your machine. nothing here compares generated code to hand written js, and compile time isnt measured. the corpus and the real-library labs check parity, not speed.
