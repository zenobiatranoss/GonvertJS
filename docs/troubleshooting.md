# troubleshooting

stuff people actually run into.

## tests fail and i didnt change anything

the parity tests run `go run` and `node`. if `node` isnt on your `PATH` every parity test fails with an error about the runtime never starting. install node (18 or newer) and run again. still failing? clear the cache:

```sh
go clean -testcache
go test ./...
```

## i built it and it prints a demo instead of compiling

two main packages make a binary. the cli is `cmd/go2js`, the root package is just a demo program. so this builds the demo, not the compiler:

```sh
go build .
```

build the command explicitly:

```sh
go build ./cmd/go2js
go install ./cmd/go2js
```

## "unknown flag" or "no such file"

flags go before the file. the cli parses them itself:

```sh
go2js file.go -o out.js      # wrong, flag after the file
go2js -o out.js file.go      # right
```

## a stdlib function i use doesnt compile

then its not wired into the runtime yet. thats on purpose: you get a compile error, never a silently wrong answer. see if its known:

```sh
go run ./tools/stdlib-gaps -package strconv
```

if its in the missing column you can add it. CONTRIBUTING.md has the steps and the parity test is how you know its done.

## generated js crashes

if it compiles but crashes at runtime thats a runtime bug. write the smallest go program that does it, check `go run` prints what you expect, then compare with `go2js test`. if go and js disagree you found one, open an issue with the small program.

## float formatting is off by a digit

`%f`, `%e` and `%g` round half to even like go's `strconv`. if a value prints differently in js, keep the exact source digits on the go side (a `%.17g` of the literal for example). the algorithm goes through decimal digits and has half-even parity tests like `0.35 %.1f` and `9.99 %.1f`.

## stack trace has no names

minified output drops the stack trace table on purpose. compile without `-minify` if you need to read traces.

## go2js recompiles everything every time

yeah it does. the runtime is embedded in the tool so `go run` of the compiler is never stale. the integration tests compile in memory and read the runtime fresh, so `go test` needs no separate build step.

## nothing here helps

open an issue with: the go program (smaller is better), the command you ran, and the exact output of `go2js` and `node`. the issue templates ask for the same.
