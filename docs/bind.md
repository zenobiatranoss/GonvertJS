# calling js libraries from go (`go2js bind`)

`go2js bind` writes what a go program needs to use a js library: go declarations the type checker reads, and the js behind them that calls the library. it reads the typescript declaration files (`.d.ts`) the package ships, or the ones definitelytyped wrote (`@types/...`), so most npm packages need nothing written by hand.

```bash
npm install three @types/three
go2js bind -o stubs three                 # finds the declaration files in node_modules
go2js -stubs stubs -shim stubs/three.js -module commonjs -o program.js .
node program.js
```

```go
import "npm/three"

v := three.NewVector3(3, 4, 0)
fmt.Println(v.Length())               // 5

scene := three.NewScene()
mesh := three.NewMesh(three.NewBoxGeometry(1, 1, 1, 1, 1, 1), three.NewMeshBasicMaterial())
scene.Add(mesh)                       // a Mesh is an Object3D, so it is taken
```

that runs against the real three.js. vector math, a scene, a camera and a mesh give the numbers three.js gives. about 300 constructors and 450 types from its declarations get written in a fifth of a second.

other ways to give it the description:

```bash
go2js bind -dts lib.d.ts,more.d.ts -o stubs name   # declaration files you name
go2js bind -o stubs description.json               # a description written by hand (below)
```

options: `-dir` (where the package is installed), `-name` (the go package name), `-import` (the import path, `npm/<package>` by default).

## the description

```json
{
  "name": "gadget",
  "import": "npm/gadget",
  "constants": [{"name": "VERSION", "type": {"kind": "string"}, "value": "\"2.5\""}],
  "functions": [
    {"name": "greet", "params": [{"name": "name", "type": {"kind": "string"}}],
     "result": {"kind": "string"}}
  ],
  "classes": [{
    "name": "Vec",
    "constructor": [{"name": "x", "type": {"kind": "number"}}, {"name": "y", "type": {"kind": "number"}}],
    "methods": [{"name": "add", "params": [{"name": "other", "type": {"kind": "class", "name": "Vec"}}],
                 "result": {"kind": "class", "name": "Vec"}}],
    "properties": [{"name": "x", "type": {"kind": "number"}}],
    "statics": [{"name": "origin", "result": {"kind": "class", "name": "Vec"}}]
  }]
}
```

then the go program says:

```go
import "npm/gadget"

v := gadget.NewVec(1, 2)
w := v.Add(gadget.VecOrigin())
w.SetX(7)
fmt.Println(gadget.Greet("go2js"), w.X())
```

## how js turns into go

| js | go |
|---|---|
| `number` | `float64` (`integer` in the description: `int`) |
| `string`, `boolean` | `string`, `bool` |
| `any` | `any` |
| `T[]` | `[]T` |
| a class | a struct, used as `*Class`. `NewClass(...)` makes one |
| a property | `Name()` and, unless read only, `SetName(v)` |
| a static method | `ClassName(...)`, like `VecOrigin()` |
| a callback | `func(...)`. the library calls it and it can return a value |
| rest parameters | a variadic parameter |

one js object is always the same go pointer, so `a == b` means what it says.

## kinds of a class

go has no subclasses, so a class that other classes extend is taken by an interface where a parameter wants it: a parameter declared as `Object3D` is `Object3DLike`, and any `*Mesh`, `*Scene` and so on fit. going the other way, `mesh.AsObject3D()` sees a class as one of its kinds, and `obj.AsMesh()` gives the class if the object really is a `Mesh` and `nil` if not. an object the library gives back is always the most specific class it is, so `scene.Children()[0].AsMesh()` works.

## optional parameters

a parameter that can be left out becomes a variadic one at the end, so the go program passes as many as it wants and the library gets exactly those: `three.NewPerspectiveCamera(75, 1.5)`, near and far planes left to the library. if they have different types its `...any`.

## namespaces and objects with members

`namespace MathUtils { function degToRad(...) }` and `const MathUtils: { degToRad(...) }` are an object with functions and values, so go gets a value with those as methods: `three.MathUtils.DegToRad(180)`.

## options objects

an interface that is only data (fields, no methods) and an object type written inside a signature (`{ size?: number }`) become go structs, and the library gets an object with the same fields:

```go
r := three.NewWebGLRenderer(three.WebGLRendererParameters{Antialias: true, Alpha: true})
```

- a field left at its zero value (`false`, `0`, `""`, nil slice or pointer) is left out of the object so the library uses its own default. to send a zero on purpose, name the field in `Explicit`: `three.WebGLRendererParameters{Depth: false, Explicit: []string{"Depth"}}` sends `depth: false`.
- fields can be other structs, slices, library classes and callbacks (`OnDone: func(n float64) {...}`).
- an object the library gives back (`renderer.Size()`) comes back as the struct.
- an object type written in a signature is named after where it sits: the `size` parameter of `Renderer.resize` is `RendererResizeSize`.
- an interface that a class implements or extends stays a class, since a parameter taking it must take that class too. `Partial`, `Readonly`, `Required`, `Omit`, `NonNullable`, `Awaited` and `Pick` are read as `T`. `keyof`/`in` mapped types and generic collections stay `any`/`[]any`.

## library shapes and types

