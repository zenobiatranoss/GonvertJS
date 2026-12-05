# Tooling

go2js is a command line compiler. This page says how it fits around the tools
a JavaScript project already uses, and where it does not.

## Command line

```sh
go2js -module esm -o program.mjs .          # an ES module
go2js -module commonjs -o program.js .      # a CommonJS module
go2js -module iife -o program.js .          # a script for a page
go2js -html -o page.html .                  # a page around the program
go2js serve -addr 127.0.0.1:8080 .          # rebuild on change and serve
go2js -sourcemap -minify -o app.mjs .       # inline map, shortened output
```

The program and the runtime are written into one file. The runtime has no
imports of its own, so the file can be copied, served or bundled without a
companion.

## Source maps

`-sourcemap` appends an inline source map that names the Go file and line for
each statement. Node and a browser's developer tools read it, so a stack trace
names the Go function and the line it was written on. `go2js test` writes maps
for its own generated program too.

## Module formats

- `esm` is the default and is what a bundler should be given.
- `commonjs` is for `require` and for Node's default loader.
- `iife` is for a plain `<script>` with no module system. `-html` chooses this
  unless `-module esm` was asked for explicitly, because a page runs a
  program as a script unless it has a reason not to.

## Build tags

The compiler reads a file as the Go tool would read it for `GOOS=js` and
`GOARCH=wasm`, which is the machine the program runs on. So `//go:build js` is
true and `//go:build linux` is false; a file named `main_linux.go` is not part
of the build. The ordinary build constraint syntax is honoured, including
`ignore`, `!`, `&&`, `||` and parentheses.

## `//go:embed`

A `//go:embed` directive over a `string` or a `[]byte` is answered at build
time: the named files are read from the package directory and written into the
JavaScript as a literal, bytes intact. Wildcards are expanded, and a plain
`string` or `[]byte` needs exactly one match, the same limit Go puts on it.

`embed.FS` is refused with a compile error. An `embed.FS` is a filesystem, and
a JavaScript bundle has none; pretending it were empty would be a wrong answer
rather than a missing one. Use a string or a `[]byte` for a single file, or
pass the data through `-shim` if a real filesystem is what the program needs.

## cgo, assembly and native packages

A package that calls into C, or is written in assembly with no Go half for the
machine, cannot be translated from source. The compiler refuses it and names
the package. The way through is the one `go2js bind` and `go2js stubgen`
support: describe the API in a `.stub` file, write the JavaScript behind it in
a shim, and compile with `-stubs` and `-shim`.

## Bundlers

There is no official Vite or esbuild plugin yet. The supported arrangement is
to compile first and bundle second:

```sh
go2js -module esm -o src/program.mjs .
npx vite build      # or: npx esbuild src/main.js --bundle --outfile=out.js
```

`src/main.js` imports `./program.mjs`, which starts the Go program. The
generated module does not import anything from `node_modules`, so the bundler
has nothing to resolve for it.

**Tree-shaking does not apply to the runtime.** The generated file starts the
program when it is loaded, and the runtime is a single unit that the program
can reach from anywhere; a bundler cannot tell which helpers a given program
uses, so it keeps them all. A small program therefore carries the whole
runtime. `-minify` shortens it, and `-readable` splits it from the program for
reading, but neither removes what is not used.

## WebAssembly playground

The page under `playground/` is the compiler itself built for the browser with
`scripts/playground.sh` (it needs `WASI_SDK_PATH`). It is a separate program,
not a mode of the command line, and it compiles the source pasted into it
without running a Go toolchain on the visitor's machine.
