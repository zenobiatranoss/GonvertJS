# handing go functions to javascript

this is why most people use go2js: write the real logic in go and call it from js. heres how it works.

## the short version

put a comment above a top-level function, with a name after it if you want a different one:

```go
//go2js:export total
func Total(values []int) int { /* ... */ }
```

compile to `.mjs` and import it from js:

```javascript
import { total } from "./app.mjs";

total([1, 2, 3]); // 6
```

## what gets exported

- **only top-level functions.** methods dont, nested or local functions dont. (a top-level `var` can be named in the comment and gets exported as the value it holds.)
- **the name.** just `//go2js:export` keeps the go name. `//go2js:export someOtherName` exports it as `someOtherName` while its still `Total` inside the go program.
- **names js already uses.** something like `null` gets a safe alias, go's `null` turns into `null$go2js` or similar. a name js cant reach at all (like `class-method`) exports nothing.

> a function named in the comment that isnt top-level is ignored, and so is a comment over a method. this is checked, not assumed.

## what the call is

a go function can wait (block on a channel, park goroutines, take a lock) so inside the compiled program its a generator. a bare generator is useless to js callers, so exports get wrapped:

```javascript
const Total$go2js_export = (...args) => go2jsCallFromJavaScript(Total, null, args);
export { Total$go2js_export as total };
```

`go2jsCallFromJavaScript` runs the call like a goroutine and from js its **synchronous**. the caller spins the cooperative scheduler until the call finishes or cant (every goroutine asleep, which go itself calls a deadlock). what you get back:

- **one return value**: that value.
- **several return values**: an array.

real output:

```javascript
import { Greet, add, pair, say } from "./app.mjs";

Greet("world");   // "hello world"   one string
add(2, 3);        // 5               one number
pair(10, 20);     // [10, 20]        two values as an array
say("hi");        // prints "say hi" no return value
```

so an exported function can use everything: goroutines, channels, `select`, locks, `defer`. its a real go function, not a toy.

## when it fails

an unrecovered panic is **thrown to the js caller** instead of killing the program. the compiled program keeps running afterwards, like a recovered panic in go.

## module formats

depends on `-module`:

| `-module` | what you get |
| --- | --- |
| `esm` (default) | `export { GoName$go2js_export as name };` named export you `import { ... } from` |
| `commonjs` | `module.exports.name = GoName$go2js_export;` |
| `iife` | nothing. an iife is an expression, nowhere to put exports |

a project build (`go2js <directory>` next to a `go.mod`) exports **only what the top-level package asks for**. packages below it are compiled as namespaces and not exported, so nothing leaks from dependencies.

## full example

```go
// main.go
package main

import "time"

// Fibonacci is the slow, honest version.
//
//go2js:export fibonacci
func Fibonacci(n int) int {
	if n < 2 {
		return n
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}

// WaitFor only returns after a timer runs out, to show an exported
// call can really block on the scheduler.
//
//go2js:export waitFor
func WaitFor(d time.Duration) {
	time.Sleep(d)
}

func main() {}
```

```sh
go2js main.go -o app.mjs
```

```javascript
// app.mjs
import { fibonacci, waitFor } from "./app.mjs";

waitFor(100);          // really waits, the scheduler runs the timer
console.log(fibonacci(10)); // 55
```

## gotchas

- the call is **synchronous for the caller**. calling an exported go function blocks the js thread until it returns or deadlocks. plan heavy stuff around that.
- its cooperative and single threaded, so the logic is right (channels, ordering) but programs that depend on goroutine interleaving may see a different schedule. same limitation as the rest of go2js.
- a call that parks every goroutine with nothing due fails with a deadlock error thrown to the caller, same one go would print.
- if the function you export never returns, neither does the call. test exported functions like you test goroutine heavy code.
