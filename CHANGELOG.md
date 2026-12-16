# changelog

versioning is semver. everything below 1.0 is experimental: a snapshot of a tool thats still being built. read [docs/limitations.md](docs/limitations.md) next to any entry here, what it doesnt do yet is part of a release too.

## [Unreleased]

- `sort.Float64s`, `slices.Sort` and friends order NaN first and survive two infinities (the comparator used `a - b`, which is NaN for `+Inf - +Inf`).
- two `&x.f` of a field holding a struct are the same pointer, so a list built around `&l.root` finds its own sentinel.
- `T.Method` method expressions, `case T:` with an interface `T`, and methods on named slices or maps used as type arguments all work.
- `x[i]` on a `T` that may be a string or `[]byte` gives a byte.
- `a, b := f[int]()` (explicit type arguments, two results) destructures the result. it used to declare `a` and set `b` to the whole pair.
- `p = &(*p).next` reads the owner once, so walking a list or tree with a pointer to a pointer no longer recurses forever.
- type parameters limited to a slice, map or struct (`S ~[]E`, `M ~map[K]V`, `U` with a struct core) work with `make`, indexing, ranging and composite literals.
- `new(T)` and `&s[i]` on a type parameter keep the type argument's name so pointer methods are found.
- an alias of a generic instance (`type Eint = E[int]`) works as an embedded field.
- complex numbers work in generic code: `a + b`, `a * b`, `-a`, `x++` and `x += y` on a `T` whose constraint allows `complex128`.
- `[]T` and `*T` keep the real name of the type argument in `%T`, assertions and slice literals.
- a struct or number held by value in an interface no longer answers `.(P)` for an interface that needs a pointer method.
- a pointer method promoted from an embedded number (`type S struct{ T }`, `s.P()`) gets the address of the field.
- `x.(Cons[bool])` and `case Cons[int]:` match generic instances (they were compared by a name with the type arguments, which no value carries).
- calling a method, or taking a method value, on a value of a type parameter (`v.String()` with `T Stringer` and `T = myint`) works for named numbers and strings.
- the variable of a type switch clause that stays an interface (default, or several types) keeps the boxed value.
- `f[myint](myint(6))` boxes the argument when the parameter is an interface.
- `var m T` is 0 for `byte` and `rune` type arguments.
- `go f(x)` and `go obj.m()` read their arguments and receiver when the statement runs, not when the goroutine gets scheduled.
- `time.Tick` keeps ticking instead of firing once.
- a user func named `copy` (or any builtin name) isn't taken for the builtin, `(<-ch)` works in a select case, a receiver can be called `this`, and `_ = func(){}` / `_ = i.m` are valid statements.
- `ia[i] = int8(29)` into a `[]any` or `[N]any` keeps the int8.
- `x.(T)`, `case T:` and boxing a value of type `T` work when `T` is a type parameter. blank `type _` declarations are skipped.
- `[]PS{{f: 1}}` where `PS` is a named pointer type (or a type parameter with a pointer constraint) builds the struct.
- a single file importing a source-built stdlib package compiles in a temp module instead of erroring.
- more stdlib built from go's source (still needs a go.mod): `compress/lzw`, `encoding/xml`, `text/scanner`, `go/token`, `go/scanner`, `archive/tar`, `archive/zip`, `image`, `image/color`, `image/png`. `internal/godebug` is swapped for a tiny stand-in since the real one reads runtime state.
- `bufio.Writer` kept binary bytes wrong (169 turned into two bytes), and `bufio.NewReader` turned any reader it didn't know into text. both fixed, and the reader pulls lazily now so a decoder isn't read past its chunk.
- `return f()` into named results with a `defer` put the whole result list in the first result. fixed.
- `sync.Map` couldn't find keys of a named type. fixed.
- `1 << n` with n past the width gives 0 instead of a BigInt error.
- `unicode.Is` takes tables a program built itself, `reflect.Value.Grow` exists, a shim object's own method wins over a compiled type with the same name.
- stdlib packages with no shim are built from go's own source now, like a third-party module: `container/ring`, `encoding/base32`, `encoding/pem`, `encoding/ascii85`, `encoding/asn1`, `net/textproto`, `net/mail`, `mime`, `mime/quotedprintable`, `compress/bzip2`, `compress/flate`, `compress/gzip`, `compress/zlib`. they need a go.mod (compile the directory). a single file importing one says so instead of failing somewhere weird.
- methods of named non-struct types (`type Level int`, named slices and maps) work across packages: they get exported and called with the package qualifier.
- a local that shadows the function being called (`code := code(n)`) calls the function now.
- a named slice/map/basic value stored in an interface field keeps its type (and its methods).
- `base64.NewEncoder` and `NewDecoder` stream for real. known gap: a corrupt short stream says illegal base64 data where go says unexpected EOF.
- `sync.Map`: `Swap`, `CompareAndDelete`, `CompareAndSwap` and `Clear` added, `Range` stops when the callback returns false.
- speed: `b := &s[i]` on a slice or array of structs is the struct itself instead of a proxy when nothing in the rest of the block can replace the element or hand over the turn (`tests/integration/element_alias_parity_test.go` has the cases that must keep the proxy). `nbody` benchmark: 1936 ms to about 130 ms.
- speed: `+`, `-` and `*` on `int`, `int64`, `uint`, `uint64` stay plain numbers while the answer is exact in a double (was 32 bits). edge cases are in `wide_int_fastpath_parity_test.go`.
- differential fuzz harness (`tools/fuzzdiff`): runs seed go programs through `go run` and through go2js+node and compares output. seeds are in `tests/fuzz/testdata`.
- real-library labs for go-yaml, go-cmp, logrus, go-runewidth and BurntSushi/toml, next to the older pflag, cobra, uuid, semver and mapstructure ones. the go-cmp lab normalizes non-breaking-space indentation so the diff is stable.
- struct fields named `constructor`, `__proto__`, `toString`, `valueOf` or `hasOwnProperty` get renamed in the generated js (a js class cant have a field called `constructor`, and the others hide methods the runtime calls). declarations, selectors, literal keys and promoted fields are renamed together. reflect and printing still show the go name. this is what lets go-yaml load.
- `*e = Event{}` in a pointer receiver method changes the receiver in place now. before it died with `TypeError: value is not a pointer`. works for nested structs and arrays too. a pointer method called on an already-pointer value of a named array/map/slice doesnt take the address twice, and a nil receiver gives go's nil dereference message.
- a value method called on a nil named map/slice/func is allowed (the receiver is just the nil value) instead of panicking.
- fixed a regression that broke pflag: a pointer receiver of a named scalar converted to another pointer type (`(*time.Duration)(d)`) got dereferenced twice, and a pointer to such a type printed as an address instead of using its `String` method.
- generic type methods keep their type arguments on the instance. struct receivers, named scalar receivers, named maps/slices, pointer receivers, method values, method expressions, deferred bodies, `%T` and `%#v` now agree with go.
- type aliases (`type A = B`, chains, aliases of pointers/slices/maps) are the type they name, not a type of their own. type switches and assertions through an alias ask about the target. alias bindings run before package variables so forward references work.
- `reflect`: field reads from a non-addressable struct are not addressable, `CanInterface` on the zero `Value` panics like go, `Pointer()` values round trip through `unsafe.Pointer(uintptr(...))`, `Addr` writes through, `MapIndex` of a missing key and `Elem` of a nil pointer give the invalid `Value`, `Type.PkgPath`, `Append`, `AppendSlice`, `Copy`, `Swapper`, `Type.Bits`, `Indirect` on a pointer to struct, ordering comparisons of `reflect.Kind`, nil slice/map fields are valid and settable. named types keep their short name, package path and qualified literal, and same-type checks use package identity.
- `fmt` doesnt ask an unexported struct field to write itself anymore, so a field of a type with `String` prints the value behind it like go. `%+v` keeps the field name when an exported field does use its `String`.
- type switch init statements are emitted. a short declaration inside an inlined call doesnt shadow a captured outer variable. value receiver methods keep a mutable receiver binding.
- multi-value calls spread into a variadic interface parameter (`fmt.Println(os.ReadFile(path))`) keep each results declared type, so a nil slice prints `[]` and a nil map prints `map[]` instead of `<nil>`.
- accessing a promoted field through a nil embedded struct pointer panics with a nil dereference. big `[N]byte` arrays are zeroed as typed arrays so they dont eat all the memory.
- `b, _, err := f(...)` no longer redeclares a reused variable.
- `//go:embed` on a `string` or `[]byte` is resolved at build time (wildcards expanded, bytes kept as is). `embed.FS` is refused with a compile error. details in `docs/tooling.md`.
- new shims: `net/netip` (`Addr`, `AddrPort`, `Prefix`), `math/cmplx`, and type-only surfaces for `crypto/tls.Config`, `net/http/httptrace.ClientTrace`, `embed.FS` and `structs.HostLayout` so they can be constructed instead of failing with `ReferenceError`. the type-only ones are not full implementations.
- `regexp` reads a brace that doesnt open a valid repeat as a literal like go, and refuses a repeat count over 1000 or a min above the max with go's error. invalid js unicode identity escapes (`\'`, `\"`, `\#`) that go accepts are dropped.
- integer conversions use a bigint-safe truncation, so `uint(^uint(0))` doesnt blow up on `Math.trunc`.
- blank identifiers in bundled builds get globally unique names, no more duplicate top-level `_$N` declarations.
- `encoding/json` reads a `time.Time` field (rfc 3339 text, in a struct, pointer, map or slice) like go, and a `null` read into a pointer leaves it nil.
- `init()` runs when a program is compiled as a single file or plain package (it only ran inside a module before). all of them run in declaration order after package variables, before `main`.
- a `sync.Mutex`/`RWMutex` embedded in an unnamed struct variable is locked through its field. promoted fields and methods work through unnamed structs.
- a local named like a package-level type or function (`item := item{}`) no longer fails with "before initialization", also in `select` cases.
- a map or slice stored into an `any` through a map element, slice element or field keeps its type for `%T` and `%v`.
- a trailing `args...` passed to `fmt.Print*/Sprint*/Fprint*/Errorf`, `log` and `errors.Join` is spread instead of printed as one slice.
- the goroot `// run` corpus runner scans build constraints better and sorts failures into unsafe/syscall/gc/environment groups. `RESULTS.md` now says 117/137.
- benchmarks under `bench/` time whole go programs natively and under go2js+node, and `docs/performance.md` has the numbers. element pointers dont build a new slice description for every array anymore.
- the generated stdlib report is regenerated and ci checks it on every push, so the docs cant drift from the runtime.
- `regexp.Longest` is documented, and the `*ptr = value` matrix (receivers, slice elements, map values, closures, goroutines, embedded pointer fields) has a parity test.
- website generated from the repo by `tools/sitegen` (home, guide, docs, examples with output, comparison, install), published next to the playground.
- libraries that now compile and print the same as go: pflag, cobra (builds a command tree, parses flags, prints help and errors), uuid, semver/v3, mapstructure. what it took: pointer to array indexing and slicing (`copy(u[:], b)` on a `*UUID`), `a.f, err = call()` keeping result types, value receivers that change work on a copy, pointer to named scalar (`(*boolValue)(p)`) satisfying interfaces and printing through `String`, `return m[k](x)` of a multi-value call, a closure parameter named like the receiver being its own variable, methods of transitively imported packages called as generators, and nil pointer dereference panicking with go's message.
- not done: `reflect.MakeFunc`, `reflect.Select`, `reflect.ChanOf` and related type machinery.

