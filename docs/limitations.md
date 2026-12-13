# limitations

no transpiler is perfect and this one cuts some corners. read this before you promise anybody a deadline.

## go's own tests

117 of the 137 top-level `// run` programs from go 1.24.4's test suite pass (85.4%). the rest, and why they fail, are in [tests/goroot/corpus/RESULTS.md](../tests/goroot/corpus/RESULTS.md). that file is updated by hand because a full rerun is flaky under load.

what still fails: unsafe/raw memory pointer identity (`cmp`, `slicecap`), syscall/mprotect faults (`recover4`), gc/finalizer/memory profile stuff (`deferfin`, `mallocfin`, `tinyfin`, `stackobj`, `finprofiled`), stack layout tests (`stack`, `stackobj2`, `stackobj3`), linker tests (`link*`), environment specific ones (`winbatch`), and bigint speed / gc sensitive timeouts (`divmod`, `heapsampling`, `init1`, `peano`, `chanlinear` / `maplinear` under load). these are known gaps, none of them give silently wrong answers.

## where the semantics bend

- **ranging over a function runs it to the end before the first value is used.** a yield in the middle of a function cant be resumed where it stopped, so a sequence that never ends cant be walked.
- **goroutines and channels are cooperative.** a program waiting on one just runs it instead of leaving it to another thread. concurrency is correct but the *timing* isnt the timing of the go program. dont rely on interleavings.
- **exported calls run on the calling thread.** a function handed to js runs with the scheduler handling whatever it waits on. its not on its own goroutine, and a fault in it leaves the programs goroutines where they were.

- **some stdlib packages are built from go's source.** the ones listed in the changelog (`compress/*`, `mime`, `encoding/asn1` and friends) are compiled like a dependency. a single file importing one is compiled in a temporary module made for it (which needs a writable temp folder, so the browser playground can't).

## where the tooling bends

- **minify drops stack traces.** the line table that traces read isnt kept by `-minify`, so a minified program names no go places.
- **`go2js test` is single threaded.** a parallel test says so and waits for its peers, and benchmarks measure what the js took, not what go would have taken.
- **external test packages arent run.** a test in `package subject_test` is skipped, and so are fuzz targets.
- **benchmark allocs are zero.** js doesnt hand out memory like go does, so a benchmark asking about allocation is told zero.

## where the runtime bends

- **`math` is exact only where go's own code is portable.** go writes `Exp`, `Exp2` and `Log` as assembly on amd64 and arm64, with a portable fallback that rounds differently, so no js can match `go run` on those builds bit for bit. everything built on them (`Exp`, `Exp2`, `Log`, `Log2`, `Log10`, `Pow`, `Sinh`, `Cosh`, `Tanh`, `Asinh`, `Acosh`, `Erf`, `Erfc`, `Erfinv`, `Erfcinv` and the rest) can be one unit in the last place off. the other transcendental functions are ported from go's portable source and match `go run` on amd64 and arm64 bit for bit: `Cbrt`, `Sin`, `Cos`, `Sincos`, `Tan`, `Asin`, `Acos`, `Atan`, `Atan2`, `Log1p`, `Expm1`, `Atanh`. `Sqrt`, `Ldexp`, `Float64bits` and similar are exact. if your program tests one of the inexact ones for exact equality against a `go run` built for another architecture you can still see a difference.
- **`unsafe` has no raw bytes.** `unsafe.Sizeof`, `Alignof` and `Offsetof` are compile-time constants. `Pointer` and `Uintptr` conversions carry a stable address token, and `Slice`, `SliceData`, `String` and `StringData` rebuild a view from the run an address came from. values agree with go but the digits of an address dont. `unsafe.Add` is refused with a "not available" error because a js value has no bytes to step over.
- **`regexp` only takes RE2.** a pattern go would reject is refused instead of quietly compiled wrong, and ecmascript-only syntax never reaches the compiled program. the error isnt always worded like go's, and two edges are left like js has them: a `{` that opens no quantifier is a literal in go but a js error, and a repeat count above go's limit of 1000 is refused by go but accepted here.
- **`Regexp.Longest` is recorded but ignored.** a program asking for leftmost-longest still runs, but a choice between two matches with the same start goes the shorter way, which is what go does before `Longest` is asked for. patterns that say what they want with their own operators are fine.
- **quoted runes outside the bmp.** `strconv.QuoteRune` on an astral rune reports what the rune is and prints a literal escape. the lone-surrogate form of a string doesnt round-trip.
- **addresses.** `%p` and the verbs that print a pointer, channel or function as a number show where the value sits, and js doesnt know that. go2js gives each such value a stable fake address shaped like a go one, so the form is right and the digits are not. an address in a `%p` line or in a refusal like `%!s(*int=0x...)` will never match a `go run`. a nil pointer, channel or function is the one case that matches: zero address `0`.
- **a nil slice or map from a runtime helper passed straight into a call prints `<nil>`.** `fmt.Println(os.ReadFile(path))` prints `<nil>` for the nil bytes where go prints `[]`, because the results get spread into the printers arguments before a value of the declared kind exists. store them first (`data, err := os.ReadFile(path)`) and it prints `[]`. functions written in the program itself are fine.

## stuff thats just not there yet

`go run ./tools/stdlib-gaps` lists every package-level name the runtime does **not** answer for. a name in the missing column is a compile error, not a silent wrong answer. a name in the covered column is in the runtime registry, which includes deliberately refused names and report-only types, so being covered doesnt promise your program compiles. the real limit is: whatever the report still says is missing, plus the stuff above.

- **`html/template` is refused.** its whole job is escaping each value for the context it lands in, and the js runtime does no contextual escaping. answering it would write unescaped html, an xss hole go never had. a program importing it doesnt compile and says why. escape the values yourself or use `text/template`.
- **a lot of the standard library isnt wired up at all.** for example `compress/*`, `archive/*`, `encoding/xml`, `encoding/gob`, `encoding/pem`, `encoding/base32`, a lot of `crypto/*`, `go/*`, `image/*`, `mime/*`, `net/mail`, `net/smtp`, `net/rpc`, `net/textproto`, `text/scanner`, `container/ring`, `hash/maphash`, `unique`, `expvar`. importing one is a compile error. the generated [stdlib-support.md](stdlib-support.md) only covers packages the runtime knows about.

## when parity cant be exact

sometimes the two runtimes cant agree on a detail and thats fine. goroutine timing, minified stack traces and benchmark allocation counts are the three agreed exceptions. anything else is a bug.
