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
| any_boxing | 4 | 73 | 18.2x |
| binary_trees | 4 | 77 | 19.2x |
| equal_iface | 5 | 44 | 8.8x |
| fannkuch | 3 | 30 | 10.0x |
| fib | 6 | 41 | 6.8x |
| json_roundtrip | 48 | 312 | 6.5x |
| mandelbrot | 11 | 51 | 4.6x |
| map_insert | 15 | 61 | 4.1x |
| nbody | 10 | 129 | 12.9x |
| slice_sort | 17 | 146 | 8.6x |
| spectral_norm | 16 | 220 | 13.8x |
| string_builder | 19 | 131 | 6.9x |
| struct_sum | 4 | 89 | 22.2x |

the small ones are mostly node startup (tens of ms) plus the runtime bundle, so the ratio there says nothing about the loop. the big numeric and struct heavy ones are the real picture. numbers vary a few ms from run to run, so dont read much into a ratio under 10x or into the small ones.

## where the time goes

its the runtime, not parsing. stuff that shows up in every profile:

- **pointers are proxies.** a go pointer to a variable or to a slice element is a js `Proxy` and every read goes through a trap. that includes `&T{...}` and `&x` of a struct, a linked list node is a proxy around the struct and a loop over 300k of them takes about 800 ms (go: 17 ms). a pointer receiver sees the struct itself, but anything that stores or passes the address gets the proxy. `b := &bodies[i]` used to be one too, which made `nbody` 215x slower than go. now the compiler skips the proxy when it can see the element cant be replaced while `b` is in use (see below). anything it cant prove keeps the proxy.
- **integers are checked.** `int`, `int64`, `uint64` and friends go through helpers like `go2jsWideAdd` so overflow stays exact. most of the time it stays in doubles and never touches `BigInt`, but its still a function call.
- **goroutines are generators.** a goroutine yields everywhere it could wait. even a program with no goroutines pays for the generator around `main`.
- **maps are `Map`s with go's ordering rules.** go randomizes iteration, so we collect and sort per range loop. costs something.

## what got better

- `b := &s[i]` where `b` is only used for its fields, and the rest of the block has no call (except conversions, `len`/`cap`/`min`/`max` and `math` functions), no store into an element or through a pointer, no closure, no channel op, no `go`/`defer`/`goto` and no loop that can wait on another goroutine, is now the struct itself instead of a proxy. `nbody` went from 1936 ms to about 130 ms. pass it to a function or call a method on it and you get the proxy again, which is slower but always right.
- adding, subtracting and multiplying `int`, `int64`, `uint` and `uint64` stays plain number math whenever the answer is a whole number a double holds exactly (it was only up to 32 bits before). sums that pass 2^31 no longer take the slow path.
- `go2jsIndexPtr` doesnt build a new slice description for every element of a plain array or typed array anymore. way less garbage in inner loops.
- an element pointer's getter and setter are marked direct, so reading through it skips the generator check a computed pointer needs.

- `for i := 0; i < n; i++` is a plain `++` when the counter starts at a small constant and the body never assigns it or takes its address.
- a struct literal with no calls in it is built by assigning into the new object instead of through `Object.assign`.
- nil checks and generator checks used to ask a pointer proxy for a property, which the proxy forwards to what it points at, and on down a chain of pointers. one `x == nil` on a list of n pointers cost n hops. that is why go's `peano` test took over 100 s, it takes about 2 s now (with `-stack`).

none of that changes what a pointer, an index or an overflow means.

## not done yet

making `&T{...}` the struct itself would fix the linked list case (51 ms in a quick try) but it breaks 12 tests. an interface holding a pointer, `%v` of one, `reflect` and type switches all tell a pointer from a value by the proxy, so the pointer-ness has to live somewhere else first. thats the next big change here, and it needs care.

## what this doesnt say

this is not a claim that go2js is fast and none of it applies to your machine. nothing here compares generated code to hand written js, and compile time isnt measured. the corpus and the real-library labs check parity, not speed.
