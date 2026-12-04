# Official Go `// run` tests

Go `go1.24.4`: **117 of 137 pass (85.4%)**. Generated manually from `tests/goroot/corpus/run.py` output + targeted reruns (full rerun was load-flaky); do not treat as a clean full-run result.

| Test | Result | Why |
|---|---|---|
| `235` | pass |  |
| `alias1` | pass |  |
| `align` | pass |  |
| `append` | pass |  |
| `armimm` | pass |  |
| `atomicload` | pass |  |
| `bigalg` | pass |  |
| `bigmap` | pass |  |
| `blank` | pass |  |
| `chancap` | pass |  |
| `chanlinear` | pass |  |
| `char_lit` | pass |  |
| `clear` | pass |  |
| `closedchan` | pass |  |
| `closure` | pass |  |
| `closure1` | pass |  |
| `closure2` | pass |  |
| `closure4` | pass |  |
| `closure7` | pass |  |
| `cmp` | FAIL | unsafe / raw memory (Pointer, StringHeader, SliceHeader, uintptr tricks) |
| `complit` | pass |  |
| `compos` | pass |  |
| `const` | pass |  |
| `const3` | pass |  |
| `const4` | pass |  |
| `const7` | pass |  |
| `const8` | pass |  |
| `convT2X` | pass |  |
| `convert` | pass |  |
| `convert4` | pass |  |
| `copy` | pass |  |
| `ddd` | pass |  |
| `decl` | pass |  |
| `defer` | pass |  |
| `deferfin` | FAIL | garbage collector and finalizers (a JavaScript heap can't be observed) |
| `defernil` | pass |  |
| `deferprint` | pass |  |
| `divide` | pass |  |
| `divmod` | FAIL | too slow (64-bit integer arithmetic through BigInt) |
| `env` | pass |  |
| `escape` | pass |  |
| `escape3` | pass |  |
| `finprofiled` | FAIL | a real gap in go2js |
| `float_lit` | pass |  |
| `float_lit2` | pass |  |
| `floatcmp` | pass |  |
| `for` | pass |  |
| `func` | pass |  |
| `func5` | pass |  |
| `func6` | pass |  |
| `func7` | pass |  |
| `func8` | pass |  |
| `gc` | pass |  |
| `gc1` | pass |  |
| `gc2` | pass |  |
| `gcgort` | pass |  |
| `gcstring` | pass |  |
| `goprint` | pass |  |
| `heapsampling` | FAIL | too slow (64-bit integer arithmetic through BigInt) |
| `helloworld` | pass |  |
| `if` | pass |  |
| `indirect` | pass |  |
| `init1` | FAIL | too slow (64-bit integer arithmetic through BigInt) |
| `initcomma` | pass |  |
| `initialize` | pass |  |
| `inline_literal` | pass |  |
| `int_lit` | pass |  |
| `intcvt` | pass |  |
| `iota` | pass |  |
| `linkmain_run` | FAIL | linker tests (need the Go toolchain's objects) |
| `linkobj` | FAIL | linker tests (need the Go toolchain's objects) |
| `linkx_run` | FAIL | linker tests (need the Go toolchain's objects) |
| `literal` | pass |  |
| `literal2` | pass |  |
| `makeslice` | pass |  |
| `mallocfin` | FAIL | garbage collector and finalizers (a JavaScript heap can't be observed) |
| `map` | pass |  |
| `mapclear` | pass |  |
| `maplinear` | pass |  |
| `method` | pass |  |
| `method3` | pass |  |
| `method5` | pass |  |
| `method7` | pass |  |
| `named` | pass |  |
| `nil` | pass |  |
| `nilptr` | pass |  |
| `nilptr2` | pass |  |

| `noinit` | pass |  |
| `nosplit` | pass |  |
| `peano` | FAIL | too slow (64-bit integer arithmetic through BigInt) |
| `print` | pass |  |
| `printbig` | pass |  |
| `range` | pass |  |
| `range3` | pass |  |
| `recover` | pass |  |
| `recover1` | pass |  |
| `recover2` | pass |  |
| `recover3` | pass |  |
| `recover4` | FAIL | syscall/mprotect/debug.SetPanicOnFault (raw memory fault handling) |
| `reflectmethod1` | pass |  |
| `reflectmethod2` | pass |  |
| `reflectmethod3` | pass |  |
| `reflectmethod4` | pass |  |
| `reflectmethod5` | pass |  |
| `reflectmethod6` | pass |  |
| `reflectmethod7` | pass |  |
| `rename` | pass |  |
| `reorder` | pass |  |
| `reorder2` | pass |  |
| `shift3` | pass |  |
| `sigchld` | pass |  |
| `simassign` | pass |  |
| `sizeof` | pass |  |
| `slicecap` | FAIL | unsafe / raw memory (Pointer, StringHeader, SliceHeader, uintptr tricks) |
| `stack` | FAIL | stack liveness / stack objects (no Go stack) |
| `stackobj` | FAIL | garbage collector and finalizers (a JavaScript heap can't be observed) |
| `stackobj2` | FAIL | stack liveness / stack objects (no Go stack) |
| `stackobj3` | FAIL | stack liveness / stack objects (no Go stack) |
| `strcopy` | pass |  |
| `string_lit` | pass |  |
| `stringrange` | pass |  |
| `struct0` | pass |  |
| `switch` | pass |  |
| `tinyfin` | FAIL | garbage collector and finalizers (a JavaScript heap can't be observed) |
| `turing` | pass |  |
| `typeswitch` | pass |  |
| `typeswitch1` | pass |  |
| `uintptrescapes3` | pass |  |
| `unsafe_slice_data` | pass |  |
| `unsafe_string` | pass |  |
| `unsafe_string_data` | pass |  |
| `unsafebuiltins` | FAIL | unsafe / raw memory (Pointer, StringHeader, SliceHeader, uintptr tricks) |
| `utf` | pass |  |
| `varinit` | pass |  |
| `winbatch` | FAIL | Go source tree / environment specific |
| `zerodivide` | pass |  |
| `zerosize` | pass |  |
