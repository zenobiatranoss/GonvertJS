package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/constant"
	"go/importer"
	"go/token"
	gotypes "go/types"
	"os"
	"sort"
	"strconv"
	"strings"
)

type stubShape struct {
	helper string
	zeros  []string
}

type stringList []string

func (list *stringList) String() string { return strings.Join(*list, ",") }

func (list *stringList) Set(value string) error {
	*list = append(*list, value)
	return nil
}

func valueLiteral(value constant.Value) string {
	switch value.Kind() {
	case constant.Int:
		return value.ExactString()
	case constant.String:
		return value.String()
	case constant.Bool:
		return strconv.FormatBool(constant.BoolVal(value))
	case constant.Float:
		return value.String()
	default:
		return value.String()
	}
}

func typeName(value gotypes.Type) string {
	return gotypes.TypeString(value, func(pkg *gotypes.Package) string { return pkg.Name() })
}

func zeroForType(value gotypes.Type) string {
	value = gotypes.Unalias(value)

	switch underlying := value.Underlying().(type) {
	case *gotypes.Basic:
		switch underlying.Kind() {
		case gotypes.Bool:
			return "false"
		case gotypes.String:
			return `""`
		case gotypes.Int, gotypes.Int8, gotypes.Int16, gotypes.Int32, gotypes.Int64,
			gotypes.Uint, gotypes.Uint8, gotypes.Uint16, gotypes.Uint32, gotypes.Uint64,
			gotypes.Uintptr, gotypes.Float32, gotypes.Float64,
			gotypes.Complex64, gotypes.Complex128:
			return "0"
		}
	}

	return "null"
}

func sanitize(name string) string {
	var out strings.Builder

	for _, r := range name {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
			out.WriteRune(r)
		} else {
			out.WriteRune('_')
		}
	}

	return out.String()
}

func shapeKey(zeros []string) string {
	if len(zeros) == 0 {
		return "0"
	}

	return strings.Join(zeros, "_")
}

func helperName(prefix string, zeros []string) string {
	return prefix + "Stub" + strconv.Itoa(len(zeros)) + "_" + sanitize(shapeKey(zeros))
}

