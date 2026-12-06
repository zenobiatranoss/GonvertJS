# what `go2js bind` has been tried on

only things that were actually run are marked as working. "declarations only" means the binding gets generated and compiles, but nobody ran a program against the library.

| library | result |
|---|---|
| browser (`-with dom`): canvas 2d, keyboard events, `requestAnimationFrame` | works, run in headless chromium ([examples/browser-game](../examples/browser-game)) |
| browser: webgl (triangle drawn, buffer overloads) | works in headless chromium (software gl) |
| three.js | works through an import map |
| matter.js | works |
| dayjs, nanoid | work |
| uuid (v4, v5, validate), zod (string, number, parse), axios (typed response, failed request, against a local server) | work, run in node |
| howler, p5, chart.js | declarations only |
| semver (41 functions, `SemVer` class) | works, run in node: valid, gt, satisfies, parse, coerce, diff, clean |
| lodash (295 functions) | works, run in node: chunk, uniq, sum, map, camelCase. types are mostly `any` (see below) |

known gaps: mapped types written with `keyof` or `in` become `any`. `Partial`, `Readonly`, `Required`, `Omit` and `Pick` are read as the type itself. generic collections (lodash) are `[]any`, and a whole number that js hands back inside an `any` is an `int` in go (`v.(int)`, not `v.(float64)`). a `Promise` stored in a property is left out (a parameter or callback result is just its value). pointers to bound structs dont work, value structs only.

platforms: tests ran on linux here. macos and windows run them in ci (`.github/workflows/portable.yml`) but i never ran them on those systems myself. the headless chromium check is manual.
