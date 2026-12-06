# contributing

one rule: **a change lands when the parity test passes.**

meaning a go program that uses your change has to print the same thing under `go run` and under go2js + node. the whole test suite is built around that.

## getting started

```sh
git clone <this repo>
cd go2js
go build ./cmd/go2js
go test ./...
```

you need go 1.24+ and node. nothing else. `scripts/check.sh` runs the whole gate (gofmt, vet, build, tests) and `scripts/smoke.sh` compiles every example and compares `go run` against `node`.

## tests

three parts:

- `tests/compiler`: parsing, checking, options, diagnostics.
- `tests/runtime`: runtime helpers and how generated programs behave.
- `tests/integration`: **the parity tests.** each one runs a go program twice, `go run` and compiled by go2js on node, and compares output byte for byte.

parity tests are the ground truth. adding a feature means adding a parity test first or at the same time.

the harness is in `tests/integration/stringer_scope_test.go`. `runParityTest(t, source)` writes the source to a temp dir, runs it through go, runs it through the compiler and node, and fails on any difference, printing both outputs and the generated js.

## layout

- `cmd/go2js`: the cli (compile + `test` subcommand).
- `compiler`: the compiler as a library. options, parsing, checking, emitting. you'll touch this most.
- `backend/javascript`: the runtime. the generated js lives inside these go files as string literals. `runtime.go` and `stdlib_packages.go` are the big ones.
- `examples`: sample programs, each dir has a `main.go` and the compiled `main.js` that `scripts/refresh-examples.sh` regenerates.
- `tools`: small go commands. `tools/stdlib-gaps` makes the report `docs/stdlib-support.md` is generated from.
- `scripts`: shell scripts for build/check/smoke/release.
- `runtime`, `types`: stuff the compiler and generated code share.

## conventions

- go code is `gofmt`ed. match whatever is around you.
- runtime js sits inside go files so it ships with the tool. edit the js in those string literals, there is no separate `runtime.js`. no backticks inside those raw strings.
- commit messages are one short line about what changed. look at `git log --oneline` and do the same. dont make a commit for every tiny edit.
- dont hand edit generated files. regenerate them.

## adding a stdlib function

most common contribution, so heres the whole path. say you want `strconv.AppendQuoteRuneToGraphic`.

1. **see whats registered.** `backend/javascript/stdlib.go` has the maps linking a `package.Func` name to its js helper (`strconvFuncs` is one). if the function isnt in a map the compiler doesnt know it.

2. **write the js helper.** in `backend/javascript/stdlib_packages.go` (or `runtime.go` if its core runtime stuff) write a `go2jsStrconv...` function with go's behavior. copy the style around it, one line comment saying what it does.

3. **register it.** add it to the right map in `stdlib.go`:

   ```go
   var strconvFuncs = map[string]string{
       // ...
       "AppendQuoteRuneToGraphic": "go2jsStrconvAppendQuoteRuneToGraphic",
   }
   ```

4. **multi-return functions.** if it returns more than one value (like `strconv.UnquoteChar`), add it to `multiReturnStdlibFuncs` in `stdlib.go` so the call gets expanded as a tuple.

5. **parity test.** add a `_parity_test.go` in `tests/integration/` that hits the edge cases, using `runParityTest`:

   ```sh
   go test ./tests/integration/ -run TestYourThing -v
   ```

6. **fail, then pass.** see what go prints that js doesnt, fix the helper, repeat until identical.

before opening a pr run the gate and regenerate the stdlib inventory:

```sh
scripts/check.sh
go run ./tools/stdlib-gaps -write docs/stdlib-support.md
```

## when parity cant be exact

sometimes the two runtimes cant agree and thats ok. already known:

- goroutine timing is cooperative, so programs that depend on interleaving may not match (the logic still has to).
- minified output drops the stack trace table.
- allocation counts in benchmarks are reported as zero.

if you hit something like this dont fight the test. write it around the behavior that is guaranteed and put the limit in `docs/limitations.md`.

## pr checklist

- [ ] `go build ./...` and `go test ./...` pass
- [ ] `gofmt -l .` is clean on files you touched
- [ ] parity test added or extended
- [ ] it fails before your fix and passes after
- [ ] docs updated if you changed what is supported (limitations, stdlib, readme)
- [ ] commit message is one short line like the rest of `git log`
