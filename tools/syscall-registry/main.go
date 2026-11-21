package main

import (
	"bytes"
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

var preservedNames = map[string]bool{
	"Getpid":  true,
	"Kill":    true,
	"SIGHUP":  true,
	"SIGINT":  true,
	"SIGQUIT": true,
	"SIGABRT": true,
	"SIGKILL": true,
	"SIGUSR1": true,
	"SIGUSR2": true,
	"SIGCHLD": true,
	"SIGPIPE": true,
	"SIGALRM": true,
	"SIGTERM": true,
}

type stubShape struct {
	helper string
	zeros  []string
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

func helperName(zeros []string) string {
	return "go2jsSyscallStub" + strconv.Itoa(len(zeros)) + "_" + sanitize(shapeKey(zeros))
}

func main() {
	fset := token.NewFileSet()
	pkg, err := importer.ForCompiler(fset, "gc", nil).Import("syscall")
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

		switch value := object.(type) {
		case *gotypes.Const:
			if preservedNames[name] {
				continue
			}
			key := "syscall." + name
			fmt.Fprintf(&constants, "\tif _, found := packageConstants[%q]; !found {\n", key)
			fmt.Fprintf(&constants, "\t\tif _, named := packageVarValues[%q]; !named {\n", key)
			fmt.Fprintf(&constants, "\t\t\tpackageConstants[%q] = %s\n", key, strconv.Quote(valueLiteral(value.Val())))
			constants.WriteString("\t\t}\n\t}\n")
		case *gotypes.Var:
			if preservedNames[name] {
				continue
			}
			key := "syscall." + name
			literal := zeroForType(value.Type())
			fmt.Fprintf(&vars, "\tif _, found := packageVarValues[%q]; !found {\n", key)
			fmt.Fprintf(&vars, "\t\tpackageVarValues[%q] = %s\n", key, strconv.Quote(literal))
			fmt.Fprintf(&vars, "\t\tpackageVarTypes[%q] = %q\n", key, typeName(value.Type()))
			vars.WriteString("\t}\n")
		case *gotypes.Func:
			signature, ok := value.Type().(*gotypes.Signature)
			if !ok {
				continue
			}
			if preservedNames[name] {
				continue
			}

			zeros := make([]string, 0, signature.Results().Len())
			for i := 0; i < signature.Results().Len(); i++ {
				zeros = append(zeros, zeroForType(signature.Results().At(i).Type()))
			}

			key := shapeKey(zeros)
			stubShapes[key] = stubShape{helper: helperName(zeros), zeros: zeros}
			fmt.Fprintf(&funcs, "\tfunctions[%q] = %q\n", name, helperName(zeros))
		case *gotypes.TypeName:
			key := "syscall." + name

			if _, ok := value.Type().Underlying().(*gotypes.Struct); ok {
				helper := "go2jsSyscallType_" + sanitize(name)
				fmt.Fprintf(&types, "\tif _, found := packageTypes[%q]; !found {\n", key)
				fmt.Fprintf(&types, "\t\tpackageTypes[%q] = %q\n", key, helper)
				types.WriteString("\t}\n")
				fmt.Fprintf(&constructors, "function %s() {\n\treturn {__go2js_type: %q};\n}\n\n", helper, key)
			} else {
				fmt.Fprintf(&types, "\tif _, found := reportOnlyTypes[%q]; !found {\n", key)
				fmt.Fprintf(&types, "\t\treportOnlyTypes[%q] = \"\"\n", key)
				types.WriteString("\t}\n")
			}
		}
	}

	keys := make([]string, 0, len(stubShapes))
	for key := range stubShapes {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var stubSource strings.Builder
	for _, key := range keys {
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
	out.WriteString("// Generated by go run ./tools/syscall-registry. Do not edit by hand.\n")
	out.WriteString("// The syscall surface is kept as names and zero values: a JavaScript program\n")
	out.WriteString("// has no Unix kernel to call, so a name compiles and says nothing happened.\n\n")
	out.WriteString("func init() {\n")
	out.WriteString("\tif stdlibFuncMaps[\"syscall\"] == nil {\n")
	out.WriteString("\t\tstdlibFuncMaps[\"syscall\"] = map[string]string{}\n")
	out.WriteString("\t}\n\n")
	out.WriteString("\tfunctions := map[string]string{}\n\n")
	out.WriteString(funcs.String())
	out.WriteString("\n\tfor name, helper := range functions {\n")
	out.WriteString("\t\tif _, found := stdlibFuncMaps[\"syscall\"][name]; !found {\n")
	out.WriteString("\t\t\tstdlibFuncMaps[\"syscall\"][name] = helper\n")
	out.WriteString("\t\t}\n")
	out.WriteString("\t}\n\n")
	out.WriteString("\tfor name := range stdlibFuncMaps[\"syscall\"] {\n")
	out.WriteString("\t\tif supportedStdlibPackages[\"syscall\"] == nil {\n")
	out.WriteString("\t\t\tsupportedStdlibPackages[\"syscall\"] = map[string]bool{}\n")
	out.WriteString("\t\t}\n")
	out.WriteString("\t\tsupportedStdlibPackages[\"syscall\"][name] = true\n")
	out.WriteString("\t}\n\n")
	out.WriteString(constants.String())
	out.WriteString(vars.String())
	out.WriteString(types.String())
	out.WriteString("}\n\n")
	out.WriteString("func syscallGeneratedRuntimeSource() string {\n\treturn `\n")
	out.WriteString(constructors.String())
	out.WriteString(stubSource.String())
	out.WriteString("`\n}\n")

	if err := os.WriteFile("backend/javascript/syscall_generated.go", out.Bytes(), 0o644); err != nil {
		panic(err)
	}
}