## [v0.3.0] — typed calls into npm libraries, and the browser

still experimental. see [docs/limitations.md](docs/limitations.md) and the table of what `go2js bind` was tried on in [docs/compat.md](docs/compat.md).

- the repo is GonvertJS now: module path is `github.com/zenobiatranoss/GonvertJS`. the command, the `//go2js:` directives and file names stay the same.
- `go2js bind` writes go declarations and the js behind them for an npm library, from the typescript declarations it ships (or a json description). functions, constants, enums, classes with their kinds, properties, statics, callbacks, optional parameters, namespaces, and promises that a goroutine waits for (`//go2js:async` in a stub). see `docs/bind.md`.
- bind: options objects. a data-only interface or an object type written in a signature is a go struct (`three.WebGLRendererParameters{Antialias: true}`). fields at zero are left out of what the library gets, `Explicit` lists zeros to send on purpose.
- bind: overloads told apart by a string (`getContext("webgl")`) become one method per string, typed arrays and number lists are typed arrays, and functions taking bytes have a variant per array type (`BufferDataFloat32`).
- bind: libraries that are a file per function (`import x = require("./f")`, like semver) are read as one module, and an object described by an interface other files add to (like lodash) has that interfaces methods as its functions.
- bind: `export =` with a namespace (a library that is itself a function is `Call(...)`), `export default`, `Record<string, T>` as `map[string]T`, typed arrays as slices, `<T extends string>`, `ns.Type`, and a function and class sharing a name are told apart instead of dropped.
- bind: a promise passed to a function or answered by a callback is its value (`T | Promise<T>` is `T`). generics with a default use the default. `A extends B ? C : D` is `C`. `interface X extends Omit<Base, "k">` has whatever Base has. `Partial`, `Readonly`, `Required`, `Omit`, `NonNullable`, `Awaited` and `Pick` are read as `T`. call-signature-only interfaces are function types, `this:` parameters are dropped, `A & B` is A, `<T extends Node>` is a Node, the overload with the fewest `any` wins, and shim classes extend their parent instead of repeating it (a third of the size).
- bind: `-global -only NAMES -depth N` binds what is already there (the browsers own declarations) and cuts a big description down to what the names reach. `-module esm` imports a library that is an es module with `import`.
- a bound method that waits for a promise (`client.Get(...)` returning a value and an error) is called from the goroutine like a function is. before, only functions waited and the method gave back an empty value.
- `go2js -with dom`: a browser binding that ships with the tool (document, 2d canvas, events, images, audio, storage, webgl). an event is a method (`OnKeydown(func(e *dom.KeyboardEvent) {...})`) and a callback is a go function.
- `examples/browser-game`: breakout on canvas written only in go, compiled with `go2js -with dom` and run in headless chromium with key presses.
- `-html -module esm` writes a module page with an import map for the imported libraries (`-importmap name=url`, the rest comes from esm.sh).
- tried on real programs: uuid, zod, axios against a local server, semver, lodash.
- fixed: importing a stub package under another name (`import m "npm/matter-js"`) failed with `m is not defined`. a call to a function whose only parameter is variadic, with no arguments, wrote `f(, [])` when it came from a stub. `os.OpenFile` flags are written as numbers the file shim reads whatever machine compiled the program (appending overwrote the file on macOS).
- go's own conformance tests: 101 of 138 pass (73.2%). `tests/goroot/corpus/run.py` compiles and runs every top-level `// run` program in `$GOROOT/test` and compares with go's `.out`, results in `tests/goroot/corpus/RESULTS.md`. fixed along the way: switch tags of aggregate type, shifts, method expressions, tuple assignment order, huge `make` lengths, nil array pointers, `unsafe.Sizeof` constants, float32 and complex compound assignment, interface-typed channel sends, NaN map keys, `runtime.Error` identity, `print`/`println` formatting, `reflect` `Method`/`MethodByName`/`Method.Func`, methods on a nil pointer of `type T1 T`, typed nil pointers in interfaces, interface method expressions, package variable init order, `len` of a pointer to an array, "missing method" in failed assertions, and channels in slices losing identity when the slice grew. a minimal `syscall` package has `Getpid`, `Kill` and `SIGCHLD` (more since).
- `time.ParseInLocation`. the readme lists the third-party libraries that were tried.
- `examples/`: ten complete go programs with the js made from them and a script that checks both print the same. writing them fixed a `return` losing a shadowed named result, a struct with a method called `next` being run as an iterator, `%v` of a Stringer in `Errorf`, `%f` of a whole float in `Fprintf`, `String` on a named slice type in `Sprintf`, and added `big.Int.MulRange` and `Binomial`.
- browser playground at <https://zenobiatranoss.github.io/GonvertJS/playground/>. the compiler built as webassembly runs in the page, no server. its the language core without imports, so programs use the builtin `println`.
- function types print like go (`%T`, `%#v`): `func(int, string) (bool, error)` instead of every function type being `func()`.
- `html/template` doesnt compile anymore. it used to answer like `text/template`, so a program trusting it to escape values wrote raw html, an xss hole. the runtime does no contextual escaping so the compiler refuses the package and says why. use `text/template` and escape values yourself.

