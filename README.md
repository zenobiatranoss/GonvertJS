<p align="center">
  <img src="go2jslog.png" alt="go2js" width="220">
</p>

# GonvertJS / Go2JS
Licensed under the [MIT License](https://opensource.org/license/mit) and the [HCL License](LICENSE).
# AI Detectives need to see this
<h2><a href="#ai">here</a></h2>

go to javascript transpiler, written in go. give it a go file or a go directory, it checks the code like the go toolchain does, and gives you a js program you can run with `node`, load in a browser, or call into from plain js.

> this is an experimental release (`v0.3.0`). it works and theres a big test suite that runs every program as go and as js and compares the output, but its young, mostly one persons work, and has rough edges. read the [limitations](#limitations) before you depend on it, and expect the generated output to change between releases. try it, file bugs, dont bet a launch on it yet.

## what it does

- checks your code like go does. code go rejects gets rejected here with a real error. its a re-implementation though, so if the two disagree thats a bug, please report it.
- writes js you can actually read. no giant vm. you can debug it with a sourcemap, run it on any es2022 runtime, and minify it.
- keeps go semantics where it matters. integers stay integers (`BigInt` when they outgrow doubles), `defer`/`panic`/`recover` work, goroutines and channels work (cooperatively, see limitations), interfaces and generics resolve like in go, and stack traces name your go functions and lines.
- brings a chunk of the standard library with it. `fmt`, `os`, `net/http`, `encoding/json`, `time` and so on compile against a go-flavored runtime, not some random js package with the same name.
- lets js call your go functions. put a comment on a top-level function and plain js can call it, even if it blocks on channels.
- compiles real third-party go libraries from source (see [libraries](#third-party-libraries)).

## requirements

- go 1.24 or newer to build the tool (its `go.mod` says `go 1.24.4`)
- node to run the output and to run `go2js test`. anything that does es2022 can run the output, node is what the tests use.
- no third-party go dependencies for the tool itself

ci builds and tests on linux, macos and windows. two caveats:

- on windows the parity programs that use machine-dependent packages (`os`, `path`, `path/filepath`, `io/fs`, `io/ioutil`, `log/slog`, `net/http` helpers, `syscall`, `os/exec`, `os/signal`, `os/user`, `runtime/debug`) and a few path and stack trace tests arent compared with go, because go itself answers differently there (`\` paths, windows error texts, no unix permission bits).
- on arm64 (apple silicon) go fuses multiply-add so some `math` results differ in the last digits from the js output. those tests are skipped there.

## build and install

```sh
go build ./cmd/go2js
```

puts a `go2js` binary in the current directory. to install it:

```sh
go install ./cmd/go2js
```

or skip building:

```sh
go run github.com/zenobiatranoss/GonvertJS/cmd/go2js@latest file.go
```

## quick start

```go
package main

import "fmt"

func main() {
	fmt.Println("hello, world from Go")
}
```

```sh
go2js hello.go -o hello.mjs
node hello.mjs
# hello, world from Go
```

a directory is taken as the package its files declare:

```sh
go2js ./myapp -o app.mjs
```

a directory next to a `go.mod` is part of the module that file names, so imports resolve against your real module:

```sh
cd /path/to/my/project
go2js . -o project.mjs
```

## the websites

two pages live in this repo. they are not the same thing.

**the main site** is generated from this repo by [`tools/sitegen`](tools/sitegen) (stdlib only): landing page, this readme as the guide, every file in [`docs/`](docs), the examples with their output, a comparison with gopherjs and webassembly, and an install page. ci checks that the generated support report matches the runtime. its at https://zenobiatranoss.github.io/GonvertJS/ and its docs section is an [mdBook](https://rust-lang.github.io/mdBook/) (the theme The Rust Reference uses) built from the same markdown by [`scripts/book.sh`](scripts/book.sh): run `./scripts/book.sh serve` to read it locally.

to build it locally:

```
go run ./tools/sitegen -out pages
python3 -m http.server 8130 -d pages     # then http://localhost:8130/
```

the stylesheet, script and the home page demo are in [`site/`](site).

**the playground** is under [`playground/`](playground) and lives at https://zenobiatranoss.github.io/GonvertJS/playground/. type go, see js, run it, all in the page. the compiler is compiled to webassembly so nothing leaves your browser.

its the same compiler but not at full strength: it only runs the go language core with **no imports**, so programs use the builtin `println` and `print` instead of `fmt`. a browser has no package set and no terminal, so it cant compile `import "fmt"` or anything that reads input or spawns processes. for real programs use the command line tool.

to run it yourself:

```sh
./scripts/playground.sh           # builds playground/playground.wasm
cd playground && python3 -m http.server 8130
# open http://localhost:8130/
```

## command line

### compiling

```
go2js [options] <file.go|directory>
```

a single `.go` file or a directory. a directory is compiled as the package its files declare, and a directory with a `go.mod` is compiled as the module that file names.

| option | default | what it does |
| --- | --- | --- |
| `-o <file>` | stdout | write output to this file |
| `-module <format>` | `esm` | module format: `esm`, `commonjs` or `iife` |
| `-target <target>` | `es2022` | js target |
| `-minify` | off | minify the output |
| `-pretty` | on | pretty print the output |
| `-sourcemap` | off | append an inline source map |
| `-stack` | 0 (off) | under node, run the program on a thread with a stack this many megabytes big. for very deep recursion (`-stack 512` lets a million nested calls through). off by default because the program then runs on its own thread |
| `-runtime` | on | include the runtime |
| `-strict` | on | emit strict mode |
| `-html` | off | write a web page that runs the program (also when the output ends in `.html`) |
| `-with <binding>` | none | use a binding go2js ships, like `dom` |
| `-stubs`, `-shim` | none | declarations and js for libraries that are not translated from source (see below) |
| `-importmap NAME=URL` | none | with `-html -module esm`, where the page finds a library. unnamed ones come from esm.sh |
| `-shrink` | off | shrink with `go2js-min` (see below) |
| `-readable` | off | split program and runtime, write the program readable (see below) |

some combos:

```sh
# commonjs for an old setup
go2js main.go -module commonjs -o main.cjs

# minified es module with a source map baked in
go2js . -minify -sourcemap -o app.mjs

# an iife you can paste in a <script> tag
go2js main.go -module iife -o bundle.js
```

### version

```sh
go2js version
```

prints the version, like `v0.3.0`. `-version` and `--version` work too.

### serve while you edit

```
go2js serve [options] <file.go|directory>
```

dev server. compiles the program, serves it at `127.0.0.1:8080` as `main.js`, and rebuilds when a `.go` file or `go.mod` in the watched directory changes. `-addr` changes the address, `-module` picks `esm` (default) or `commonjs`.

### tests

```
go2js test [options] <package dir|file>
```

this is `go test` transpiled. the tests of a package get compiled with the package, run under node, and reported like `go test` does: passes, failures with what went wrong, skips with why, subtests under their parents, examples checked against their output, and benchmarks with what each cost.

`TestMain`, `Test`, `Benchmark`, `Example`, `t.Run` and `t.Parallel` all run as written. output is buffered and shown with the failure it belongs to, tagged with file and line.

| option | default | what it does |
| --- | --- | --- |
| `-v` | off | say what every test did, not only failures |
| `-run <pattern>` | all | only tests whose name matches (one pattern per name element, so `Subtests/one` names a subtest) |
| `-bench <pattern>` | none | only benchmarks that match |
| `-short` | off | skip what a long run would be for |
| `-count <n>` | 1 | run everything `n` times |
| `-benchtime <duration>` | `1s` | run each benchmark this long (`100ms`, `2s`) |
| `-list <pattern>` | none | list what matches, run nothing |
| `-o <file>` | none | write the compiled js here instead of running it |
| `-node <program>` | `node` | what runs the js |
| `-timeout <duration>` | none | max time a run may take |
| `-module`, `-pretty`, `-minify` | none | the usual compile options, for when you save with `-o` |

benchmarks run as long as asked, as many times as it takes for the measurement to mean something, and report the count and cost per run. `b.Loop` style benchmarks work too.

## shrinking the output

`tools/jsmin` has `go2js-min`, a small c++17 program that reads a generated script and writes the same program in about half the bytes. comments and whitespace go away and the long runtime names (`go2jsFormatValue` etc) get short ones. it reads tokens, so strings, templates and regexes are left alone, and with `-k` it reads its own output back and fails if the tokens differ from what it was given.

```
make -C tools/jsmin
go2js -shrink -module commonjs -o app.js main.go
```

`-shrink` looks for the tool in `GO2JS_MIN`, next to the `go2js` binary, or on the `PATH`. you can run it by hand too: `go2js-min -k -s -o app.min.js app.js`. names the runtime builds or compares as text stay as they are, and a name keeps the `go2js` (or `__go2js_`) it starts with because the runtime tells its own frames and fields apart by that. script lines no longer match what the emitter wrote, so go places in a trace of a shrunk program arent exact. every program in the official `// run` tests that passes also runs the same once shrunk.

the playground uses the same code. `tools/jsmin/wa.cpp` builds a 68 KB wasm module (`scripts/playground.sh` with `WASI_SDK_PATH` set) and the page shrinks the js it shows and runs when you tick "shrink the javascript".

## readable output

the script go2js writes is mostly runtime: a hundred line program comes with fifteen thousand lines in front of it that you never need to read. `go2js-min` can pull them apart:

```
go2js -readable -module commonjs -o out/main.js main.go
```

writes `out/main.js` with just the program and `out/main.runtime.js` with the runtime, which the first one imports (`-module esm` joins them with `import` and `export`). `node out/main.js` runs like the single file. the program is indented and broken into lines, temp names read like names (`received2` instead of `$go2js_received_2`), and the parentheses the emitter put around every `yield*` are gone. go places in traces are kept, so a panic in the split program still points at `main.go:8`.

by hand: `go2js-min -p` writes any script readable, `-u` writes only the program of a generated script, `-S -o main.js` splits it. the playground shows the program this way and runs the whole script behind it. every passing program in the official `// run` tests also runs the same split and indented, and `lodash` and `acorn` behave the same once written with `-p`.

## calling go from js

write a go program that talks to js instead of the other way around. put `//go2js:export` on a top-level function, with a name of your own if you want:

```go
// Total adds up whatever it's handed.
//
//go2js:export total
func Total(values []int) int {
	sum := 0

	for _, value := range values {
		sum += value
	}

	return sum
}
```

how it gets handed over depends on `-module`:

- **esm**: a named export of the module.
- **commonjs**: it lands on the name you reach it by.
- **iife**: nothing. an expression has nowhere to hand things to.

other stuff about it:

- an exported function isnt a plain function. a go function can wait on a goroutine so its written as a generator and run the way a goroutine would be. so it *can* block on channels, start goroutines and take locks. the call runs to the end and js gets the return value.
- a fault in the call is thrown at the caller and the program keeps running.
- multiple return values come back as an array.
- only top-level functions can be exported, methods cant.
- names js already uses (like `null`) get a safe alias like `null$go2js`. a name js cant reach (like `class-method`) exports nothing.
- in a project build (`go2js <directory>` next to a `go.mod`) only what the top-level package exports is handed over. packages below it are compiled as namespaces.

the full story is in [docs/exporting-functions.md](docs/exporting-functions.md).

## third-party libraries

go2js picks one of three routes for every import:

1. **pure go libraries** (no cgo, no assembly) get compiled from source together with your project. nothing to do. `go.mod`, `vendor/` and `replace` are honoured.
2. **libraries go2js ships a shim for**, like `github.com/hajimehoshi/ebiten/v2`, just work. use `-html` to get a page that runs the program.
3. **native libraries** (cgo, assembly, os bindings) have no js equivalent so you describe them yourself:

```bash
# 1. make a go declaration file and a js shim skeleton
go2js stubgen -dir . -o stubs github.com/some/native/lib

# 2. fill in the functions of stubs/lib.js that your program calls

# 3. compile with the stub and the shim
go2js -stubs stubs -shim stubs/lib.js -o program.js .
```

a stub file can start with `//go2js:import <path>` to say which import path it stands for. when a library cant be loaded the error names the import and points here instead of dumping a type checker message.

### ebiten (games)

a program that imports [ebiten](https://ebitengine.org) (`github.com/hajimehoshi/ebiten/v2` with `inpututil`, `vector` and `ebitenutil`) compiles without the library installed. the compiler only needs the shape of its api, which is built in (`types/virtual/*.stub`), and what runs behind it is a canvas in the page (`backend/javascript/ebiten_shim.go`). the page steps the game 60 times a second, reads the keyboard and mouse, and draws on a 2d canvas.

```
go2js -o game.html examples/temple-run/main.go   # open game.html in a browser
```

under node theres no screen, so `GO2JS_EBITEN_FRAMES=600 node game.js` steps the game that many frames and draws nothing. thats how you test game logic.

covered: `RunGame`, `Image` (`Fill`, `Clear`, `Size`, `Set`, `DrawImage`, `NewImage`), `GeoM`, keys and mouse buttons, `inpututil` (just pressed, just released, press duration), `vector` shapes and `ebitenutil.DebugPrint`. not covered yet: sound, shaders, text with fonts, images loaded from files.

to do the same for another library, write its declarations as a `.stub` file in `types/virtual/`, add the import path to `virtualPackages` (`types/virtual.go`), and put what runs behind each name in the js runtime under the alias the program imports it as.

### calling js libraries from go

`go2js bind three` reads the typescript declarations an npm package ships and writes go declarations plus the js behind them, so a go program can call the library with types: classes and their kinds, methods, properties, callbacks, optional parameters, namespaces. a go program that does vector math, builds a scene and adds a mesh runs against the real three.js, and a matter.js physics world steps from go.

a browser binding ships with the tool (`go2js -with dom -o game.html main.go`: document, 2d canvas, keyboard, mouse and touch events, images, audio, webgl), so a game or app that draws can be go from the first line.

tried so far: three.js, matter.js, dayjs and nanoid in node, and in chromium a canvas loop with keyboard events and a webgl triangle drawn from go. uuid, axios and zod also run in node (axios: a typed response and a failed request against a local server). howler, p5 and chart.js are declarations only. see [docs/bind.md](docs/bind.md), [docs/compat.md](docs/compat.md) and the go-only game in [examples/browser-game](examples/browser-game).

### go libraries that were tried

compiled from source, run under node, output compared with go's:

| library | result |
|---|---|
| `github.com/shopspring/decimal` | works, same output as go |
| `github.com/dustin/go-humanize` | works, same output as go |
| `github.com/google/uuid` | works, same output as go |
| `github.com/BurntSushi/toml` | works, same output as go (structs with maps of structs, slices and nested structs) |
| `github.com/spf13/pflag`, `github.com/spf13/cobra` | work, same output as go |
| `github.com/Masterminds/semver/v3` | works, same output as go |
| `github.com/mitchellh/mapstructure` | works, same output as go |
| `go-yaml`, `github.com/google/go-cmp`, `github.com/sirupsen/logrus`, `github.com/mattn/go-runewidth` | work, same output as go |

the small programs that do this live in [`tests/labs`](tests/labs). its a list, not a promise: a pure go library works when everything it uses from the standard library works. if one fails the error names whats missing.

## how it works

1. **parse and check.** the source is parsed and checked against go semantics like the go toolchain does. bad programs get real go-style errors.
2. **emit.** the checked program becomes js. functions are generators (so they can pause on a channel or lock), integers are numbers or `BigInt`.
3. **attach the runtime.** the emitted code runs against an embedded runtime written in js and carried in the output (unless you pass `-runtime=false`).
4. **standard library.** calls into supported stdlib packages resolve to go-flavored runtime shims instead of third party js packages.

two things worth knowing: goroutines are cooperative (see [limitations](#limitations)), and stack traces are go's. the output carries a line table next to the js and a panic reads it, so traces name go functions and go source locations.

there is a longer tour (runtime, scheduler, bigint, how tests hold it together) in [docs/architecture.md](docs/architecture.md).

## language support

these compile with go semantics:

- functions and closures, methods and interfaces, generic types and functions
- structs, slices, arrays, maps, strings, runes and types built on them
- `defer`, `panic` and `recover`
- `goto`
- `for ... range`, including range over func with `iter.Seq`, `iter.Seq2` and the `slices` sequence functions that go with them
- goroutines, channels and `select`
- big integers when they dont fit in a js number

if a program uses something the checker doesnt support yet you get a go-style error saying so. it says what it cant do instead of compiling it wrong.

## standard library

the runtime answers for 64 packages and 4260 package-level exported names, and the report says 100% of them are registered. registered means reachable, not necessarily identical to go. a name that isnt registered is refused with a "not available" error, never compiled wrong. the parity tests are what prove behavior.

packages in the report include `fmt`, `strings`, `bytes`, `strconv`, `sort`, `slices`, `maps`, `cmp`, `errors`, `math`, `math/big`, `math/bits`, `math/rand`, `time`, `os`, `io`, `io/fs`, `bufio`, `context`, `sync`, `sync/atomic`, `reflect`, `regexp`, `flag`, `log`, `log/slog`, `net`, `net/netip`, `net/http`, `net/url`, `encoding/json`, `encoding/csv`, `encoding/hex`, `encoding/base64`, `encoding/binary`, `text/template`, `text/tabwriter`, `unicode`, `unicode/utf8`, `unicode/utf16`, `path`, `path/filepath`, `os/exec`, `os/signal`, `html`, `testing`, `crypto/md5`, `sha1`, `sha256`, `sha512`, `hmac`, `rand`, and `hash/*`.

lots of other packages arent there at all (`compress/*`, `archive/*`, `encoding/xml`, `encoding/gob`, `image/*`, `net/mail`, `container/ring`, `text/scanner`...). importing one is a compile error. [docs/limitations.md](docs/limitations.md) has the rest.

the full list is generated, not hand written: [docs/stdlib-support.md](docs/stdlib-support.md). you can ask the tool too:

```sh
go run ./tools/stdlib-gaps [-package the/package]
```

## the compiler as a library

you dont need the cli, the compiler is a normal go package:

```go
import "github.com/zenobiatranoss/GonvertJS/compiler"

options := compiler.DefaultOptions().
	WithTarget("es2022").
	WithModule("esm")

c, err := compiler.New(options)
if err != nil {
	return err
}

js, err := c.CompileFile("main.go")
```

| method | compiles |
| --- | --- |
| `CompileFile(path)` | one file |
| `CompileDirectory(dir)` | a package from a directory (or a project if the dir is a module root) |
| `CompilePackage(pkg)` | a parsed `*Package` |
| `CompileSource(source)` / `CompileSourceFile(name, source)` | a source string, handy for embedding |
| `CompileProject(dir)` | a whole module from its root |
| `CompileFileDetailed(path)` | like `CompileFile` but returns a `CompileResult` with diagnostics |

`DefaultOptions()` gives the starting options and the `With...` helpers change module format, target, minification, pretty printing, source maps, strict mode and runtime inclusion.

## how much of go works

go ships its own test suite in `$GOROOT/test`. the programs marked `// run` print something (or exit cleanly) and say what correct looks like. go2js compiles each one, runs it under node and compares with go's expected output:

> **117 of 137 pass (85.4%)** with go 1.24.4, top-level `// run` programs.

the full table is in [tests/goroot/corpus/RESULTS.md](tests/goroot/corpus/RESULTS.md), generated by hand since a full rerun is flaky under load. you can reproduce it with `GO2JS=bin/go2js python3 tests/goroot/corpus/run.py`.

the 20 that fail, by cause:

| cause | fixable? |
|---|---|
| `unsafe.Add` and raw memory (`unsafe.Pointer` casts, `StringHeader`, `SliceHeader`, `uintptr` math) | no, js has no addressable memory |
| garbage collector and finalizers (`runtime.SetFinalizer`, `MemProfileRate`) | no, you cant watch a js heap like go's |
| stack liveness and stack objects | no, theres no go stack |
| linker tests (`linkobj`, `linkx_run`, ...) | no, they need the go toolchains object files |
| too slow, 64-bit integer math goes through `BigInt` | partly |
| real gaps (`reflect.MakeFunc`, compiler and runtime corners) | yes |

what this number is not: it is not "85% of go programs work". those tests are deliberately nasty, they poke at corners of the language, the runtime and the gc. normal programs (structs, interfaces, generics, goroutines, channels, `fmt`, `strings`, `sort`, `encoding/json`...) are what the [parity tests](#testing) check, byte for byte. it also doesnt cover `fixedbugs`, `typeparam` and the other subdirectories of go's suite, nor the `errorcheck` and `compile` tests (those check diagnostics, not behavior). the only way to know about your program is to compile it and compare.

## examples

[examples/](examples) has ten complete programs: an inventory, a bank, a worker pool, a word counter, a generics library, a calculator with its own parser, graph algorithms, number crunching with `math/big`, a json library catalogue, and an lru cache with a maze and game of life. each sits next to the readable js go2js makes from it and the output of the real go program, which the js matches line for line. `examples/build.sh` rebuilds all of them and checks that.

## limitations

nobody ships a perfect transpiler. the full list is in [docs/limitations.md](docs/limitations.md), short version:

- **ranging over a function runs it to the end before the first value is used.** a yield in the middle of a function cant be resumed where it stopped, so a sequence that never ends cant be walked.
- **goroutines and channels are cooperative.** a program waiting on one runs it instead of leaving it to another thread. concurrency is correct but the timing isnt the timing of the go program, so dont rely on interleavings.
- **minify drops stack traces.** the line table isnt carried by `-minify`, so a minified program names no go places.
- **`go2js test` is single threaded.** a parallel test says so and waits for its peers, and benchmarks measure what the js took, not what go would have.
- **external test packages arent run.** `package subject_test` is skipped, and so are fuzz targets.
- **benchmark allocs read zero.** js doesnt hand out memory like go, so a benchmark asking about allocation is told zero.
- **exported calls run on the calling thread.** a function handed to js runs with the scheduler handling whatever it waits on. its not on its own goroutine, and a fault in it leaves the programs goroutines where they were.
- **deep recursion needs `-stack`.** a function that calls itself a hundred thousand levels deep overruns the stack node starts with. `go2js -stack 1024` runs the program on a bigger one. without it you get a stack error instead of go's growing stack.
- **a nil pointer prints as `<nil>` even if its type has a `String` method.** go calls the method on the nil pointer, the translation cant tell which type a nil was.
- **`fmt.Scan` reads a whole chunk of stdin at a time.** it waits for the chunk, not the line. a program that prompts and waits on a terminal sees the reply when the line is done as usual, but one that mixes `fmt.Scan` with its own reads of `os.Stdin` should pick one.
- **`unsafe` has no raw bytes.** `unsafe.Sizeof`, `Offsetof` and `Alignof` are constants. `Pointer` and `Uintptr` conversions carry a stable address token, and `Slice`, `SliceData`, `String` and `StringData` rebuild views from the run an address came from. `unsafe.Add` is refused because js values have no bytes to step over. address-shaped values still cant match the digits a go process prints.
- **finalizers and the gc cant be observed.** `runtime.GC` runs but `runtime.SetFinalizer` callbacks may never fire.
- **two zero-size values may not compare equal by address,** and an invalid utf-8 byte in a string literal cant be represented as is.
- **part of the standard library isnt there.** see above. `html/template` is refused on purpose (no contextual escaping), `syscall` only has a small subset.

## testing

```sh
go test ./...
```

the build and compiler tests run the usual way. the interesting part is the integration tests: each one compiles a go program and runs it **once as go and once as js**, then compares the output byte for byte. if they disagree the test fails and shows both outputs and the source.

thats the discipline here. parity is the definition of done. a feature isnt implemented until a go program using it prints the exact same thing from `go run` and from `node`.

## project layout

```
cmd/go2js/          the command line tool
index.html          main site landing page
site/index.html     standalone copy of the main site
cmd/playground/     the compiler built as webassembly for the playground
playground/         the playground page (built by scripts/playground.sh)
compiler/           the compiler as a library: options, parsing, checking, emitting
backend/javascript/ the runtime: the js generated programs run against
                    (runtime.go, stdlib_packages.go and friends hold that js)
examples/           programs compiled to js
                    (hello_world, async_channels, http_shapes, basics, realworld,
                    kitchen_sink, each with its compiled main.js)
tests/              compiler tests, runtime tests, integration parity tests, labs
runtime/            runtime support types used by generated code
types/              compiler internal type stuff
tools/              dev tools (stdlib-gaps, sitegen, jsmin, parity)
scripts/            build/check/smoke/release scripts (no dependencies)
docs/               how it works, limitations, release process,
                    troubleshooting, roadmap, stdlib support table
.github/            ci, release automation, issue and pr templates
```

the runtime files are go files, the generated js sits inside them as string literals so it ships with the tool and stays in sync.

## faq

**is it production ready?**
no. its young and mostly one persons work, and gopherjs is way more mature. the integration tests run each program twice (go and js) and compare, and you should do the same with your own program before relying on it.

**browser or just node?**
it emits es2022 js. load the esm or iife output in a browser that does es2022. the test runner needs node but the output doesnt.

**can i debug the generated js?**
yes. stack traces name your go source locations and `-sourcemap` bakes an inline source map into the output so devtools can point at the go.

**what happens to my integers?**
they stay integers. values that fit use js numbers, values that dont (like a `uint64` hash digest) are `BigInt`.

**do goroutines run in parallel?**
no, theyre cooperative. correct and deterministic in shape, but not parallel and not timing-equivalent to go. see [limitations](#limitations).

**what about errors across the js boundary?**
a go panic in an exported function is thrown as an error to the js caller and the rest of the program keeps running.

**why not just use wasm?**
different tradeoffs. transpiling keeps the semantics you wrote, makes the output readable and debuggable, runs places wasm struggles, and gives you a library that can talk to js directly (like the export feature). if you need raw speed, compiling real go to wasm is probably a better fit.

## history

this project is older than this repo. it was developed locally for months before it went on github, so the commit history here starts late and doesnt show all of that. the repo (and the github account) just came later.

## ai

yeah i used an ai assistant while working on this project. so what? that doesn't make this shit ai-generated.

most of its involvement was writing tests and test programs with some help on docs and comments.

the design architecture and technical decisions are mine. i decide how this shit works. if something sounds like ai that's probably where it came from.

the bugs are mine too so report them instead of crying about ai.

if you don't like it go fuck yourself. i honestly don't give a shit.

## contributing

the bar is simple: **make the parity test pass.** whatever you add, a go program has to print the same thing from go and from js.

getting started, conventions, and a worked example of adding a stdlib function are in [CONTRIBUTING.md](CONTRIBUTING.md). changes are in the [changelog](CHANGELOG.md).

## license

[MIT](LICENSE)
