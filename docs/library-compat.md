# go libraries that compile

these are real third-party go libraries. each one has a small program in [tests/labs](../tests/labs) that uses it, and `scripts/labs.sh` builds that program twice (`go run` and go2js + node) and fails if the output differs by a single byte. the `labs` ci job runs it on every push and once a week, so if a library is in this table and ci is green, it passes.

| library | what the lab does |
|---|---|
| github.com/spf13/pflag | flag sets, typed flags, parse errors, usage text |
| github.com/spf13/cobra | command tree, subcommands, flags, help and error output |
| github.com/google/uuid | parse, format, versions 4 and 5, validation |
| github.com/Masterminds/semver/v3 | parse, compare, constraints |
| github.com/mitchellh/mapstructure (v1 and v2) | decode into structs with maps, slices, nested structs, pointers, error text |
| go.yaml.in/yaml/v4 | unmarshal into structs and maps, marshal back, syntax errors, `yaml.Node` |
| github.com/spf13/viper | config reading |
| github.com/google/go-cmp | diffs of structs and maps |
| github.com/sirupsen/logrus | text and json logging |
| github.com/mattn/go-runewidth | width of ascii, wide and combining characters |
| github.com/BurntSushi/toml | decode structs with maps of structs, slices, nested structs |

two older ones that were run by hand and have no lab yet: github.com/shopspring/decimal and github.com/dustin/go-humanize.

## what a pass means

only that the output of that one program is identical. it doesnt mean every function of the library works. a library is as good as the standard library parts it uses, see [limitations](limitations.md) for what is missing.

## adding one

1. make `tests/labs/<name>/` with a `main.go` that exercises the library and prints results, and a `go.mod` (`go mod tidy` fills in `go.sum`).
2. add the name to the loop at the bottom of `scripts/labs.sh`.
3. run `./scripts/labs.sh`. if it differs, shrink the difference to a tiny single-file program, fix go2js, and add a parity test in `tests/integration`.
4. add the library to the table above only once it passes.