- **a library that is itself a function** (`export = dayjs` with a `namespace dayjs`, like dayjs, express, moment and lots of others) is called as `Call(...)`: `dayjs.Call("2024-03-05").Add(2, "day")`. the namespace's classes, interfaces and functions belong to the package.
- **`export default value`** is read from the module's `default`, which is what axios does.
- **`Record<string, T>` and `{ [key: string]: T }`** are `map[string]T`.
- **typed arrays** (`Uint8Array`, `Float32Array`, ...) are slices of the number they hold (`[]byte`, `[]float32`).
- **`<T extends string>`** is a `string` where `T` is used, so `nanoid()` gives a `string`.
- **`ns.Type`** is the `Type` of the module.
- a function or value that has the same name as a class in the package gets `Func` or `Value` added (`AxiosValue` is the `axios` object, `Axios` the class).
- the mark a class carries that lets a parameter take any kind of it is `KindOfX()`, so a library's own `isX` property is a separate method.
- renaming a package on import works (`import m "npm/matter-js"`).

tried on real packages: three.js, matter.js (a falling box lands where it should), dayjs, nanoid, uuid, axios, howler, p5, chart.js, zod and some others. packages whose types are spread over files that re-export each other with `import x = require(...)` (semver) or `/// <reference>` (lodash) are read and run in node. mapped types written with `keyof` or `in` are still `any`.

## the browser

go2js comes with a binding for the browser so a program that draws or plays sound needs nothing else:

```go
package main

import "dom"

func main() {
	doc := dom.DocumentValue
	canvas := doc.CreateElement("canvas").AsHTMLCanvasElement()
	canvas.SetWidth(400)
	canvas.SetHeight(300)
	doc.Body().AppendChild(canvas)

	ctx := canvas.GetContext("2d")
	x := 0.0

	var frame func(t float64)
	frame = func(t float64) {
		ctx.ClearRect(0, 0, 400, 300)
		ctx.SetFillStyle("tomato")
		ctx.FillRect(x, 100, 40, 40)
		x += 2
		dom.RequestAnimationFrame(frame)
	}

	dom.RequestAnimationFrame(frame)

	dom.WindowValue.OnKeydown(func(e *dom.KeyboardEvent) { println("key", e.Key()) })
}
```

```sh
go2js -with dom -o game.html main.go
```

- covers the document, 2d canvas, images and audio elements, keyboard, mouse, touch, wheel and pointer events, `localStorage`, `performance`, `navigator`, `location` and `AudioContext`.
- an event is a method named after it: `OnKeydown(func(e *dom.KeyboardEvent) {...})` is `addEventListener("keydown", ...)`, and the event comes as the class it is.
- a callback (`requestAnimationFrame`) is a go function.
- `AsHTMLCanvasElement()` tells an element as the element it is, and gives nil for another kind.
- **webgl** works: `canvas.GetContextWebgl()` and `GetContextWebgl2()` give the context (an overload told apart by a string, like `getContext("webgl")`, becomes a method named after it: `GetContextX2d`, `GetContextWebgl`). where the browser takes bytes there is one function per array kind: `gl.BufferDataFloat32(target, []float32{...}, usage)`, `BufferDataUint16` for indices. the array is copied, so a function the browser writes into (`readPixels`) doesnt fill the slice you gave it. shaders, programs and buffers are `any`.
- its cut from typescript's `lib.dom.d.ts` by `scripts/gen-bindings.sh`, so a cut of another size is made the same way as any other library:

```sh
go2js bind -global -dts node_modules/typescript/lib/lib.dom.d.ts -name dom \
    -only document,window,HTMLCanvasElement,CanvasRenderingContext2D -depth 2
```

`-global` says what is declared is already there so nothing gets loaded. `-only` keeps the names and what they reach, `-depth` says how far from those names to follow (0 for no limit). big libraries get cut down to what a program uses.

## a page that uses an npm library

a library bound with `-module esm` is imported by the program and the page finds it with an import map. `-html` writes the map, and a library thats not named is looked up on esm.sh:

```sh
go2js bind -module esm three
go2js -stubs stubs -shim stubs/three.js -module esm -importmap three=/three.module.js -o index.html .
```

(pass `-module esm` with `-html` so the page is a module. without it the page is one plain script, like before.)

## promises

a function that gives a `Promise<T>` is a go function that waits for it and gives `(T, error)` (or just `error` for `Promise<void>`). the goroutine that calls it waits and every other goroutine keeps going. a rejected promise or a call that throws becomes the error.

```go
body, err := fetchlib.Get("https://example.com")   // Get(url): Promise<string>
```

the stub marks such a function with `//go2js:async` and a call to it waits. same marker works in a hand written stub, if its shim function is a generator that waits with `yield*`.

## whats left out

anything go cant say yet is left out, and `go2js bind` prints each one with the reason so nothing disappears silently. right now that means: a `Promise` as a parameter, a property or a callback's result, callbacks the library returns to go, maps, `keyof`/`in` mapped types and generic collections (`[]any`), and a name go already uses for something else in the package.

## commonjs and es modules

by default the library is loaded with `require` and the program is compiled with `-module commonjs`. a package that only ships as an es module, or one that warns about `require` (three.js does), is bound with `-module esm`: the shim imports it with `import` and the program is compiled the same way.

```sh
go2js bind -module esm three
go2js -stubs stubs -shim stubs/three.js -module esm -o program.mjs .
node program.mjs
```
