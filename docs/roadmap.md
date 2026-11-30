# Roadmap

Where the project has been, where it's going, and what stands between. The
status of each item is kept honest by the tests: a row is only done when a
parity test says so.

## Phase 1 — make it trustworthy (done)

The compiler checks like Go, the runtime answers for the core language, and
the parity test is the one rule everything lives by.

- [x] **Semantic checking.** Programs that wouldn't compile in Go don't
  compile here, with real Go-style errors.
- [x] **Core language.** Types, interfaces, generics, `defer`/`panic`/
  `recover`, goroutines and channels (cooperatively), maps, slices, ranges.
- [x] **The runtime.** Integers stay integers (BigInt beyond double range),
  stack traces name Go functions and source locations, sourcemaps work.
- [x] **The stdlib core.** `fmt`, `strconv`, `strings`, `bytes`, `sort`,
  `slices`, `cmp`, `math`, `time`, `os`, `io`, `encoding/*`, `net/http`,
  `regexp`, `reflect`, `sync`, `unicode/*`, hashes and crypto, templates.
  A full, generated inventory lives in
  [stdlib-support.md](stdlib-support.md).
- [x] **The parity loop.** `tests/integration` runs every example twice —
  `go run` and go2js + `node` — and fails on any output difference
  (573 parity tests today).

## Phase 2 — deepen the standard library (registry complete)

The gap report is the map for this phase: the runtime now answers for every
package-level exported name in the packages it tracks — **4241 of 4241 across
63 packages**. Registry coverage is reachability, not a promise of full
behavioral parity; the work that remains is proving each covered name with a
parity test and writing down the caveats that cannot be exact.

| target | why it's next | status |
| ------ | ------------- | ------ |
| `strconv` | formatting edge cases are the highest-leverage parity | **100% registry coverage**; formatting, quote family, `ParseFloat` rounding and error sentinels have parity tests |
| `fmt` | the printing verbs are what most programs reach for | **100% registry coverage**; `%v`, `%+v`, `%#v`, `%q`, `%c`, `%g`, `%e`, `%f`, width and precision have parity tests |
| `math` | pure functions, no I/O, ideal parity tests | **100% registry coverage**; portable-source functions match bit-for-bit, while results that rest on platform assembly may differ by a unit in the last place (see `limitations.md`) |
| `math/big` | `Int`, `Float`, `Rat` — no JS equivalent exists | **100% registry coverage**; `Int`, `Float`, `Rat` and `ErrNaN` have parity tests; a few constructors remain coverage stubs |
| `time` | everyone formats dates | **100% registry coverage**; layouts, parsing, formatting, durations and ISO weeks have parity tests; `LoadLocationFromTZData` remains a coverage stub |
| `net/http` | the flagship package | **100% registry coverage**; handlers, requests, recorder, client and server shapes have parity tests |
| `strings`, `bytes` | daily drivers | **100% registry coverage**, including `ToLowerSpecial`, `ToTitleSpecial` and `ToUpperSpecial` with built-in and custom special cases |
| `reflect` | type machinery is deep but self-contained | **100% registry coverage**; Type and Value identity has parity tests, while `MakeFunc` remains refused |

Anything you want to move up the list is a contribution: `stdlib-gaps` says
what's missing, the contributing guide says how to add it, the parity test
says when it's done.

## Phase 3 — grow the toolchain (mostly done)

The tool stops being a script and starts being a project with a release
route.

- [x] **The CLI.** Default compile action plus `test`, `bind`, `stubgen`,
  `serve` and `version`; `-o`, `-minify`, sourcemaps, `-html` and module formats.
- [x] **`stdlib-gaps`.** The gap-report tool and its generated
  `docs/stdlib-support.md`, so the missing surface is always visible.
- [x] **Scripts.** `scripts/` holds the build, check, smoke, test-one,
  example-refresh and release scripts.
- [x] **CI.** `.github/workflows` builds, vetts, checks formatting, checks
  generated docs and runs the whole suite on every push and PR.
- [x] **Release automation.** Tag → build matrix → published binaries and
  checksums, via `.github/workflows/release.yml`.

## Phase 4 — reach further (queued)

The ideas that need the phases above to be solid first:

- a **self-hosted browser demo** (compiling go2js with itself; the playground
  itself is already live);
- an **asm.js / WASM backend** (a bigger lift — the runtime is JavaScript,
  not an instruction set);
- **[x] `go2js serve`** — dev server at `127.0.0.1:8080` (`-addr`, `-module`),
  rebuilding on saved `.go` and `go.mod` changes;
- a **regression fuzz harness** committed to the tree (the manual parity
  programs that lived in `/tmp` deserve a permanent home).

## Definition of done — v1.0

The point the project is allowed to stop. It is deliberately *not* a claim of
100%; it is the line where the project is a finished, trustworthy thing at a
fixed scope, and everything past it is a new version. A box is checked only
when the tests and the generated report say so, never by intent.

- [ ] **The core is clean.** Phase 1 holds and no parity defect is known in the
  covered surface: every bug found is fixed with a regression test, and the
  only output differences left are the ones written down as deliberate
  limitations — the concurrency timing, the minified stack traces, the
  benchmark allocation counts and the last-bit differences in `math`'s special
  functions.
- [x] **The supported set is named and deep.** The README lists the packages
  the runtime officially answers for, and every package in that set answers
  100% of the package-level exported names in the generated report: **4241 of
  4241 names (100%) across 63 packages**, with no package below 100%. The
  numbers come from `docs/stdlib-support.md`, generated by `tools/stdlib-gaps`;
  they describe registry reachability, while the parity suite is what proves
  behavior.
- [ ] **Nothing outside the set lies.** A name the runtime does not answer
  fails to compile with a clear "not available" error; no name silently returns
  a wrong answer.
- [x] **The gates are green.** `./scripts/check.sh` and `./tests/goroot/run.sh`
  both pass.
- [ ] **The docs match the code.** README, `limitations.md`, this roadmap and
  `stdlib-support.md` describe what the runtime actually does.
- [ ] **It is released.** Tag `v1.0.0` through `scripts/release.sh`, with the
  supported set frozen in the release notes.

When every box is checked, the project stops here. New work becomes v1.1, not a
change to this line.

## The rule

Every row above moves only when a parity test proves it. That's the whole
method — the roadmap is just the list of places that rule still has to be
applied.