## [v0.1.0] — first experimental release

the first release, a trial one. compiles go to readable js, with one rule: a program run as go and as js has to print the same thing. what was in it:

- a real compiler: parse and type-check against go semantics, emit es2022. functions, closures, methods, interfaces, generics, structs, slices, arrays, maps, strings, runes, `defer`/`panic`/`recover`, `goto`, `for ... range` including range over func.
- integers stay integers, widening to `BigInt` when they outgrow a js number.
- goroutines, channels and `select`: cooperative, right in shape, not the same timing as go.
- part of the standard library, with a generated report of what each package answers.
- `//go2js:export` to hand go functions to js.
- go stack traces and an optional inline source map.
- `go2js test`, which is `go test` compiled and run.

what wasnt in it matters just as much: range over a function is walked to the end before the first value, goroutines are cooperative, minified output drops stack traces, `go2js test` is single threaded, external test packages and fuzz targets are skipped, and some stdlib packages are only partly there. all written down in [docs/limitations.md](docs/limitations.md).

expect the shape of the generated output to change between releases. only the go api of the tool follows semver strictly.

## versioning

`vMAJOR.MINOR.PATCH`. below `1.0.0` a minor bump can change what a program compiles to, and a patch bump is a parity fix or a newly wired function. a tag means the full test suite is green. the steps are in [docs/release-process.md](docs/release-process.md).

[Unreleased]: https://github.com/zenobiatranoss/GonvertJS/compare/v0.3.0...HEAD
[v0.3.0]: https://github.com/zenobiatranoss/GonvertJS/releases/tag/v0.3.0
[v0.1.0]: https://github.com/zenobiatranoss/GonvertJS/releases/tag/v0.1.0
