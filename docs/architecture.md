# how go2js works

quick tour of the internals if you wanna poke around. easy version first, file maps after.

## the pipeline

**1. parse and check.** the compiler reads a go file or package dir and checks it like the go toolchain would. code that wouldnt compile in go gets real go-style errors here, not a best effort pass. files: `compiler/parser.go`, `package_analysis.go`, `analyzer.go`.

**2. emit javascript.** the checked program gets walked and js comes out. this is the biggest part and lives in `backend/javascript/`, one file per topic: `functions.go`, `methods.go`, `interfaces.go`, `generics.go`, `goroutines.go`, `channels.go`, `select_calls.go`, `defer.go`, `controlflow.go`, `range.go` and so on.

**3. bundle the runtime.** generated programs dont stand alone, they run against a runtime. the runtime is js written inside go files (`backend/javascript/runtime.go`, `stdlib_packages.go` and the `*_shim.go` files) so it ships with the tool and stays in sync with the compiler. only the parts a program reaches are emitted (see below).

**4. exports and init.** package init (`init()`, package level statements) is placed so it runs before anything else, and whatever the program hands to js gets wrapped into the final module (`exports.go`).

the cli in `cmd/go2js` is a thin shell on top: parse flags, build `compiler.Options`, call the library, write the result.

## the runtime does the heavy lifting

the hard parts of go arent compiled away, the runtime carries them. the compiler writes go-shaped code and the runtime knows how to be go-shaped.

### functions are generators

a go function is emitted as a js **generator function**, because a go function can pause: block on a channel, wait on a lock, sit in a `select`. a generator can yield and get resumed right where it stopped, which is what a cooperative goroutine needs.

functions that can never block get a plain version too (the `X$` variants), so hot code doesnt always pay for the generator.

### goroutines are cooperative

no thread pool, no parallelism. goroutines are suspended generators and a scheduler runs whichever one can move. when a goroutine would block on a channel or lock, the program runs the thing its waiting for instead. channels and `select` behave right, but the interleaving is not what the go program would do. its a known limitation.

### integers

an integer that fits in a js number is a number. one that doesnt (a `uint64` full of hash bits, a `math/big` count) is a `BigInt`. the emitter picks per value so go arithmetic keeps working past double precision.

### stack traces

generated js names things one way but a panic should talk in go terms. the output has a line table mapping js back to go functions and source locations (`source_map.go`) and panics read it so traces point at go places. `-minify` drops the table, so minified programs lose go stack traces.

### only the runtime you reach

the runtime is big but the output is only as big as it needs to be. the compiler traces which helpers a program reaches and emits just those (`runtime_bundle.go`). hello world stays small, a full `net/http` server pulls in more because it needs more.

## the stdlib is shims, not packages

a call into `fmt`, `os`, `net/http`, `encoding/json`, `time`, `strings` etc doesnt turn into a js package of the same name (mostly there isnt one). each supported package function maps to a runtime helper that does the go behavior in js.

two places wire that up:

- `backend/javascript/stdlib.go` has the maps from `package.Func` names to `go2js...` helpers (`fmtFuncs`, `strconvFuncs`, `mathFuncs`, ...) plus the multi-return table.
- `backend/javascript/stdlib_packages.go` (and the `*_shim.go` files) have the helpers themselves: `go2jsFmtPrintln`, `go2jsStrconvQuote`, `go2jsHTTP...` and hundreds more.

crypto and hash packages work the same way for most functions. see CONTRIBUTING.md for how to add one.

## file map

| path | what |
| --- | --- |
| `cmd/go2js/` | the cli: `go2js` and `go2js test` |
| `compiler/` | the library: `Options`, parsing, checking ([`compiler/semantic`](../compiler/semantic)), analysis, public api (`api.go`) |
| `backend/javascript/` | the emitter, the runtime bundler, and the runtime js embedded in `.go` files |
| `backend/javascript/semantics/` | shared helpers for the emitter |
| `runtime/` | support types the generated code uses |
| `types/` | compiler internal type stuff |
| `tests/compiler` | compiler behavior (parsing, options, diagnostics) |
| `tests/runtime` | runtime mechanics |
| `tests/integration` | parity tests: same program as go and as js, output compared |

## where to start for common work

- **new cli flag:** `cmd/go2js/main.go` + `compiler/options.go`.
- **new language feature:** look at a file like `backend/javascript/goroutines.go` or `defer.go`. each one is a self-contained story of how one construct gets emitted, with a parity test in `tests/integration/`.
- **new stdlib function:** the example in CONTRIBUTING.md.
- **new runtime helper:** `backend/javascript/runtime.go` or `stdlib_packages.go`, then register it and flag multi-returns.

all of these end the same way: a parity test that prints the same thing from `go run` and from `node`. thats what done means here.
