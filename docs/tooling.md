# tooling

go2js is a command line compiler. this page is about how it fits with the js tools you probably already use, and where it doesnt.

## command line

```sh
go2js -module esm -o program.mjs .          # es module
go2js -module commonjs -o program.js .      # commonjs module
go2js -module iife -o program.js .          # plain script for a page
go2js -html -o page.html .                  # page wrapped around the program
go2js serve -addr 127.0.0.1:8080 .          # rebuild on change and serve
go2js -sourcemap -minify -o app.mjs .       # inline map, shorter output
```

program and runtime end up in one file. the runtime imports nothing, so you can copy it, serve it or bundle it without any extra files.

## source maps

`-sourcemap` adds an inline source map with the go file and line for each statement. node and browser devtools read it, so stack traces show the go function and line. `go2js test` writes maps for its own generated program too.

## module formats

- `esm` is the default, and what a bundler wants.
- `commonjs` is for `require` and node's default loader.
- `iife` is for a plain `<script>` with no module system. `-html` picks this unless you ask for `-module esm` yourself, since a page runs a program as a script unless theres a reason not to.

## build tags

the compiler reads files like the go tool would for `GOOS=js` and `GOARCH=wasm`, because thats the machine the program runs on. so `//go:build js` is true, `//go:build linux` is false, and `main_linux.go` is not part of the build. normal constraint syntax works, including `ignore`, `!`, `&&`, `||` and parentheses.

## `//go:embed`

`//go:embed` on a `string` or `[]byte` gets resolved at build time. the files are read from the package dir and written into the js as a literal, bytes intact. wildcards expand, and a plain `string` or `[]byte` needs exactly one match, same limit as go.

`embed.FS` is a compile error. its a filesystem and a js bundle doesnt have one, and pretending its empty would give wrong answers instead of missing ones. use a string or `[]byte` for a single file, or pass the data in with `-shim` if you really need a filesystem.

## cgo, assembly, native packages

a package that calls c, or is assembly without a go fallback for the machine, cant be translated. the compiler refuses it and names the package. the way around it is `go2js bind` / `go2js stubgen`: describe the api in a `.stub` file, write the js behind it in a shim, compile with `-stubs` and `-shim`.

## bundlers

no official vite or esbuild plugin yet. compile first, bundle second:

```sh
go2js -module esm -o src/program.mjs .
npx vite build      # or: npx esbuild src/main.js --bundle --outfile=out.js
```

`src/main.js` imports `./program.mjs`, which starts the go program. the generated module imports nothing from `node_modules`, so the bundler has nothing to resolve for it.

**tree-shaking doesnt work on the runtime.** the generated file starts the program when its loaded and the runtime is one big unit the program can reach from anywhere. a bundler cant tell which helpers you use so it keeps all of them. a tiny program still carries the whole runtime. `-minify` makes it shorter and `-readable` splits it from the program so you can read it, but neither removes unused stuff.

## wasm playground

the page in `playground/` is the compiler itself built for the browser with `scripts/playground.sh` (needs `WASI_SDK_PATH`). its a separate program, not a mode of the cli, and it compiles whatever you paste in without any go toolchain on the visitors machine.
