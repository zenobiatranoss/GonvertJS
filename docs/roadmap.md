# roadmap

where the project has been, where its going, and whats in the way. a row only counts as done when a parity test says so.

## phase 1: make it trustworthy (done)

the compiler checks like go, the runtime handles the core language, and the parity test is the one rule everything follows.

- [x] **semantic checking.** programs that wouldnt compile in go dont compile here, with real go-style errors.
- [x] **core language.** types, interfaces, generics, `defer`/`panic`/`recover`, goroutines and channels (cooperative), maps, slices, ranges.
- [x] **the runtime.** integers stay integers (bigint past double range), stack traces name go functions and source locations, sourcemaps work.
- [x] **stdlib core.** `fmt`, `strconv`, `strings`, `bytes`, `sort`, `slices`, `cmp`, `math`, `time`, `os`, `io`, `encoding/*`, `net/http`, `regexp`, `reflect`, `sync`, `unicode/*`, hashes and some crypto, templates. full generated list in [stdlib-support.md](stdlib-support.md).
- [x] **the parity loop.** `tests/integration` runs every example twice, `go run` and go2js + `node`, and fails on any output difference.

## phase 2: deepen the stdlib (registry complete)

the gap report is the map. the runtime answers for every package-level exported name in the packages it tracks: **4260 of 4260 across 64 packages**. thats reachability, not a promise of full behavior parity. whats left is proving each covered name with a parity test and writing down the caveats that cant be exact.

| target | why | status |
| ------ | --- | ------ |
| `strconv` | formatting edge cases matter most for parity | **100% registry coverage**. formatting, quote family, `ParseFloat` rounding and error sentinels have parity tests |
| `fmt` | printing verbs are what most programs use | **100% registry coverage**. `%v`, `%+v`, `%#v`, `%q`, `%c`, `%g`, `%e`, `%f`, width and precision have parity tests |
| `math` | pure functions, easy to test | **100% registry coverage**. portable-source functions match bit for bit, results that depend on platform assembly can be a unit in the last place off (see `limitations.md`) |
| `math/big` | `Int`, `Float`, `Rat`, js has nothing like it | **100% registry coverage**. `Int`, `Float`, `Rat` and `ErrNaN` have parity tests, a few constructors are still coverage stubs |
| `time` | everybody formats dates | **100% registry coverage**. layouts, parsing, formatting, durations and iso weeks have parity tests. `LoadLocationFromTZData` is a stub |
| `net/http` | the big one | **100% registry coverage**. handlers, requests, recorder, client and server shapes have parity tests |
| `strings`, `bytes` | used daily | **100% registry coverage**, including `ToLowerSpecial`, `ToTitleSpecial`, `ToUpperSpecial` with built-in and custom special cases |
| `reflect` | deep but self-contained | **100% registry coverage**. Type and Value identity has parity tests, `MakeFunc` is refused |

if you want something higher on the list, send a pr. `stdlib-gaps` shows whats missing, CONTRIBUTING.md says how to add it, the parity test says when its done.

## phase 3: toolchain (mostly done)

- [x] **the cli.** default compile plus `test`, `bind`, `stubgen`, `serve` and `version`. `-o`, `-minify`, sourcemaps, `-html` and module formats.
- [x] **`stdlib-gaps`.** the gap report tool and its generated `docs/stdlib-support.md`.
- [x] **scripts.** `scripts/` has build, check, smoke, test-one, example-refresh and release scripts.
- [x] **ci.** `.github/workflows` builds, vets, checks formatting, checks generated docs and runs the whole suite on every push and pr.
- [x] **release automation.** tag, build matrix, published binaries and checksums via `.github/workflows/release.yml`.

## phase 4: further out

stuff that needs the phases above to be solid first:

- real third-party libraries as a compatibility matrix in ci (the labs in `tests/labs` are the start of it)
- a self-hosted browser demo (the playground is already live)
- an asm.js / wasm backend. big lift, the runtime is js not an instruction set
- [x] `go2js serve`: dev server at `127.0.0.1:8080` (`-addr`, `-module`), rebuilds on saved `.go` and `go.mod` changes
- a regression fuzz harness in the tree (the manual parity programs that lived in `/tmp` need a real home)

## definition of done for v1.0

the point where the project is allowed to stop. its *not* a claim of 100%. its the line where the thing is finished and trustworthy at a fixed scope, and anything after is a new version. a box gets checked only when the tests and generated report say so.

- [ ] **the core is clean.** phase 1 holds and no parity bug is known in the covered surface. every bug found is fixed with a regression test, and the only output differences left are the written-down ones: concurrency timing, minified stack traces, benchmark allocation counts and last-bit differences in `math`'s special functions.
- [x] **the supported set is named and deep.** the readme lists the packages the runtime officially answers for and every package in that set answers 100% of the exported names in the generated report: **4260 of 4260 names across 64 packages**. numbers come from `docs/stdlib-support.md`, generated by `tools/stdlib-gaps`. thats registry reachability, the parity suite is what proves behavior.
- [ ] **nothing outside the set lies.** a name the runtime doesnt answer fails to compile with a clear "not available" error, no name silently returns a wrong answer.
- [x] **the gates are green.** `./scripts/check.sh` and `./tests/goroot/run.sh` both pass.
- [ ] **the docs match the code.** readme, `limitations.md`, this roadmap and `stdlib-support.md` say what the runtime really does.
- [ ] **its released.** tag `v1.0.0` through `scripts/release.sh`, with the supported set frozen in the release notes.

when every box is checked the project stops there. new work becomes v1.1, not a change to this line.

## the rule

every row above moves only when a parity test proves it. thats the whole method, the roadmap is just the list of places where that rule still has to be applied.