func main() {
	importPath := flag.String("import", "", "standard library import path")
	keys := flag.String("keys", "", "comma separated registry keys")
	primary := flag.String("primary", "", "key used for constants, variables and types")
	outPath := flag.String("out", "", "Go file to write")
	runtimeFunc := flag.String("runtime-func", "", "runtime source function name")
	prefix := flag.String("prefix", "", "JavaScript helper prefix")
	var preservedVars stringList
	flag.Var(&preservedVars, "preserve-var", "variable key or short key whose real runtime value must be kept")
	flag.Parse()

	if *importPath == "" || *keys == "" || *outPath == "" || *runtimeFunc == "" || *prefix == "" {
		fmt.Fprintln(os.Stderr, "-import, -keys, -out, -runtime-func and -prefix are required")
		os.Exit(2)
	}

	registryKeys := strings.Split(*keys, ",")
	for i, key := range registryKeys {
		registryKeys[i] = strings.TrimSpace(key)
	}

	preserved := make(map[string]bool, len(preservedVars))
	for _, key := range preservedVars {
		preserved[key] = true
	}

	primaryKey := *primary
	if primaryKey == "" {
		primaryKey = registryKeys[0]
	}

	pkg, err := importer.ForCompiler(token.NewFileSet(), "gc", nil).Import(*importPath)
	if err != nil {
		panic(err)
	}

	names := pkg.Scope().Names()
	sort.Strings(names)

	var constants, vars, funcs, types, constructors strings.Builder
	stubShapes := map[string]stubShape{}

	for _, name := range names {
		if name == "" || name[0] < 'A' || name[0] > 'Z' {
			continue
		}

		object := pkg.Scope().Lookup(name)
		qualified := primaryKey + "." + name

		switch value := object.(type) {
		case *gotypes.Const:
			fmt.Fprintf(&constants, "\tif _, found := packageConstants[%q]; !found {\n", qualified)
			fmt.Fprintf(&constants, "\t\tif _, named := packageVarValues[%q]; !named {\n", qualified)
			fmt.Fprintf(&constants, "\t\t\tpackageConstants[%q] = %s\n", qualified, strconv.Quote(valueLiteral(value.Val())))
			constants.WriteString("\t\t}\n\t}\n")
		case *gotypes.Var:
			packageKey := strings.TrimSuffix(qualified, "."+name)
			if slash := strings.LastIndex(packageKey, "/"); slash >= 0 {
				packageKey = packageKey[slash+1:]
			}

			if preserved[qualified] || preserved[packageKey+"."+name] {
				continue
			}

			literal := zeroForType(value.Type())
			fmt.Fprintf(&vars, "\tif _, found := packageVarValues[%q]; !found {\n", qualified)
			fmt.Fprintf(&vars, "\t\tpackageVarValues[%q] = %s\n", qualified, strconv.Quote(literal))
			fmt.Fprintf(&vars, "\t\tpackageVarTypes[%q] = %q\n", qualified, typeName(value.Type()))
			vars.WriteString("\t}\n")
		case *gotypes.Func:
			signature, ok := value.Type().(*gotypes.Signature)
			if !ok {
				continue
			}

			zeros := make([]string, 0, signature.Results().Len())
			for i := 0; i < signature.Results().Len(); i++ {
				zeros = append(zeros, zeroForType(signature.Results().At(i).Type()))
			}

			key := shapeKey(zeros)
			stubShapes[key] = stubShape{helper: helperName(*prefix, zeros), zeros: zeros}

			for _, registryKey := range registryKeys {
				fmt.Fprintf(&funcs, "\tif stdlibFuncMaps[%q] == nil {\n", registryKey)
				fmt.Fprintf(&funcs, "\t\tstdlibFuncMaps[%q] = map[string]string{}\n", registryKey)
				fmt.Fprintf(&funcs, "\t}\n")
				fmt.Fprintf(&funcs, "\tif _, found := stdlibFuncMaps[%q][%q]; !found {\n", registryKey, name)
				fmt.Fprintf(&funcs, "\t\tstdlibFuncMaps[%q][%q] = %q\n", registryKey, name, helperName(*prefix, zeros))
				funcs.WriteString("\t}\n")
			}
		case *gotypes.TypeName:
			if _, ok := value.Type().Underlying().(*gotypes.Struct); ok {
				helper := *prefix + "Type_" + sanitize(name)
				fmt.Fprintf(&types, "\tif _, found := packageTypes[%q]; !found {\n", qualified)
				fmt.Fprintf(&types, "\t\tpackageTypes[%q] = %q\n", qualified, helper)
				types.WriteString("\t}\n")
				fmt.Fprintf(&constructors, "function %s() {\n\treturn {__go2js_type: %q};\n}\n\n", helper, qualified)
			} else {
				fmt.Fprintf(&types, "\tif _, found := reportOnlyTypes[%q]; !found {\n", qualified)
				fmt.Fprintf(&types, "\t\treportOnlyTypes[%q] = \"\"\n", qualified)
				types.WriteString("\t}\n")
			}
		}
	}

	shapeKeys := make([]string, 0, len(stubShapes))
	for key := range stubShapes {
		shapeKeys = append(shapeKeys, key)
	}
	sort.Strings(shapeKeys)

	var stubSource strings.Builder
	for _, key := range shapeKeys {
		shape := stubShapes[key]
		fmt.Fprintf(&stubSource, "function %s() {\n\treturn ", shape.helper)

		if len(shape.zeros) == 0 {
			stubSource.WriteString("null;\n}\n\n")
			continue
		}

		if len(shape.zeros) == 1 {
			stubSource.WriteString(shape.zeros[0] + ";\n}\n\n")
			continue
		}

		stubSource.WriteString("[" + strings.Join(shape.zeros, ", ") + "];\n}\n\n")
	}

	var out bytes.Buffer
	out.WriteString("package javascript\n\n")
	out.WriteString("// Generated by go run ./tools/stdlib-registry. Do not edit by hand.\n")
	out.WriteString("// Names the runtime does not implement are kept so they compile and return\n")
	out.WriteString("// the zero value their Go signature describes.\n\n")
	out.WriteString("func init() {\n")
	out.WriteString(funcs.String())
	out.WriteString("\n\tfor _, key := range []string{" + quoteList(registryKeys) + "} {\n")
	out.WriteString("\t\tfor name := range stdlibFuncMaps[key] {\n")
	out.WriteString("\t\t\tif supportedStdlibPackages[key] == nil {\n")
	out.WriteString("\t\t\t\tsupportedStdlibPackages[key] = map[string]bool{}\n")
	out.WriteString("\t\t\t}\n")
	out.WriteString("\t\t\tsupportedStdlibPackages[key][name] = true\n")
	out.WriteString("\t\t}\n\t}\n\n")
	out.WriteString(constants.String())
	out.WriteString(vars.String())
	out.WriteString(types.String())
	out.WriteString("}\n\n")
	fmt.Fprintf(&out, "func %s() string {\n\treturn `\n", *runtimeFunc)
	out.WriteString(constructors.String())
	out.WriteString(stubSource.String())
	out.WriteString("`\n}\n")

	if err := os.WriteFile(*outPath, out.Bytes(), 0o644); err != nil {
		panic(err)
	}
}

func quoteList(values []string) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, strconv.Quote(value))
	}

	return strings.Join(parts, ", ")
}
