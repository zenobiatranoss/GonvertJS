package compiler

import (
	"fmt"
	"strings"
)

// how the output should look. build one with DefaultOptions and the With* helpers,
// then Validate before trusting it.
type Options struct {
	PackageName string
	// esm, commonjs or iife. a few aliases are accepted, see normalizeModule.
	Module    string
	SourceMap bool
	Minify    bool
	Strict    bool
	Pretty    bool
	Runtime   bool
	// an ecmascript edition like es2022. controls what syntax may be emitted.
	Target string

	// StackMegabytes, when above zero, has a program that is run by Node run on a
	// thread with a stack that big, which is what a program that calls itself
	// very deeply needs. It is left off by default, since the program then runs
	// on a thread of its own.
	StackMegabytes int
}

// pretty, strict, with runtime, esm, es2022. the settings most people want.
func DefaultOptions() Options {
	return Options{
		Module:  "esm",
		Strict:  true,
		Pretty:  true,
		Runtime: true,
		Target:  "es2022",
	}
}

// every With* returns a modified copy; the receiver is never touched.
func (o Options) WithPackageName(name string) Options {
	o.PackageName = strings.TrimSpace(name)
	return o
}

// lowercased and trimmed, not validated here.
func (o Options) WithModule(module string) Options {
	o.Module = strings.ToLower(strings.TrimSpace(module))
	return o
}

// adds an inline source map to the output.
func (o Options) WithSourceMap(enabled bool) Options {
	o.SourceMap = enabled
	return o
}

// turning minify on switches pretty off, because they contradict each other.
func (o Options) WithMinify(enabled bool) Options {
	o.Minify = enabled
	if enabled {
		o.Pretty = false
	}
	return o
}

// "use strict" prologue on or off.
func (o Options) WithStrict(enabled bool) Options {
	o.Strict = enabled
	return o
}

// turning pretty on switches minify off, same reason as above.
func (o Options) WithPretty(enabled bool) Options {
	o.Pretty = enabled
	if enabled {
		o.Minify = false
	}
	return o
}

// off means the output expects the runtime to be provided elsewhere.
func (o Options) WithRuntime(enabled bool) Options {
	o.Runtime = enabled
	return o
}

// see StackMegabytes.
func (o Options) WithStackMegabytes(megabytes int) Options {
	o.StackMegabytes = megabytes
	return o
}

// lowercased and trimmed, not validated here.
func (o Options) WithTarget(target string) Options {
	o.Target = strings.ToLower(strings.TrimSpace(target))
	return o
}

// fills in blanks and resolves contradictions: empty module/target get defaults,
// module aliases collapse to one spelling, and minify beats pretty. neither
// flag set means pretty.
func (o Options) Normalize() Options {
	if strings.TrimSpace(o.Module) == "" {
		o.Module = "esm"
	}
	if strings.TrimSpace(o.Target) == "" {
		o.Target = "es2022"
	}

	o.Module = normalizeModule(o.Module)
	o.Target = strings.ToLower(strings.TrimSpace(o.Target))

	if o.Minify {
		o.Pretty = false
	}
	if !o.Minify && !o.Pretty {
		o.Pretty = true
	}

	return o
}

// normalizes first, then rejects values the emitter has no answer for. the
// stack limit of 4096 MB is generous on purpose; the OS has the last word.
func (o Options) Validate() error {
	o = o.Normalize()

	switch o.Module {
	case "esm", "commonjs", "iife":
	default:
		return fmt.Errorf("unsupported module format %q", o.Module)
	}

	switch o.Target {
	case "es2019", "es2020", "es2021", "es2022", "es2023", "es2024", "esnext":
	default:
		return fmt.Errorf("unsupported target %q", o.Target)
	}

	if o.StackMegabytes < 0 || o.StackMegabytes > 4096 {
		return fmt.Errorf("stack size %d MB is out of range, use 0 to 4096", o.StackMegabytes)
	}

	if o.PackageName != "" {
		for _, r := range o.PackageName {
			if !(r == '_' || r == '-' || r == '.' ||
				r >= 'a' && r <= 'z' ||
				r >= 'A' && r <= 'Z' ||
				r >= '0' && r <= '9') {
				return fmt.Errorf("invalid package name %q", o.PackageName)
			}
		}
	}

	return nil
}

// cjs, common-js and commonjs are all the same thing. so are esm and module.
func normalizeModule(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	switch value {
	case "common-js", "commonjs", "cjs":
		return "commonjs"
	case "module", "modules", "esm":
		return "esm"
	case "self", "iife":
		return "iife"
	default:
		return value
	}
}

// the Is* helpers normalize first, so "CJS" and "commonjs" both answer true.
func (o Options) IsESM() bool {
	return o.Normalize().Module == "esm"
}

func (o Options) IsCommonJS() bool {
	return o.Normalize().Module == "commonjs"
}

func (o Options) IsIIFE() bool {
	return o.Normalize().Module == "iife"
}

// the normalized target string.
func (o Options) TargetVersion() string {
	return o.Normalize().Target
}
