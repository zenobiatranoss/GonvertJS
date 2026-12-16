package javascript

import (
	"bytes"
	"fmt"
	go2jstypes "github.com/zenobiatranoss/GonvertJS/types"
	"go/ast"
	"go/constant"
	"go/token"
	gotypes "go/types"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

// turns a go string into a js string literal. go escapes like \a and \U0001f600
// aren't valid js, so we escape by hand instead of leaning on strconv.Quote
func javaScriptStringLiteral(value string) string {
	var builder strings.Builder

	builder.WriteByte('"')

	for index := 0; index < len(value); {
		char, size := utf8.DecodeRuneInString(value[index:])

		// a byte that isn't utf-8 for any rune has nowhere to live in a js string of
		// runes. so we do what the runtime does: park it as a lone low surrogate, which
		// reads back as the exact byte when the string gets measured, sliced, indexed
		// or printed
		if char == utf8.RuneError && size == 1 {
			fmt.Fprintf(&builder, `\u%04x`, 0xdc00+int(value[index]))
			index++
			continue
		}

		index += size

		switch char {
		case '"':
			builder.WriteString(`\"`)
		case '\\':
			builder.WriteString(`\\`)
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		case '\b':
			builder.WriteString(`\b`)
		case '\f':
			builder.WriteString(`\f`)
		case '\v':
			builder.WriteString(`\v`)
		default:
			if char < 0x20 || char == 0x7f {
				fmt.Fprintf(&builder, `\x%02x`, char)
			} else if char == 0x2028 || char == 0x2029 {
				fmt.Fprintf(&builder, `\u%04x`, char)
			} else {
				builder.WriteRune(char)
			}
		}
	}

	builder.WriteByte('"')

	return builder.String()
}

func (e *emitter) isGenericInstantiation(expr ast.Expr) bool {
	if e.analysis == nil {
		return false
	}

	var base ast.Expr

	switch x := expr.(type) {
	case *ast.IndexExpr:
		base = x.X
	case *ast.IndexListExpr:
		base = x.X
	case *ast.Ident, *ast.SelectorExpr:
		base = x
	default:
		return false
	}

	switch x := base.(type) {
	case *ast.Ident:
		instance, ok := e.analysis.Instances[x]
		return ok && instance.TypeArgs != nil && instance.TypeArgs.Len() > 0

	case *ast.SelectorExpr:
		instance, ok := e.analysis.Instances[x.Sel]
		return ok && instance.TypeArgs != nil && instance.TypeArgs.Len() > 0
	}

	return false
}

// true for ops that compute a number, false for ops that ask a question about
// one. a question answers in its own type, a computed number has the type of
// its operands
func isArithmeticOp(op token.Token) bool {
	switch op {
	case token.ADD, token.SUB, token.MUL, token.QUO,
		token.REM, token.AND, token.OR, token.XOR,
		token.SHL, token.SHR, token.AND_NOT:
		return true
	default:
		return false
	}
}

// true for ordering ops (< > etc). strings order by bytes in go, not by the
// utf-16 units js keeps them in
func isOrderComparison(op token.Token) bool {
	switch op {
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
		return true
	default:
		return false
	}
}

// is it a string, named type or not
func isStringType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*gotypes.Basic)
	if !ok {
		return false
	}

	return basic.Kind() == gotypes.String || basic.Kind() == gotypes.UntypedString
}

// is this a float32? fewer digits than float64, so it needs rounding
func isFloat32Type(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*gotypes.Basic)
	if !ok {
		return false
	}

	return basic.Kind() == gotypes.Float32
}

// is it exactly float64? that's what js already keeps, so no rounding on the
// way in like float32 needs
func isFloat64Type(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*gotypes.Basic)
	if !ok {
		return false
	}

	return basic.Kind() == gotypes.Float64
}

// for an expression made only of constants, returns the answer written out.
// go does that math exactly and a js engine would not, so we write down go's
// answer instead of letting js find a slightly different one later
func (e *emitter) foldedFloatConstant(expr ast.Expr) (string, bool) {
	if e.analysis == nil {
		return "", false
	}

	info, ok := e.analysis.Types[expr]
	if !ok || info.Value == nil || !e.hasFloatOperand(expr) {
		return "", false
	}

	// conversions are a rounding the program asked for by name, and rounding twice
	// gives a different number. never fold one, it would lose the width the number
	// was brought to
	if call, ok := expr.(*ast.CallExpr); ok && e.isTypeConversion(call) {
		return "", false
	}

	// a float32 constant is written from the digits a float32 keeps, via a
	// conversion the program asked for. fold it and the printing loses its name
	if info.Type != nil && isFloat32Type(info.Type) {
		return "", false
	}

	switch info.Value.Kind() {
	case constant.Float:
		// a float64 constant gets rounded to the nearest double, same as go does when
		// it converts one, and written with the fewest digits that read back the same
		number, _ := constant.Float64Val(info.Value)

		// a constant too big for its type would never get past the compiler, so if
		// the result isn't a number there's nothing safe to write. bail
		if math.IsInf(number, 0) || math.IsNaN(number) {
			return "", false
		}

		return strconv.FormatFloat(number, 'g', -1, 64), true
	case constant.Bool:
		return info.Value.String(), true
	default:
		return "", false
	}
}

// writes the answer to a constant integer expression with the fewest digits
// that read back the same. go does constant math exactly, as many digits as it
// needs, and a program with 2^62+1 in it wants a number no double can hold.
// this is the only place the exact value is still around, so this is where it
// has to be written down
func (e *emitter) foldedIntConstant(expr ast.Expr) (string, bool) {
	if e.analysis == nil {
		return "", false
	}

	info, ok := e.analysis.Types[expr]
	if !ok || info.Value == nil {
		return "", false
	}

	// only plain whole numbers, and only when no type would round the answer
	// on the way out
	value := constant.ToInt(info.Value)

	if value.Kind() != constant.Int {
		return "", false
	}

	if info.Type != nil {
		// a named type gets written the way go writes it, through the op that makes
		// it. folding would throw away the shape the name gives it
		if _, named := info.Type.(*gotypes.Named); named {
			return "", false
		}

		basic, isBasic := info.Type.Underlying().(*gotypes.Basic)

		if !isBasic || basic.Info()&gotypes.IsInteger == 0 {
			return "", false
		}

		// narrow types get wrapped at use time instead of computed, so folding would
		// lose the wrap. and a type with no name has nothing to fold to
	}

	text, ok := new(big.Int).SetString(value.ExactString(), 10)
	if !ok {
		return "", false
	}

	// an int a double holds exactly is written as a plain number, since that's
	// what everything else in the program expects
	if text.IsInt64() && text.Int64() <= maxSafeIntegerLiteral && text.Int64() >= -maxSafeIntegerLiteral {
		return text.String(), true
	}

	if text.Sign() < 0 {
		return "-" + new(big.Int).Neg(text).String() + "n", true
	}

	return text.String() + "n", true
}

// reads an int written in the source. array lengths are written that way
func (e *emitter) constantInt(expr ast.Expr) (int, bool) {
	if expr == nil || e.analysis == nil {
		return 0, false
	}

	info, ok := e.analysis.Types[expr]
	if !ok || info.Value == nil {
		return 0, false
	}

	value, exact := constant.Int64Val(constant.ToInt(info.Value))
	if !exact || value < 0 {
		return 0, false
	}

	return int(value), true
}

// does any part of this have a decimal point? then js can't be trusted to
// find the same answer twice
func (e *emitter) hasFloatOperand(expr ast.Expr) bool {
	if e.analysis == nil || expr == nil {
		return false
	}

	if t, ok := e.analysis.Types[expr]; ok && t.Type != nil {
		if basic, isBasic := t.Type.Underlying().(*gotypes.Basic); isBasic {
			return basic.Info()&gotypes.IsFloat > 0
		}
	}

	switch value := expr.(type) {
	case *ast.BinaryExpr:
		return e.hasFloatOperand(value.X) || e.hasFloatOperand(value.Y)
	case *ast.ParenExpr:
		return e.hasFloatOperand(value.X)
	case *ast.UnaryExpr:
		return e.hasFloatOperand(value.X)
	}

	return false
}

// name of an int type narrow enough that math on it can run off its own ends,
// which is why the result has to be brought back. go doesn't stop an int8 at
// its max, it gives you the number that fits. floats, strings and anything
// machine-word wide are left out, js doesn't lose track of those
// the runtime function that does an op on whole numbers, whichever of the two
// kinds it's handed. only needed when the result type can hold digits a double
// can't. int32 and narrower can't, so those keep the plain operator
func wideIntOperator(op token.Token) (string, bool) {
	switch op {
	case token.ADD:
		return "go2jsWideAdd", true
	case token.SUB:
		return "go2jsWideSub", true
	case token.MUL:
		return "go2jsWideMul", true
	case token.QUO:
		return "go2jsWideQuo", true
	case token.REM:
		return "go2jsWideRem", true
	case token.AND:
		return "go2jsWideAnd", true
	case token.OR:
		return "go2jsWideOr", true
	case token.XOR:
		return "go2jsWideXor", true
	case token.AND_NOT:
		return "go2jsWideAndNot", true
	default:
		return "", false
	}
}

// can this type hold more digits than a double keeps exactly? then a double
// can't be trusted with math on it
// a whole-number type wider than a double that never goes below zero, the one
// kind a signed answer would be wrong for
func isUnsignedWideIntType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*gotypes.Basic)

	return ok && (basic.Kind() == gotypes.Uint || basic.Kind() == gotypes.Uint64 || basic.Kind() == gotypes.Uintptr)
}

func isWideIntType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*gotypes.Basic)
	if !ok {
		return false
	}

	switch basic.Kind() {
	case gotypes.Int, gotypes.Int64, gotypes.Uint, gotypes.Uint64, gotypes.Uintptr:
		return true
	default:
		return false
	}
}

func narrowIntTypeName(t gotypes.Type) (string, bool) {
	if t == nil {
		return "", false
	}

	basic, ok := t.Underlying().(*gotypes.Basic)
	if !ok {
		return "", false
	}

	// a type named over a narrow int keeps its name through the marks written on
	// it, so a file mode still knows what it is after the marks come off. another
	// package can give the type a name of its own, that's a name for it, not a
	// new type
	named, isNamed := gotypes.Unalias(t).(*gotypes.Named)

	switch basic.Kind() {
	case gotypes.Int8, gotypes.Int16, gotypes.Int32,
		gotypes.Uint8, gotypes.Uint16, gotypes.Uint32:
		if isNamed && named.Underlying() != nil {
			if _, isBasic := named.Underlying().(*gotypes.Basic); isBasic {
				return named.String(), true
			}
		}

		return basic.Name(), true
	default:
		return "", false
	}
}

// is it a 32-bit int? the one width where a multiply can answer past what a
// double keeps
func isInt32MulType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*gotypes.Basic)
	if !ok {
		return false
	}

	switch basic.Kind() {
	case gotypes.Int32, gotypes.Uint32:
		return true
	default:
		return false
	}
}

func (e *emitter) emitCallFunction(fun ast.Expr) error {
	previous := e.inCallFunction
	e.inCallFunction = true
	defer func() { e.inCallFunction = previous }()

	if _, ok := e.genericInstance(fun); ok {
		switch x := fun.(type) {
		case *ast.IndexExpr:
			return e.emitExpr(x.X)
		case *ast.IndexListExpr:
			return e.emitExpr(x.X)
		}
	}

	return e.emitExpr(fun)
}

func (e *emitter) emitExpr(expr ast.Expr) error {
	if name, ok := e.exprOverride[expr]; ok {
		e.write(name)
		return nil
	}

	if handled, err := e.emitInferredGenericFunctionValue(expr); handled || err != nil {
		return err
	}

	// file flags are the numbers of the file shim, whatever machine we compiled on
	if e.analysis != nil {
		if info, ok := e.analysis.Types[expr]; ok && info.Value != nil && info.Value.Kind() == constant.Int {
			if flags, ok := e.linuxOpenFlags(expr); ok {
				e.write(strconv.FormatInt(flags, 10))

				return nil
			}
		}
	}

	// a constant from a library whose declarations came along with the program is
	// written as the value those declarations give it. the shim doesn't need to
	// repeat what they already say
	if sel, isSelector := expr.(*ast.SelectorExpr); isSelector && e.analysis != nil {
		if path, resolved := e.packageImportPath(sel); resolved && go2jstypes.IsVirtualPackage(path) {
			if info, ok := e.analysis.Types[expr]; ok && info.Value != nil {
				if literal, ok := constantLiteral(info.Value); ok {
					e.write(literal)

					return nil
				}
			}
		}
	}

	// an int constant the program uses as a float or complex is that type, and
	// one wider than a double holds is kept as digits, so write it as the float
	// it stands for
	if id, isIdent := expr.(*ast.Ident); isIdent && e.analysis != nil && id.Name != "nil" {
		if info, ok := e.analysis.Types[expr]; ok && info.Value != nil && info.Type != nil && (info.Value.Kind() == constant.Int || info.Value.Kind() == constant.Float) {
			if basic, isBasic := info.Type.Underlying().(*gotypes.Basic); isBasic {
				number, _ := constant.Float64Val(constant.ToFloat(info.Value))

				switch {
				case basic.Kind() == gotypes.Float64 || basic.Kind() == gotypes.UntypedFloat:
					e.write(strconv.FormatFloat(number, 'g', -1, 64))

					return nil
				case basic.Kind() == gotypes.Complex128 || basic.Kind() == gotypes.Complex64 || basic.Kind() == gotypes.UntypedComplex:
					e.write("{re: " + strconv.FormatFloat(number, 'g', -1, 64) + ", im: 0}")

					return nil
				}
			}
		}
	}

	if call, isCall := expr.(*ast.CallExpr); isCall && e.analysis != nil && len(call.Args) == 1 {
		if info, ok := e.analysis.Types[expr]; ok && info.Value != nil && info.Type != nil {
			if basic, isBasic := info.Type.Underlying().(*gotypes.Basic); isBasic && (basic.Kind() == gotypes.Complex64 || basic.Kind() == gotypes.Complex128) {
				re, _ := constant.Float64Val(constant.ToFloat(constant.Real(info.Value)))
				im, _ := constant.Float64Val(constant.ToFloat(constant.Imag(info.Value)))

				if basic.Kind() == gotypes.Complex64 {
					re, im = float64(float32(re)), float64(float32(im))
				}

				e.write("{re: " + strconv.FormatFloat(re, 'g', -1, 64) + ", im: " + strconv.FormatFloat(im, 'g', -1, 64) + "}")

				return nil
			}
		}
	}

	switch x := expr.(type) {
	case *ast.Ident:
		if x.Name == "nil" {
			e.write("null")
		} else if (x.Name == "true" || x.Name == "false") && e.isUniverseName(x) {
			e.write(x.Name)
		} else if x.Name == "_" {
			e.writeBlankIdentifier(x)
		} else if x.Name == e.aggregateReceiver && !e.isShadowed(x.Name) {
			e.write(x.Name)
		} else if x.Name == e.receiver && !e.isShadowed(x.Name) && !e.namesOtherThanReceiver(x) {
			if e.receiverBinding != "" && (e.funcLitDepth > 0 || e.receiverMutable || e.receiverUnwrap) {
				e.write(e.receiverBinding)

				break
			}

			e.write("this")
		} else if x.Name == e.scalarReceiver && !e.isShadowed(x.Name) {
			e.needsRuntime = true
			e.write("go2jsDeref(")
			e.write(x.Name)
			e.write(")")
		} else if name := e.stubPackageName(x); name != "" {
			e.write(name)
		} else if e.namesPackageLevelFunc(x) {
			// `code := code(n)`: the new local is renamed, but the call on the
			// right still means the function, which has to keep its own name
			e.write(javaScriptIdentifier(x.Name))
		} else {
			e.write(e.resolveName(x.Name))
		}

	case *ast.BasicLit:
		switch x.Kind {
		case token.STRING:
			value, err := strconv.Unquote(x.Value)
			if err != nil {
				return err
			}

			e.write(javaScriptStringLiteral(value))

		case token.CHAR:
			literal := x.Value
			if len(literal) < 3 {
				return fmt.Errorf("bad character literal %s", x.Value)
			}

			value, _, _, err := strconv.UnquoteChar(literal[1:len(literal)-1], '\'')
			if err != nil {
				return err
			}

			e.write(strconv.Itoa(int(value)))

		case token.IMAG:
			value, err := complexLiteralJavaScript(x.Value)
			if err != nil {
				return err
			}
			e.write(value)

		default:
			// an int written where a float is expected is a float, and go rounds the
			// constant on its way into the type. a number wider than a double would
			// otherwise come out as the plain int, which isn't what the program means
			if x.Kind == token.INT && isFloatType(e.analyzedType(x)) {
				if text, err := floatLiteralJavaScript(x); err == nil {
					if isFloat32Type(e.analyzedType(x)) {
						e.needsRuntime = true
						e.write("go2jsFloat32(")
						e.write(text)
						e.write(")")
					} else {
						e.write(text)
					}

					return nil
				}
			}

			converted, err := integerLiteralJavaScript(x)
			if err != nil {
				return err
			}
			e.write(converted)
		}

	case *ast.BinaryExpr:
		// constants are worked out before the program runs, and that math is exact in
		// a way js numbers aren't. so write the answer go already found instead of
		// working it out again from numbers that can't hold it
		if folded, ok := e.foldedFloatConstant(x); ok {
			e.write(folded)

			return nil
		}

		if folded, ok := e.foldedIntConstant(x); ok {
			e.write(folded)

			return nil
		}

		if handled, err := e.emitReflectKindOrder(x); handled {
			return err
		}

		if handled, err := e.emitReflectChanDirComparison(x); handled {
			return err
		}

		if handled, err := e.emitInterfaceComparison(x); handled {
			return err
		}

		// a duration is a wrapped value, not a bare number, so js would ask whether
		// two of them are the same object, and order them by coercing both, which
		// needs asking for. go compares the int inside, so we do too
		if handled, err := e.emitDurationComparison(x); handled {
			return err
		}

		// a nil slice or nil map has a value of its own, so "is it nil" has to go
		// through the runtime
		if handled, err := e.emitCollectionNilComparison(x); handled {
			return err
		}

		if x.Op == token.SHL || x.Op == token.SHR {
			e.wholeShiftOperands(x)
		}

		if e.isComplexExpr(x) {
			return e.emitComplexBinary(x)
		}

		// a type parameter that may be a complex number holds either a number
		// or a complex value, so the runtime picks the arithmetic
		if op, ok := genericComplexOp(x.Op); ok && typeParamMayBeComplex(e.analyzedType(x)) {
			e.needsRuntime = true
			e.write("go2jsGenericArith(" + strconv.Quote(op) + ", ")
			if err := e.emitExpr(x.X); err != nil {
				return err
			}
			e.write(", ")
			if err := e.emitExpr(x.Y); err != nil {
				return err
			}
			e.write(")")
			return nil
		}

		// go orders strings by bytes, js orders utf-16 units. they disagree for
		// characters outside the basic plane, so ask about the bytes the runtime reads
		// back out of both
		if isOrderComparison(x.Op) && isStringType(e.analyzedType(x.X)) && isStringType(e.analyzedType(x.Y)) {
			e.needsRuntime = true
			e.write("(go2jsStrCompare(")

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			e.write(", ")

			if err := e.emitExpr(x.Y); err != nil {
				return err
			}

			e.write(") ")
			e.write(x.Op.String())
			e.write(" 0)")
			return nil
		}

		// go shifts however many bits you ask for. js shifts are 32 bits wide no
		// matter the count. so both go through the runtime instead of an operator that
		// can't be asked for more
		if (x.Op == token.SHL || x.Op == token.SHR) && e.isIntegerExpr(x.X) && (e.isIntegerExpr(x.Y) || e.exprOverride[x.Y] != "") {
			e.needsRuntime = true
			wrapName, wraps := narrowIntTypeName(e.analyzedType(x))

			// shifting a duration gives a duration, and the runtime hands back the bare
			// int, so the wrapper goes back on around the whole call
			wrapDuration := e.isDurationType(x)

			if wrapDuration {
				e.write("go2jsDuration(")
			}

			if wraps {
				e.write("go2jsIntWrap(")
			}

			if x.Op == token.SHL {
				e.write("go2jsShl(")
			} else {
				e.write("go2jsShr(")
			}

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			e.write(", ")

			if err := e.emitExpr(x.Y); err != nil {
				return err
			}

			// a shift lands inside the width of its type, which says so. a number with no
			// type is left where it lands
			if isWideIntType(e.analyzedType(x)) {
				if basic := basicOf(e.analyzedType(x)); basic != nil {
					e.write(", ")
					e.write(strconv.Quote(basic.Name()))
				}
			}

			e.write(")")

			if wraps {
				e.write(", ")
				e.write(strconv.Quote(wrapName))
				e.write(")")
			}

			if wrapDuration {
				e.write(")")
			}

			return nil
		}

		// dividing by zero has to stop the program, and so does a remainder by zero.
		// both go through the runtime
		if (x.Op == token.QUO || x.Op == token.REM) && e.isIntegerExpr(x.X) && e.isIntegerExpr(x.Y) {
			e.needsRuntime = true

			// the runtime hands back a bare number, and a narrow type gets the number that
			// fits, not the one that doesn't. so read it back through the type's width
			wrapName, wraps := narrowIntTypeName(e.analyzedType(x))

			if wraps {
				e.write("go2jsIntWrap(")
			}

			// a duration divided by a number is a duration. the runtime returns a bare
			// number so it gets its shape back
			if e.isDurationType(x) {
				e.write("go2jsDuration(")
			}

			if x.Op == token.REM {
				e.write("go2jsMod(")
			} else {
				e.write("go2jsDivide(")
			}

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			e.write(", ")

			if err := e.emitExpr(x.Y); err != nil {
				return err
			}

			// an int wider than a double is worked out inside its own type's width, which
			// is what tells it apart from a signed one
			if isUnsignedWideIntType(e.analyzedType(x)) {
				e.write(", ")
				e.write(strconv.Quote(e.analyzedType(x).Underlying().(*gotypes.Basic).Name()))
			}

			e.write(")")

			if e.isDurationType(x) {
				e.write(")")
			}

			if wraps {
				e.write(", ")
				e.write(strconv.Quote(wrapName))
				e.write(")")
			}

			return nil
		}

		// math on time.Duration gives a Duration, but plain js operators give a bare
		// number. so wrap it again
		wrapDuration := e.isDurationType(x) && isDurationArithmetic(x.Op)

		if wrapDuration {
			e.needsRuntime = true
			e.write("go2jsDuration(")
		}

		// an op on ints lands in the type both operands share, and a narrow one gets
		// the number that fits. read the result back through the type's width
		wrapName, wraps := narrowIntTypeName(e.analyzedType(x))

		if wraps {
			e.needsRuntime = true
			e.write("go2jsIntWrap(")
		}

		// a float32 keeps fewer digits than a float64, and a result that's been
		// rounded down to them is a different number. so bring float32 results back to
		// their width
		frounds := isArithmeticOp(x.Op) && isFloat32Type(e.analyzedType(x))

		if frounds {
			e.needsRuntime = true
			e.write("go2jsFloat32(")
		}

		// an int wider than a double is worked out by the runtime, which reads both
		// kinds of int the same way. plain operator stays for the types a double
		// covers
		wideName, wide := "", false
		wideType := ""

		if isWideIntType(e.analyzedType(x)) && isArithmeticOp(x.Op) {
			wideName, wide = wideIntOperator(x.Op)
			wideType = e.analyzedType(x).Underlying().(*gotypes.Basic).Name()
		}

		if wide {
			e.needsRuntime = true
			e.write(wideName)
			e.write("(")
		}

		// two 32-bit numbers can multiply past everything a double keeps, so the low
		// 32 bits come from a multiply js holds exactly. the plain one would be wrong
		// and polite about it
		int32Mul := x.Op == token.MUL && !wide && e.isIntegerExpr(x.X) &&
			e.isIntegerExpr(x.Y) && isInt32MulType(e.analyzedType(x))

		if x.Op == token.AND_NOT && !wide {
			e.write("(")
			if err := e.emitExpr(x.X); err != nil {
				return err
			}
			e.write(" & ~")
			if err := e.emitExpr(x.Y); err != nil {
				return err
			}
			e.write(")")
		} else {
			if int32Mul {
				e.needsRuntime = true
				e.write("go2jsImul(")
			}

			if err := e.emitBinaryOperand(x.X, x.Op, false); err != nil {
				return err
			}

			if wide || int32Mul {
				// the work is done by the function rather than by an operator, so
				// the two numbers are handed over as its arguments
				e.write(", ")
			} else {
				e.write(" ")
				e.write(x.Op.String())
				e.write(" ")
			}

			if err := e.emitBinaryOperand(x.Y, x.Op, true); err != nil {
				return err
			}

			if int32Mul {
				e.write(")")
			}
		}

		if wide {
			// the answer comes back inside the width of its type. a number past that
			// width is the number that fits, not a fault
			e.write(", ")
			e.write(strconv.Quote(wideType))
			e.write(")")
		}

		if wrapDuration {
			e.write(")")
		}

		if wraps {
			e.write(", ")
			e.write(strconv.Quote(wrapName))
			e.write(")")
		}

		if frounds {
			e.write(")")
		}

	case *ast.StarExpr:
		if e.isScalarReceiverIdent(x.X) || e.isClassBackedPointer(e.typeOfExpression(x.X)) {
			return e.emitExpr(x.X)
		}

		e.needsRuntime = true
		e.write("go2jsDeref(")
		if err := e.emitExpr(x.X); err != nil {
			return err
		}
		e.write(")")

	case *ast.UnaryExpr:
		// a minus in front of a float constant gets folded with it. go reads -0.0 as
		// plain 0.0 (a constant can't be negative nothing), js would keep the negative
		// zero and answer questions about it differently
		if x.Op == token.SUB || x.Op == token.ADD {
			if basic, ok := e.analyzedType(x).(*gotypes.Basic); ok && basic.Info()&gotypes.IsFloat != 0 {
				if folded, ok := e.foldedFloatConstant(x); ok {
					e.write(folded)
					return nil
				}
			}
		}

		if x.Op == token.MUL && e.isScalarReceiverIdent(x.X) {
			e.needsRuntime = true
			e.write(e.scalarReceiver)
			return nil
		}

		if x.Op == token.SUB && typeParamMayBeComplex(e.analyzedType(x)) {
			e.needsRuntime = true
			e.write("go2jsGenericArith(\"neg\", ")
			if err := e.emitExpr(x.X); err != nil {
				return err
			}
			e.write(")")
			return nil
		}

		if e.isComplexExpr(x) {
			switch x.Op {
			case token.ADD:
				return e.emitExpr(x.X)
			case token.SUB:
				return e.emitComplexUnary("go2jsComplexNeg", x.X)
			}
		}

		// a duration turned inside out or negated is still a duration, so the wrapper
		// goes back on around what's left
		if (x.Op == token.XOR || x.Op == token.SUB) && e.isDurationType(x) {
			e.needsRuntime = true
			e.write("go2jsDuration(")

			// the count is answered inside its width, so the smallest one flipped is
			// itself, not one past what the width holds
			e.needsRuntime = true
			e.write("go2jsWideWrap(")

			if x.Op == token.XOR {
				e.write("~go2jsDurationNanos(")
			} else {
				e.write("-go2jsDurationNanos(")
			}

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			e.write("), ")
			e.write(strconv.Quote("int64"))
			e.write("))")
			return nil
		}

		// an int flipped or negated lands inside its type's width, and a narrow one
		// gets the number that fits
		if x.Op == token.XOR || x.Op == token.SUB {
			if name, ok := narrowIntTypeName(e.analyzedType(x)); ok {
				e.needsRuntime = true
				e.write("go2jsIntWrap(")

				if x.Op == token.XOR {
					e.write("~")
				} else {
					e.write("-")
				}

				if err := e.emitExpr(x.X); err != nil {
					return err
				}

				e.write(", ")
				e.write(strconv.Quote(name))
				e.write(")")
				return nil
			}
		}

		// an int wider than a double is held as digits, and flipping it is a digit
		// thing, so the answer comes back inside the width it lives in. a plus sign in
		// front does nothing in go, but in js it tries to read those digits as a plain
		// number, and that blows up once they're wider than one
		if x.Op == token.XOR && isWideIntType(e.analyzedType(x)) && !e.isSmallConstant(x) {
			basic := e.analyzedType(x).Underlying().(*gotypes.Basic)
			e.needsRuntime = true
			e.write("go2jsWideNot(")

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			e.write(", ")
			e.write(strconv.Quote(basic.Name()))
			e.write(")")
			return nil
		}

		if (x.Op == token.SUB || x.Op == token.ADD) && isWideIntType(e.analyzedType(x)) {
			if x.Op == token.ADD {
				return e.emitExpr(x.X)
			}

			basic := e.analyzedType(x).Underlying().(*gotypes.Basic)
			e.needsRuntime = true
			e.write("go2jsWideWrap(-")
			if err := e.emitExpr(x.X); err != nil {
				return err
			}
			e.write(", ")
			e.write(strconv.Quote(basic.Name()))
			e.write(")")
			return nil
		}

		switch x.Op {
		case token.AND:
			e.needsRuntime = true

			if e.selectionOfFieldThroughPointer(x.X) {
				binding := ""

				if target, ok := e.addressTargetOf(x.X); ok {
					binding = e.addressBinding(target)
				}

				if binding != "" {
					e.write("(")
					e.write(binding)
					e.write(" = ")
				}

				// The owner is worked out once. Reading the selector again when
				// the pointer is used would follow a variable that has been moved
				// on since, which is how p = &p.next ends up reading its own new value.
				ownerText, memberText, captured, captureErr := e.captureFieldPointerParts(x.X.(*ast.SelectorExpr))
				if captureErr != nil {
					return captureErr
				}

				if captured {
					e.write("((go2jsOwner) => go2jsFieldPtr(go2jsOwner, () => " + memberText + ", value => " + memberText + " = value")
				} else {
					e.write("go2jsFieldPtr(")

					if err := e.emitExpr(x.X.(*ast.SelectorExpr).X); err != nil {
						return err
					}

					e.write(", () => ")

					if err := e.emitExpr(x.X); err != nil {
						return err
					}

					e.write(", value => ")

					if err := e.emitExpr(x.X); err != nil {
						return err
					}

					e.write(" = value")
				}
				typeName := e.pointeeTypeNameArgument(x.X)

				if typeName == "" {
					e.write(", undefined")
				} else {
					e.write(typeName)
				}

				e.write(", ")

				if binding != "" {
					e.write(binding)
				} else {
					e.write("undefined")
				}

				e.write(")")

				if captured {
					e.write(")(" + ownerText + ")")
				}

				if binding != "" {
					e.write(")")
				}

				return nil
			}

			if goTypeIsZeroSized(e.analyzedType(x.X)) {
				e.write("go2jsZeroBase(")

				if err := e.emitExpr(x.X); err != nil {
					return err
				}

				e.write(", " + strconv.Quote(concreteTypeName(e.analyzedType(x.X))) + ")")
				return nil
			}

			if lit, ok := x.X.(*ast.CompositeLit); ok {
				e.write("go2jsNew(")
				if err := e.emitExpr(lit); err != nil {
					return err
				}
				e.write(")")
				return nil
			}

			// the address of an element keeps that element, and the index is read where
			// the address is taken, because that's where go reads it. take the address of
			// one element, move on to another, and you still hold the first. a closure
			// that re-read the index later would point at the wrong one.
			if index, ok := x.X.(*ast.IndexExpr); ok && !e.isChannelExpr(index.X) {
				if e.directElements[x] {
					// the element is the struct, and it's the pointer to itself
					e.write("go2jsIndex(")

					if err := e.emitExpr(index.X); err != nil {
						return err
					}

					e.write(", ")

					if err := e.emitExpr(index.Index); err != nil {
						return err
					}

					e.write(")")

					return nil
				}

				e.write("go2jsIndexPtr(")

				if err := e.emitExpr(index.X); err != nil {
					return err
				}

				e.write(", ")

				if err := e.emitExpr(index.Index); err != nil {
					return err
				}

				e.write(e.pointeeTypeNameArgument(x.X))
				e.write(")")

				return nil
			}

			// a pointer to the same variable is the same address every time. so it gets
			// kept in a variable and handed out again instead of rebuilt, which is what
			// makes two pointers to one variable compare equal and a copy of a pointer
			// stay the same pointer
			if target, ok := e.addressTargetOf(x.X); ok {
				if binding := e.addressBinding(target); binding != "" {
					e.write("(")
					e.write(binding)
					e.write(" ??= go2jsPtr(() => ")

					if err := e.emitExpr(x.X); err != nil {
						return err
					}

					e.write(", value => ")

					if err := e.emitExpr(x.X); err != nil {
						return err
					}

					e.write(" = value")
					e.write(e.pointeeTypeNameArgument(x.X))
					e.write("))")
					return nil
				}
			}

			e.write("go2jsPtr(() => ")
			if err := e.emitExpr(x.X); err != nil {
				return err
			}
			e.write(", value => ")
			if err := e.emitExpr(x.X); err != nil {
				return err
			}
			e.write(" = value")
			e.write(e.pointeeTypeNameArgument(x.X))
			e.write(")")
			return nil
		case token.ARROW:
			if e.isChannelExpr(x.X) {
				return e.emitChannelRecv(x.X)
			}

			e.write("go2jsDeref(")
			if err := e.emitPointerOperand(x.X); err != nil {
				return err
			}
			e.write(")")
			e.needsRuntime = true
			return nil
		case token.MUL:
			if e.isClassBackedPointer(e.typeOfExpression(x.X)) {
				return e.emitPointerOperand(x.X)
			}

			e.write("go2jsDeref(")
			if err := e.emitPointerOperand(x.X); err != nil {
				return err
			}
			e.write(")")
			e.needsRuntime = true
			return nil
		case token.XOR:
			e.write("~")
			if err := e.emitExpr(x.X); err != nil {
				return err
			}
		default:
			e.write(x.Op.String())
			if err := e.emitExpr(x.X); err != nil {
				return err
			}
		}

	case *ast.ParenExpr:
		e.write("(")

		if err := e.emitExpr(x.X); err != nil {
			return err
		}

		e.write(")")

	case *ast.CallExpr:
		if name, ok := e.builtinName(x); ok && (name == "go2jsBuiltinPrintln" || name == "go2jsBuiltinPrint") && !e.printOperandsWrapped(x) {
			wrapped, err := e.wrapBuiltinPrintOperands(x)

			defer func() {
				for _, arg := range wrapped {
					delete(e.exprOverride, arg)
				}
			}()

			if err != nil {
				return err
			}
		}

		if fn, ok := x.Fun.(*ast.Ident); ok && (fn.Name == "len" || fn.Name == "cap") && e.analysis != nil && len(x.Args) == 1 && e.isUniverseName(fn) {
			if tv, known := e.analysis.Types[x]; known && tv.Value != nil && tv.Value.Kind() == constant.Int {
				if argument := e.analyzedType(x.Args[0]); argument != nil {
					if _, pointer := gotypes.Unalias(argument).Underlying().(*gotypes.Pointer); pointer {
						e.write(tv.Value.ExactString())
						return nil
					}
				}
			}
		}

		// how the call gets written depends on what the target turned out to be: a
		// func in this package is a generator the call steps through, a name whose
		// shape isn't settled is something the runtime runs, and anything else is just
		// called where it stands. the opening and the closing of the call both need
		// the answer, so it's worked out once here
		callForm := e.callFormFor(x.Fun)

		// a frame is written under the place the call was made from. that's the call
		// itself, not the statement around it, so the line is the call's line
		e.markSourceLine(x)

		if name, ok := formatFuncName(x); ok && name != "" {
			return e.emitFormatCall(x)
		}

		if e.isErrorsAsCall(x) {
			return e.emitErrorsAs(x)
		}

		if ident, ok := x.Fun.(*ast.Ident); ok && ident.Name == "new" {
			if len(x.Args) != 1 {
				return fmt.Errorf("invalid new argument count")
			}

			t := e.analyzedType(x.Args[0])
			if t == nil {
				return fmt.Errorf("cannot determine new type")
			}

			e.needsRuntime = true

			if goTypeIsZeroSized(t) {
				e.write("go2jsZeroBase(")
				e.write(e.collectionZeroValue(t))
				e.write("," + strconv.Quote(concreteTypeName(t)) + ")")
				return nil
			}

			e.write("go2jsNew(")
			e.write(e.collectionZeroValue(t))
			if param, isParam := gotypes.Unalias(t).(*gotypes.TypeParam); isParam {
				if descriptor, found := e.currentGenericTypeDescriptor(param); found {
					e.write(", go2jsDescConcrete(" + descriptor + "))")
					return nil
				}
			}
			e.write("," + strconv.Quote(concreteTypeName(t)) + ")")
			return nil
		}

		if e.isTypeConversion(x) {
			return e.emitConversion(x)
		}

		if handled, err := e.emitReflectCall(x); handled {
			return err
		}

		if handled, err := e.emitCollectionBuiltinCall(x); handled {
			return err
		}

		if handled, err := e.emitChannelBuiltinCall(x); handled {
			return err
		}

		if selector, ok := x.Fun.(*ast.SelectorExpr); ok {
			// a helper that waits is written as a delegation, wrapped in parens so it can
			// stand anywhere a value can
			delegated := false

			if handled, err := e.emitFileCall(x, selector); handled {
				return err
			}

			if handled, err := e.emitPackageVarCall(x, selector); handled {
				return err
			}

			if handled, err := e.emitSlogPackageCall(x, selector); handled {
				return err
			}

			if handled, err := e.emitPackageCall(x, selector); handled {
				return err
			}

			if handled, err := e.emitSyncMethodCall(x, selector); handled {
				return err
			}

			if handled, err := e.emitJSONMethodCall(x, selector); handled {
				return err
			}

			if handled, err := e.emitSlogCall(x, selector); handled {
				return err
			}

			if handled, err := e.emitShimValueMethodCall(x, selector); handled {
				return err
			}
			if handled, err := e.emitSortCall(x, selector); handled {
				return err
			}

			if pkg, ok := selector.X.(*ast.Ident); ok {
				if name, ok := e.stdlibFuncNameForIdent(pkg, selector.Sel.Name); ok {
					// a helper that waits is a delegation. that's what lets a sleep hand the turn
					// to another goroutine
					if runtimeGeneratorHelpers[name] {
						e.needsRuntime = true
						e.write("(yield* ")
						delegated = true
					}

					e.write(name)
					if pkg.Name != "math" || selector.Sel.Name == "Signbit" || selector.Sel.Name == "IsInf" {
						e.needsRuntime = true
					}
					e.write("(")
					for i, arg := range x.Args {
						if i > 0 {
							e.write(", ")
						}

						// go spreads a multi-value call used as the only argument into the variadic
						// parameter list
						spread := len(x.Args) == 1 && e.isVariadicCall(x) && e.isMultiValueCall(arg)

						boxed := false

						if spread {
							if names, kinds, ok := e.tupleSpreadNames(arg); ok {
								e.needsRuntime = true
								e.write("...go2jsBoxTuple((")
								boxed = true

								if err := e.emitCallArgument(x, i, arg); err != nil {
									return err
								}

								e.write("), [")
								for j, name := range names {
									if j > 0 {
										e.write(", ")
									}
									e.write(javaScriptStringLiteral(name))
								}
								e.write("], [")
								for j, kind := range kinds {
									if j > 0 {
										e.write(", ")
									}
									e.write(javaScriptStringLiteral(kind))
								}
								e.write("])")
							} else {
								e.write("...(")
							}
						}

						if !boxed {
							if err := e.emitCallArgument(x, i, arg); err != nil {
								return err
							}
						}

						if spread && !boxed {
							e.write(")")
						}
					}
					if delegated {
						e.write(")")
					}
					e.write(")")
					return nil
				}
			}

			if handled, err := e.emitAnonymousPromotedCall(x, selector); handled {
				return err
			}

			if e.isInterfaceMethod(selector) {
				return e.emitInterfaceCall(x, selector)
			}
			if e.isDirectMethodCall(selector) {
				if handled, err := e.emitNilSafeMethodCall(x, selector); handled {
					return err
				}

				if handled, err := e.emitScalarNamedMethodCall(x, selector); handled {
					return err
				}

				if handled, err := e.emitNamedAggregateMethodCall(x, selector); handled {
					return err
				}

				// a method declared in the file being written was written as a generator, so
				// the call hands the turn to it. a method that came in with an import is a
				// runtime helper and just runs where it stands
				programMethod := false
				plainMethod := false
				if selection := e.selectionOf(selector); selection != nil && e.programFunction(selection.Obj()) {
					if singleDirect(selection) && e.plainObject(selection.Obj()) {
						plainMethod = true
					} else {
						programMethod = true
						e.write("(yield* ")
					}
				} else if selection := e.selectionOf(selector); selection != nil && e.waitingStub(selection.Obj()) {
					// a method of a bound library that waits on a promise is a generator in its
					// shim
					programMethod = true
					e.write("(yield* ")
				} else if e.waitingRuntimeMethod(selector) {
					// a pipe read waits for the other end, so the call hands the turn over
					programMethod = true
					e.write("(yield* ")
				}

				if err := e.emitExpr(selector.X); err != nil {
					return err
				}

				// a method the struct has through an embedded field is called on the embedded
				// value itself, found by the fields it's reached through
				for _, embedded := range e.embeddedPath(selector) {
					e.write(".")
					e.write(embedded)
				}

				e.write(".")
				e.write(selector.Sel.Name)

				if plainMethod {
					e.write("$")
				}

				e.write("(")
				for i, arg := range x.Args {
					if i > 0 {
						e.write(", ")
					}
					if err := e.emitCallArgument(x, i, arg); err != nil {
						return err
					}
				}
				if programMethod {
					e.write(")")
				}
				e.write(")")
				return nil
			}
		}

		if name, ok := e.builtinName(x); ok && (name == "go2jsLen" || name == "go2jsCap") && len(x.Args) == 1 {
			// the length of a pointer to an array is the length of its type, even when
			// it's nil, but the operand still gets evaluated
			if length, isArrayPointer := e.pointerToArrayLength(x.Args[0]); isArrayPointer {
				e.write("(")

				if err := e.emitExpr(x.Args[0]); err != nil {
					return err
				}

				e.write(", " + strconv.FormatInt(length, 10) + ")")

				return nil
			}
		}

		// make on a map takes no args. the one named map whose methods live on a
		// runtime object is a header, so it gets made as that object and not a plain
		// map
		if name, ok := e.builtinName(x); ok && name == "go2jsMakeMap" {
			full := ""
			typeArgs := ""

			if len(x.Args) > 0 {
				if made := e.analyzedType(x.Args[0]); made != nil {
					if object, ok := gotypes.Unalias(made).(*gotypes.Named); ok && object.Obj() != nil {
						full = object.String()
						typeArgs = e.genericNamedTypeArgsExpression(object)
					}
				}
			}

			if typeArgs != "" {
				e.needsRuntime = true
				e.write("go2jsWithTypeArgs(")
			}

			if full == "net/http.Header" || full == "http.Header" {
				e.needsRuntime = true
				e.write("go2jsMapTyped(")
				e.write(strconv.Quote(full))
				e.write(", go2jsMakeMap())")
			} else {
				e.write("go2jsMakeMap()")
			}

			if typeArgs != "" {
				e.write(", [" + typeArgs + "])")
			}

			return nil
		}

		if name, ok := e.builtinName(x); ok {
			e.write(name)

			if isFmtPrintBuiltin(x) {
				e.needsRuntime = true

				if err := e.emitFmtPrintArguments(x); err != nil {
					return err
				}

				return nil
			}
			if runtimeBuiltins[name] {
				e.needsRuntime = true
			}

			if name == "go2jsClear" && len(x.Args) == 1 {
				e.write("(")

				if err := e.emitExpr(x.Args[0]); err != nil {
					return err
				}

				e.write(", ")
				zero := "null"

				if elem := collectionElementType(e.analyzedType(x.Args[0])); elem != nil {
					zero = e.collectionZeroValue(elem)

					if !collectionZeroIsShared(zero) {
						zero = "() => (" + zero + ")"
					}
				}

				e.write(zero)
				e.write(")")
				return nil
			}

			// delete names the key of a map, so the key is written the way the map's key
			// type is written. same as a lookup or a store
			if name == "go2jsMapDelete" && len(x.Args) == 2 {
				e.write("(")

				if err := e.emitExpr(x.Args[0]); err != nil {
					return err
				}

				e.write(", ")

				if err := e.emitMapKey(x.Args[0], x.Args[1]); err != nil {
					return err
				}

				e.write(")")
				return nil
			}
		} else {
			if callForm == callYield {
				e.write("(yield* ")
			}

			if callForm == callDelegate {
				e.needsRuntime = true
				e.write("(yield* go2jsCall(")
			}

			if err := e.emitCallFunction(x.Fun); err != nil {
				return err
			}

			if callForm == callPlainProgram {
				e.write("$")
			}

			if callForm == callDelegate {
				e.write(", null, [")
			}
		}

		// a delegated call carries its args in a list, not between parens, because
		// the runtime is the one making the call
		if callForm != callDelegate {
			e.write("(")
		}

		if _, ok := e.genericInstance(x.Fun); ok {
			if err := e.emitGenericDescriptors(x.Fun); err != nil {
				return err
			}

			if len(x.Args) > 0 {
				e.write(", ")
			}
		}

		for i, arg := range x.Args {
			if i > 0 {
				e.write(", ")
			}
			if ident, ok := x.Fun.(*ast.Ident); ok && ident.Name == "println" && e.isFloatExpr(arg) && e.exprOverride[arg] == "" {
				e.needsRuntime = true
				e.write("go2jsFloat(")
				if err := e.emitExpr(arg); err != nil {
					return err
				}
				e.write(")")
				continue
			}
			if e.isPrintCall(x) && (e.isErrorExpr(arg) || e.isErrorInterfaceExpr(arg)) {
				e.needsRuntime = true
				e.write("go2jsErrorString(")
				if err := e.emitExpr(arg); err != nil {
					return err
				}
				e.write(")")
				continue
			}
			// go forwards a multi-value call used as the only arg of a call whose params
			// match those results
			if len(x.Args) == 1 && (e.spreadsMultiValueCall(x, arg) || e.builtinSpreadsMultiValueCall(x, arg)) {
				if name, ok := e.builtinName(x); ok && (name == "go2jsBuiltinPrint" || name == "go2jsBuiltinPrintln" || name == "go2jsPrint" || name == "go2jsPrintln") {
					e.needsRuntime = true
					e.write("...go2jsBuiltinPrintTuple(")

					if err := e.emitExpr(arg); err != nil {
						return err
					}

					e.write(", [")
					kinds := e.builtinPrintTupleKinds(arg)

					for i, kind := range kinds {
						if i > 0 {
							e.write(", ")
						}
						e.write(javaScriptStringLiteral(kind))
					}

					e.write("])")
					continue
				}

				e.write("...(")

				if err := e.emitExpr(arg); err != nil {
					return err
				}

				e.write(")")
				continue
			}

			if err := e.emitCallArgument(x, i, arg); err != nil {
				return err
			}
		}

		if e.needsEmptyVariadicArgument(x) {
			_, instance := e.genericInstance(x.Fun)
			if len(x.Args) > 0 || instance {
				e.write(", ")
			}

			e.write("[]")
		}

		if callForm == callDelegate {
			e.write("]))")
		} else {
			if callForm == callYield {
				e.write(")")
			}

			e.write(")")
		}

	case *ast.SelectorExpr:
		if handled, err := e.emitPackageValue(x); handled {
			return err
		}

		if pkg, ok := x.X.(*ast.Ident); ok && pkg.Name == "http" {
			switch x.Sel.Name {
			case "MethodGet":
				e.write(`"GET"`)
				return nil
			}
		}

		if method, signature, kind, ok := e.selectorMethod(x); ok {
			if kind == gotypes.MethodVal {
				if handled, err := e.emitNilSafeMethodValue(x); handled {
					return err
				}

				if handled, err := e.emitScalarNamedMethodValue(x); handled {
					return err
				}
			}

			e.needsRuntime = true

			switch kind {
			case gotypes.MethodVal:
				e.write("go2jsMethodValue(")

				boxedParam := false
				if param, isParam := e.analyzedType(x.X).(*gotypes.TypeParam); isParam {
					if descriptor, found := e.currentGenericTypeDescriptor(param); found {
						e.write("go2jsBoxTyped(")
						if err := e.emitExpr(x.X); err != nil {
							return err
						}
						e.write(", " + descriptor + ")")
						boxedParam = true
					}
				}

				if !boxedParam {
					if err := e.emitMethodValueOperand(x, signature); err != nil {
						return err
					}
				}
				e.write(", ")
				e.write(strconv.Quote(method.Name()))
				e.write(", ")
				e.write(strconv.FormatBool(e.methodValueCopiesReceiver(signature)))
				e.write(", ")

				declaredType := ""

				// a promoted method is looked up through the embedding proxy, not the outer
				// type's method table, which would call it with the wrong receiver
				if operandType := e.analyzedType(x.X); operandType != nil && !e.isPromotedNamedStructMethod(x) {
					declaredType = goTypeName(operandType)
				}

				e.write(strconv.Quote(declaredType))
				e.write(")")
				return nil

			case gotypes.MethodExpr:
				if handled, err := e.emitScalarNamedMethodExpr(x); handled {
					return err
				}

				if t := e.analyzedType(x.X); t != nil {
					if _, isInterface := gotypes.Unalias(t).Underlying().(*gotypes.Interface); isInterface {
						boxed := "receiver"
						if param, isParam := gotypes.Unalias(t).(*gotypes.TypeParam); isParam {
							if descriptor, found := e.currentGenericTypeDescriptor(param); found {
								boxed = "go2jsBoxTyped(receiver, " + descriptor + ")"
							}
						}

						e.write("function* (receiver, ...args) { return yield* go2jsInterfaceCall(" + boxed + ", ")
						e.write(strconv.Quote(method.Name()))
						e.write(", ...args); }")

						return nil
					}
				}

				if sel, isSel := x.X.(*ast.SelectorExpr); isSel {
					if pkg, isPkg := sel.X.(*ast.Ident); isPkg && pkg.Name == "reflect" && (sel.Sel.Name == "Type" || sel.Sel.Name == "Value") {
						e.write("function* (receiver, ...args) { return go2jsReflectInvoke(")
						e.write(strconv.Quote("reflect." + sel.Sel.Name))
						e.write(", ")
						e.write(strconv.Quote(method.Name()))
						e.write(", receiver, ...args); }")

						return nil
					}
				}

				if name, ok := e.tableMethodReceiver(x, method); ok {
					e.needsRuntime = true
					e.write("function* (receiver, ...args) { return go2jsNamedMethodCall(receiver, ")
					e.write(strconv.Quote(name))
					e.write(", ")
					e.write(strconv.Quote(method.Name()))
					e.write(", ...args); }")
					return nil
				}

				e.write("go2jsMethodExpression(")
				e.write(strconv.Quote(method.Name()))
				e.write(", ")
				e.write(strconv.FormatBool(e.methodValueCopiesReceiver(signature)))

				// a pointer method can be asked of a nil pointer, which has no class of its
				// own. so the type's class gets passed in
				if t := e.analyzedType(x.X); t != nil {
					if ptr, isPtr := gotypes.Unalias(t).(*gotypes.Pointer); isPtr {
						t = ptr.Elem()
					}

					if named, isNamed := gotypes.Unalias(t).(*gotypes.Named); isNamed && named.Obj().Pkg() != nil {
						if _, isStruct := named.Underlying().(*gotypes.Struct); isStruct && named.Obj().Parent() == named.Obj().Pkg().Scope() && named.TypeParams().Len() == 0 {
							e.write(", ")
							e.write(typeJavaScriptName(named.Obj().Name()))
						}
					}
				}

				e.write(")")
				return nil
			}
		}

		if err := e.checkSupportedPackageSelector(x); err != nil {
			return err
		}

		if err := e.emitExpr(x.X); err != nil {
			return err
		}

		for _, embedded := range e.anonymousFieldPath(x) {
			e.write(".")
			e.write(embedded)
		}

		e.write(".")
		e.write(x.Sel.Name)

	case *ast.IndexExpr:
		if e.isGenericInstantiation(x) {
			return e.emitGenericFunctionValue(x)
		}

		// x[i] on a T that may be a string or a slice of bytes: only the value
		// knows, so it is asked when the code runs
		if param, isParam := gotypes.Unalias(e.analyzedType(x.X)).(*gotypes.TypeParam); isParam && typeSetHas(param.Constraint().Underlying(), isStringBasic, 0) {
			e.needsRuntime = true
			e.write("go2jsIndexGeneric(")

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			e.write(", ")

			if err := e.emitExpr(x.Index); err != nil {
				return err
			}

			e.write(")")

			return nil
		}

		if e.isStringIndexExpr(x) {
			e.needsRuntime = true
			e.write("go2jsStringIndexByte(")

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			e.write(", ")

			if err := e.emitExpr(x.Index); err != nil {
				return err
			}

			e.write(")")

			return nil
		}

		if e.isMapExpr(x.X) {
			e.needsRuntime = true

			if e.mapLookupPairTarget {
				e.write("go2jsMapGetOK(")
			} else {
				e.write("go2jsMapGet(")
			}

			if err := e.emitExpr(x.X); err != nil {
				return err
			}
			e.write(", ")
			if err := e.emitMapKey(x.X, x.Index); err != nil {
				return err
			}
			e.write(", ")
			e.write(e.zeroValue(e.mapValueType(x)))

			e.write(")")
			return nil
		}

		if e.isStringIndexExpr(x) {
			e.needsRuntime = true
			e.write("go2jsStringByteAt(")

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			e.write(", ")

			if err := e.emitExpr(x.Index); err != nil {
				return err
			}

			e.write(")")
			return nil
		}

		// reading past the end of a slice or array is a runtime fault in go. js would
		// say undefined or quietly grow the array. targets are left alone, a check
		// can't stand where an assignment wants a plain reference
		if !e.inTarget && e.isArrayOrSliceExpr(x.X) {
			e.needsRuntime = true
			e.write("go2jsIndex(")

			pointer := false

			if t := e.analyzedType(x.X); t != nil {
				_, pointer = gotypes.Unalias(t).Underlying().(*gotypes.Pointer)
			}

			if pointer {
				e.write("go2jsArrayPointer(")
			}

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			if pointer {
				e.write(")")
			}

			e.write(", ")

			if err := e.emitExpr(x.Index); err != nil {
				return err
			}

			e.write(")")

			return nil
		}

		if err := e.emitExpr(x.X); err != nil {
			return err
		}

		e.write("[")

		if err := e.emitExpr(x.Index); err != nil {
			return err
		}

		e.write("]")

	case *ast.IndexListExpr:
		if e.isGenericInstantiation(x) {
			return e.emitGenericFunctionValue(x)
		}
		return fmt.Errorf("unsupported generic index list expression")

	case *ast.SliceExpr:
		if e.isArrayOrSliceExpr(x.X) {
			return e.emitSliceExpression(x)
		}

		if e.isStringSliceExpr(x) {
			e.needsRuntime = true
			e.write("go2jsStringSlice(")

			if err := e.emitExpr(x.X); err != nil {
				return err
			}

			e.write(", ")

			if x.Low != nil {
				if err := e.emitExpr(x.Low); err != nil {
					return err
				}
			} else {
				e.write("undefined")
			}

			e.write(", ")

			if x.High != nil {
				if err := e.emitExpr(x.High); err != nil {
					return err
				}
			} else {
				e.write("undefined")
			}

			e.write(")")

			return nil
		}

		if err := e.emitExpr(x.X); err != nil {
			return err
		}

		e.write(".slice(")

		if x.Low != nil {
			if err := e.emitExpr(x.Low); err != nil {
				return err
			}
		} else if x.High != nil {
			e.write("0")
		}

		if x.High != nil {
			e.write(", ")

			if err := e.emitExpr(x.High); err != nil {
				return err
			}
		}

		e.write(")")

	case *ast.TypeAssertExpr:
		return e.emitTypeAssert(x)

	case *ast.CompositeLit:
		if ok, err := e.emitNamedCollectionCompositeLit(x); ok {
			return err
		}
		if emitted, err := e.emitCollectionCompositeLit(x); emitted || err != nil {
			return err
		}

		// a map type can have any name, so the type decides, not how it's spelled
		if isMapType(e.analyzedType(x)) {
			mapValue := e.mapLiteralValueType(x)
			mapType := e.analyzedType(x)
			typeArgs := ""

			if named, ok := gotypes.Unalias(mapType).(*gotypes.Named); ok {
				typeArgs = e.genericNamedTypeArgsExpression(named)
			}

			e.needsRuntime = true

			if typeArgs != "" {
				e.write("go2jsWithTypeArgs(")
			}

			if mapType != nil {
				e.write("go2jsMapTyped(")
				e.write(strconv.Quote(goTypeName(mapType)))
				e.write(", ")
			}

			e.write("go2jsMap([")

			for i, elt := range x.Elts {
				if i > 0 {
					e.write(", ")
				}

				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					return fmt.Errorf("unsupported map literal element: %T", elt)
				}

				e.write("[")
				if err := e.emitExpr(kv.Key); err != nil {
					return err
				}
				e.write(", ")

				if isInterfaceTarget(mapValue) {
					if err := e.emitInterfaceValue(kv.Value, mapValue); err != nil {
						return err
					}
				} else if err := e.emitExpr(kv.Value); err != nil {
					return err
				}

				e.write("]")
			}

			e.write("])")

			if mapType != nil {
				e.write(")")
			}

			if typeArgs != "" {
				e.write(", [" + typeArgs + "])")
			}

			return nil
		}

		if emitted, err := e.emitStructCompositeLit(x); emitted || err != nil {
			return err
		}

		elementType := e.compositeElementType(x)

		// [N]T is an array and []T is a slice, and we tell them apart by length, not
		// by the brackets (same for both, thanks). an array is a value, so one built
		// here is marked as such and copying it makes a real copy, not a second name
		// for the same elements.
		// the literal's type comes from the analysis, not the brackets, because an
		// element of a composite literal can leave its own type out and borrow the one
		// it sits in
		fixedArray := false

		switch t := e.analyzedType(x); {
		case t == nil:
			if arrayType, ok := x.Type.(*ast.ArrayType); ok && arrayType.Len != nil {
				fixedArray = true
			}
		default:
			if _, ok := t.Underlying().(*gotypes.Array); ok {
				fixedArray = true
			}
		}

		// an array literal with no elements is the zero value of the array type: as
		// many elements as the type says, each at the zero value of the element type
		if fixedArray && len(x.Elts) == 0 {
			e.write(e.zeroValue(e.analyzedType(x)))
			return nil
		}

		// an array written with fewer values than it holds is still the whole array,
		// with the missing ones at their zero values. not a shorter array pretending
		// to have the length
		arrayLength := 0

		if fixedArray {
			if declared := e.analyzedType(x); declared != nil {
				if array, ok := declared.Underlying().(*gotypes.Array); ok {
					arrayLength = int(array.Len())
				}
			} else if arrayType, ok := x.Type.(*ast.ArrayType); ok {
				if length, ok := e.constantInt(arrayType.Len); ok {
					arrayLength = length
				}
			}

			for _, elt := range x.Elts {
				if _, keyed := elt.(*ast.KeyValueExpr); keyed {
					arrayLength = 0
					break
				}
			}
		}

		// a slice of a named type says what it holds when asked, same as a map
		// literal is marked with the type it was written as, so printing gives the
		// type go gives it
		sliceTypeName := ""

		if !fixedArray {
			if declared := e.analyzedType(x); declared != nil {
				if _, ok := declared.Underlying().(*gotypes.Slice); ok {
					sliceTypeName = declared.String()
				}
			}
		}

		if sliceTypeName != "" {
			e.needsRuntime = true
			e.write("go2jsSliceTyped(")
			e.write(e.runtimeTypeNameExpression(e.analyzedType(x), sliceTypeName))
			e.write(", [")
		} else if fixedArray {
			e.write("go2jsMarkArray([")
		} else if x.Type != nil {
			if _, ok := x.Type.(*ast.ArrayType); ok {
				e.write("[")
			} else {
				e.write("{")
			}
		} else {
			e.write("[")
		}

		for i, elt := range x.Elts {
			if i > 0 {
				e.write(", ")
			}

			if isInterfaceTarget(elementType) {
				if err := e.emitInterfaceValue(elt, elementType); err != nil {
					return err
				}

				continue
			}

			if elementType != nil {
				if info, ok := e.analysis.Types[elt]; ok && info.Type == nil {
					_ = info
				}

				previous := e.expectedElementType
				e.expectedElementType = elementType

				// an element of a slice or array is a value of the element type, so a struct
				// there is a copy, not the struct itself. two elements written from the same
				// one are two structs, which is what a slice of records built from a template
				// needs
				if err := e.emitStructFieldValue(elt, elementType); err != nil {
					e.expectedElementType = previous
					return err
				}

				e.expectedElementType = previous

				continue
			}

			if err := e.emitExpr(elt); err != nil {
				return err
			}
		}

		if sliceTypeName != "" {
			e.write("])")
		} else if fixedArray {
			for i := len(x.Elts); i < arrayLength; i++ {
				e.write(", ")
				e.write(e.zeroValue(elementType))
			}

			e.write("])")
		} else if x.Type != nil {
			if _, ok := x.Type.(*ast.ArrayType); ok {
				e.write("]")
			} else {
				e.write("}")
			}
		} else {
			e.write("]")
		}

	case *ast.KeyValueExpr:
		if err := e.emitExpr(x.Key); err != nil {
			return err
		}

		e.write(": ")

		if err := e.emitExpr(x.Value); err != nil {
			return err
		}

	case *ast.FuncLit:
		// a go function is a generator. calling it delegates with yield*, which is
		// how it can wait on a channel without taking its caller down with it, and how
		// the caller can wait on it in turn
		e.write("function*(")

		if x.Type.Params != nil {
			first := true
			last := -1

			for index, field := range x.Type.Params.List {
				for _, name := range field.Names {
					if !first {
						e.write(", ")
					}

					if _, variadic := field.Type.(*ast.Ellipsis); variadic {
						e.write("...")
						last = index
					}

					e.write(e.parameterJavaScriptName(name.Name))
					first = false
				}
			}

			_ = last
		}

		e.write(") ")

		e.funcLitDepth++
		e.enterFunction(x)

		err := e.emitFuncLiteralBody(x)

		e.leaveBody()
		e.funcLitDepth--

		if err != nil {
			return err
		}

	default:
		return fmt.Errorf("unsupported expression: %T", expr)
	}

	return nil
}

// writes the body of an anonymous func. it brings its own results and named
// results instead of borrowing the ones from the func around it
func (e *emitter) emitFuncLiteralBody(literal *ast.FuncLit) error {
	previousNamed := e.namedResultsBody
	previousSignature := e.currentSignature
	previousCount := e.resultCount

	defer func() {
		e.namedResultsBody = previousNamed
		e.currentSignature = previousSignature
		e.resultCount = previousCount
	}()

	e.namedResultsBody = literal.Body
	e.resultCount = funcTypeResultCount(literal.Type)
	e.currentSignature = nil

	if e.analysis != nil {
		if signature, ok := e.analysis.TypeOf(literal).(*gotypes.Signature); ok {
			e.currentSignature = signature
		}
	}

	return e.emitFuncBody(literal.Body)
}

func (e *emitter) packageTypeConstructor(named *gotypes.Named) string {
	if named == nil || named.Obj() == nil || named.Obj().Pkg() == nil {
		return ""
	}

	return packageTypeConstructorFor(named.Obj().Pkg().Name(), named.Obj().Name())
}

// the type the analysis gives an expression, or nothing when it has none,
// which is what you can't answer questions from
func (e *emitter) typeOfExpression(expr ast.Expr) gotypes.Type {
	if e.analysis == nil || expr == nil {
		return nil
	}

	info, ok := e.analysis.Types[expr]
	if !ok || info.Type == nil {
		return nil
	}

	return info.Type
}

// is this a pointer to a go type the program doesn't declare? the runtime
// answers those with a class of its own, where the class is the value and not
// a holder around it. so the pointer is the value itself, nothing to take out
// from under it, and copying the pointer copies the value
func (e *emitter) isClassBackedPointer(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	pointer, ok := t.Underlying().(*gotypes.Pointer)
	if !ok {
		return false
	}

	named, ok := pointer.Elem().(*gotypes.Named)
	if !ok {
		return false
	}

	return e.packageTypeConstructor(named) != ""
}

// writes the expression a value of an undeclared type gets built from, so a
// literal of that type builds something the rest of the runtime recognises and
// not a class that never gets emitted
func packageTypeConstructorFor(pkg, name string) string {
	key := pkg + "." + name

	constructor, ok := packageTypes[key]

	if !ok {
		return ""
	}

	if packageTypeNew[key] {
		return "new " + constructor + "()"
	}

	return constructor + "()"
}

func (e *emitter) emitAnonymousStructLiteral(x *ast.CompositeLit, structType *gotypes.Struct) (bool, error) {
	// fmt asks an anonymous struct for its type with %T and %#v, and the
	// runtime answers with the name the value carries, so the name of the
	// declared shape is attached to the value as it is built. It is not a
	// field, so it does not join the walk of the value that %v makes.
	// A field the literal leaves out is the zero of its type, the way Go fills
	// it, and every field is written in the order it was declared, so %v reads
	// the fields the way Go reads them rather than in the order the literal
	// happened to name them.
	provided := make(map[string]ast.Expr, len(x.Elts))
	positional := make([]ast.Expr, 0, len(x.Elts))

	for _, elt := range x.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			ident, ok := kv.Key.(*ast.Ident)
			if !ok {
				return false, nil
			}

			provided[ident.Name] = kv.Value

			continue
		}

		positional = append(positional, elt)
	}

	if len(positional) > structType.NumFields() {
		return true, fmt.Errorf("too many values in anonymous struct literal")
	}

	e.write("(() => { const __v = {")

	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)

		if i > 0 {
			e.write(", ")
		}

		e.write(strconv.Quote(go2jsFieldName(field.Name())))
		e.write(": ")

		// A blank field keeps its zero value, and the value a literal gives it
		// is not evaluated at all.
		if field.Name() == blankIdentifier {
			e.write(e.zeroValue(field.Type()))
			continue
		}

		var value ast.Expr

		if i < len(positional) {
			value = positional[i]
		} else {
			value = provided[go2jsFieldName(field.Name())]
		}

		if value == nil {
			e.write(e.zeroValue(field.Type()))

			continue
		}

		if err := e.emitStructFieldValue(value, field.Type()); err != nil {
			return true, err
		}
	}

	e.write("}; Object.defineProperty(__v, \"__go2js_type_name\", {value: ")
	e.write(strconv.Quote(goStructTypeName(structType)))
	// The name of each field and the type it was declared as travel with the
	// value, because an anonymous struct has no constructor to carry them and
	// the runtime needs them to print a field the way its own type asks.
	e.write("}); Object.defineProperty(__v, \"__go2js_struct_fields\", {value: ")
	e.write(goStructFieldDescriptors(structType))
	e.write("}); ")

	var embedded []string

	for i := 0; i < structType.NumFields(); i++ {
		if structType.Field(i).Embedded() {
			embedded = append(embedded, strconv.Quote(go2jsFieldName(structType.Field(i).Name())))
		}
	}

	if len(embedded) > 0 {
		e.needsRuntime = true
		e.write("return go2jsEmbedProxy(__v, [")
		e.write(strings.Join(embedded, ", "))
		e.write("]);")
	} else {
		e.write("return __v;")
	}

	e.write(" })()")

	return true, nil
}

// isFileModeType reports whether a type is a file mode, which os.FileMode and
// fs.FileMode are two names for rather than two types.
func isFileModeType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	named, ok := gotypes.Unalias(t).(*gotypes.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
		return false
	}

	return named.Obj().Pkg().Path() == "io/fs" && named.Obj().Name() == "FileMode"
}

// isReflectChanDirType reports whether a type is reflect.ChanDir, whose values
// carry a String method that a plain number would not have.
func isReflectChanDirType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	named, ok := gotypes.Unalias(t).(*gotypes.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
		return false
	}

	return named.Obj().Pkg().Path() == "reflect" && named.Obj().Name() == "ChanDir"
}

// isTimeType reports whether a type is a moment of the clock, which the runtime
// holds as a date rather than as a struct with fields of its own.
func isTimeType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	named, ok := gotypes.Unalias(t).(*gotypes.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
		return false
	}

	return named.Obj().Pkg().Path() == "time" && named.Obj().Name() == "Time"
}

// mayAliasStructValue reports whether an expression reads a struct that already
// exists rather than building a new one, which is the case where a copy has to
// be made to keep the two apart.
func mayAliasStructValue(expr ast.Expr) bool {
	for {
		switch node := expr.(type) {
		case *ast.ParenExpr:
			expr = node.X
		case *ast.SelectorExpr:
			return true
		case *ast.IndexExpr:
			return true
		case *ast.StarExpr:
			expr = node.X
		case *ast.Ident:
			return true
		case *ast.TypeAssertExpr:
			expr = node.X
		default:
			return false
		}
	}
}

// emitStructFieldValue emits the value written into a struct field. A struct
// holds its fields by value, so one struct stored in another is a copy of it,
// and a program that writes to the original afterwards expects the copy to
// keep what it was given. JavaScript objects are references, so storing one as
// it stands would let the later change reach back into the copy.
func (e *emitter) emitStructFieldValue(expr ast.Expr, fieldType gotypes.Type) error {
	// A mark of a file is asked of by its marks, so a number written where one
	// is expected is given as one rather than left as the number it was.
	if isFileModeType(fieldType) {
		e.needsRuntime = true
		e.write("go2jsFileMode(")

		if err := e.emitExpr(expr); err != nil {
			return err
		}

		e.write(")")

		return nil
	}

	if !mayAliasStructValue(expr) {
		return e.emitExpr(expr)
	}

	if _, isArray := fieldType.Underlying().(*gotypes.Array); isArray {
		e.needsRuntime = true
		e.write("go2jsArrayCopy(")

		if err := e.emitExpr(expr); err != nil {
			return err
		}

		e.write(")")

		return nil
	}

	if _, isStruct := fieldType.Underlying().(*gotypes.Struct); !isStruct {
		return e.emitExpr(expr)
	}

	info, found := e.analysis.Types[expr]
	if !found || info.Type == nil {
		return e.emitExpr(expr)
	}

	if _, sourceIsStruct := info.Type.Underlying().(*gotypes.Struct); !sourceIsStruct {
		return e.emitExpr(expr)
	}

	e.needsRuntime = true
	e.write("go2jsStructCopy(")

	if err := e.emitExpr(expr); err != nil {
		return err
	}

	e.write(")")

	return nil
}

// structFieldType resolves the declared type of the struct field addressed by a
// composite literal key.
func structFieldType(structType *gotypes.Struct, key ast.Expr) gotypes.Type {
	ident, ok := key.(*ast.Ident)
	if !ok || structType == nil {
		return nil
	}

	for i := 0; i < structType.NumFields(); i++ {
		if go2jsFieldName(structType.Field(i).Name()) == ident.Name {
			return structType.Field(i).Type()
		}
	}

	return nil
}

func (e *emitter) emitStructCompositeLit(x *ast.CompositeLit) (bool, error) {
	if e.analysis == nil {
		return false, nil
	}

	info, ok := e.analysis.Types[x]
	if !ok || info.Type == nil {
		return false, nil
	}

	declaredType := info.Type
	alias, isAlias := declaredType.(*gotypes.Alias)
	literalType := gotypes.Unalias(declaredType)

	if pointer, isPointer := pointerCoreType(literalType); isPointer {
		if _, isStruct := pointer.Elem().Underlying().(*gotypes.Struct); isStruct {
			e.needsRuntime = true
			e.write("go2jsNew(")

			nested := &ast.CompositeLit{Type: x.Type, Lbrace: x.Lbrace, Elts: x.Elts, Rbrace: x.Rbrace}
			nestedInfo := info
			nestedInfo.Type = pointer.Elem()
			previous, hadPrevious := e.analysis.Types[nested]
			e.analysis.Types[nested] = nestedInfo
			_, err := e.emitStructCompositeLit(nested)
			if hadPrevious {
				e.analysis.Types[nested] = previous
			} else {
				delete(e.analysis.Types, nested)
			}

			if err != nil {
				return true, err
			}

			e.write(")")
			return true, nil
		}
	}

	// T{...} where T is a type parameter of a struct: the literal has to
	// become the struct T stands for, so it is built by that type's class
	if param, isParam := literalType.(*gotypes.TypeParam); isParam {
		if core := typeParamCoreStruct(param); core != nil {
			if descriptor, found := e.currentGenericTypeDescriptor(param); found {
				e.needsRuntime = true
				e.write("go2jsMakeStruct(" + descriptor + ", ")
				if _, err := e.emitAnonymousStructLiteral(x, core); err != nil {
					return true, err
				}
				e.write(")")
				return true, nil
			}
		}
	}

	structType, ok := literalType.Underlying().(*gotypes.Struct)
	if !ok {
		return false, nil
	}

	named, isNamed := literalType.(*gotypes.Named)
	if !isNamed {
		return e.emitAnonymousStructLiteral(x, structType)
	}

	if named.Obj() != nil && named.Obj().Pkg() != nil {
		pkgPath := named.Obj().Pkg().Path()

		if pkgPath == "net/url" && named.Obj().Name() == "Values" {
			if len(x.Elts) != 0 {
				return false, nil
			}
			e.needsRuntime = true
			e.write("go2jsURLValues()")
			return true, nil
		}

		// A time is a date in the runtime rather than a declared type, so the
		// zero value of the struct is the zero instant instead of an instance
		// of a class that is never emitted.
		if pkgPath == "time" && named.Obj().Name() == "Time" && len(x.Elts) == 0 {
			e.needsRuntime = true
			e.write("go2jsTimeZero()")
			return true, nil
		}
	}

	structType, ok = named.Underlying().(*gotypes.Struct)
	if !ok {
		return false, nil
	}

	// when every value is call free (nothing that could yield, no closure) a
	// literal is built by assigning straight into the new object. the generic
	// path goes through Object.assign with a throwaway object and that showed
	// up as a fifth of a loop that does nothing but build small structs
	direct := e.packageTypeConstructor(named) == "" &&
		e.genericNamedTypeArgsExpression(named) == "" &&
		structLiteralIsDirect(x, structType)

	if direct {
		e.write("(($o) => (")
	} else if constructor := e.packageTypeConstructor(named); constructor != "" {
		e.needsRuntime = true
		e.write("Object.assign(")
		e.write(constructor)
		e.write(", {")
	} else {
		e.write("Object.assign(new ")

		// An alias names the type it stands for, so a literal of the alias is
		// built from that type rather than from a second class that would have
		// none of its fields or methods.
		if isAlias && alias.Obj() != nil {
			e.write(e.typeReferenceObject(alias.Obj()))
		} else {
			e.write(e.typeReference(named))
		}

		e.write("(")
		if args := e.genericNamedTypeArgsExpression(named); args != "" {
			e.needsRuntime = true
			e.write(args)
		}
		e.write("), {")
	}

	written := 0

	for i, elt := range x.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if written > 0 {
				e.write(", ")
			}

			written++

			// JavaScript object keys may be reserved words, so the declared field
			// name is written verbatim to match how field reads are emitted.
			if direct {
				e.write("$o.")
			}
			if ident, ok := kv.Key.(*ast.Ident); ok {
				e.write(ident.Name)
			} else if err := e.emitExpr(kv.Key); err != nil {
				return true, err
			}
			if direct {
				e.write(" = ")
			} else {
				e.write(": ")
			}

			fieldType := structFieldType(structType, kv.Key)
			if isInterfaceTarget(fieldType) {
				if err := e.emitInterfaceFieldValue(kv.Value, fieldType); err != nil {
					return true, err
				}
			} else if err := e.emitStructFieldValue(kv.Value, fieldType); err != nil {
				return true, err
			}
			continue
		}

		if i >= structType.NumFields() {
			return true, fmt.Errorf("too many values in struct literal %s", named.Obj().Name())
		}

		field := structType.Field(i)
		if field.Name() == blankIdentifier {
			continue
		}

		if written > 0 {
			e.write(", ")
		}

		written++

		if direct {
			e.write("$o.")
		}
		e.write(go2jsFieldName(field.Name()))
		if direct {
			e.write(" = ")
		} else {
			e.write(": ")
		}

		fieldType := field.Type()
		if isInterfaceTarget(fieldType) {
			if err := e.emitInterfaceFieldValue(elt, fieldType); err != nil {
				return true, err
			}
		} else if err := e.emitStructFieldValue(elt, fieldType); err != nil {
			return true, err
		}
	}

	if direct {
		if written > 0 {
			e.write(", ")
		}

		e.write("$o))(new ")

		if isAlias && alias.Obj() != nil {
			e.write(e.typeReferenceObject(alias.Obj()))
		} else {
			e.write(e.typeReference(named))
		}

		e.write("())")

		return true, nil
	}

	e.write("})")
	return true, nil
}

// can the literal be built by assigning into the new object? only when no
// value in it can yield or run a closure, because that would end up inside an
// arrow function that is not a generator.
func structLiteralIsDirect(lit *ast.CompositeLit, structType *gotypes.Struct) bool {
	if len(lit.Elts) == 0 {
		return false
	}

	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if _, isIdent := kv.Key.(*ast.Ident); !isIdent {
				return false
			}

			elt = kv.Value
		}

		clean := true

		ast.Inspect(elt, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.CallExpr, *ast.FuncLit, *ast.CompositeLit, *ast.TypeAssertExpr:
				clean = false
			case *ast.UnaryExpr:
				if n.Op == token.ARROW || n.Op == token.AND {
					clean = false
				}
			}

			return clean
		})

		if !clean {
			return false
		}
	}

	return true
}

func (e *emitter) functionResultCount(fn *ast.FuncDecl) int {
	if e.analysis == nil || fn.Name == nil {
		return 0
	}

	obj := e.analysis.Defs[fn.Name]
	function, ok := obj.(*gotypes.Func)
	if !ok {
		return 0
	}

	results := function.Type().(*gotypes.Signature).Results()
	return results.Len()
}

func (e *emitter) isMultiReturnCall(expr ast.Expr) bool {
	if e.isChannelRecvExpr(expr) {
		return true
	}

	if e.isMapLookupExpr(expr) {
		return true
	}

	if assert, ok := expr.(*ast.TypeAssertExpr); ok {
		return assert.Type != nil
	}

	call, ok := expr.(*ast.CallExpr)
	if !ok || e.analysis == nil {
		return false
	}

	// A function written where it is called has no declaration to look up, so
	// its own result list says whether it answers with several values.
	if literal, ok := unparen(call.Fun).(*ast.FuncLit); ok {
		return funcTypeResultCount(literal.Type) > 1
	}

	// f[int]() names the same function as f(), the brackets only pick the types
	switch instance := call.Fun.(type) {
	case *ast.IndexExpr:
		call = &ast.CallExpr{Fun: instance.X, Args: call.Args}
	case *ast.IndexListExpr:
		call = &ast.CallExpr{Fun: instance.X, Args: call.Args}
	}

	if selector, ok := call.Fun.(*ast.SelectorExpr); ok {
		if selection := e.analysis.Selections[selector]; selection != nil {
			if method, ok := selection.Obj().(*gotypes.Func); ok {
				if signature, ok := method.Type().(*gotypes.Signature); ok {
					return signature.Results() != nil && signature.Results().Len() > 1
				}
			}
		}

		if e.isStdlibMethodMultiReturn(selector) {
			return true
		}

		if pkg, ok := selector.X.(*ast.Ident); ok {
			if override, known := multiReturnStdlibFuncs[pkg.Name+"."+selector.Sel.Name]; known {
				return override
			}
		}

		if isMultiReturnObject(e.analysis.Uses[selector.Sel]) {
			return true
		}

		return false
	}

	ident, ok := call.Fun.(*ast.Ident)
	if !ok {
		return false
	}

	obj := e.analysis.Uses[ident]
	if obj == nil {
		obj = e.analysis.Defs[ident]
	}

	return isMultiReturnObject(obj)
}

// selectorReceiverType resolves the receiver type of a method selector whose
// receiver is itself a call, for example template.New("t").Parse(text).
func (e *emitter) selectorReceiverType(selector *ast.SelectorExpr) gotypes.Type {
	call, ok := selector.X.(*ast.CallExpr)
	if !ok || e.analysis == nil {
		return nil
	}

	fun, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	ident, ok := fun.X.(*ast.Ident)
	if !ok {
		return nil
	}

	alias, ok := e.analysis.Uses[ident].(*gotypes.PkgName)
	if !ok || alias.Imported() == nil {
		return nil
	}

	name := alias.Imported().Path() + "." + fun.Sel.Name

	return shimReceiverTypes[name]
}

var shimReceiverTypes = map[string]gotypes.Type{
	"text/template.New": mustNamedType("text/template", "Template"),
}

func mustNamedType(path string, name string) gotypes.Type {
	pkg := gotypes.NewPackage(path, name)
	object := gotypes.NewTypeName(token.NoPos, pkg, name, nil)

	return gotypes.NewNamed(object, nil, nil)
}

func isMultiReturnObject(obj gotypes.Object) bool {
	if obj == nil {
		return false
	}

	switch value := obj.(type) {
	case *gotypes.Func:
		return hasMultipleResults(value.Type())
	case *gotypes.Var:
		return hasMultipleResults(value.Type())
	}

	return false
}

func hasMultipleResults(typ gotypes.Type) bool {
	signature, ok := typ.Underlying().(*gotypes.Signature)
	if !ok || signature.Results() == nil {
		return false
	}

	return signature.Results().Len() > 1
}

func (e *emitter) isStdlibMethodMultiReturn(selector *ast.SelectorExpr) bool {
	if e.analysis == nil || selector.Sel == nil {
		return false
	}

	receiver := e.analyzedType(selector.X)
	if receiver == nil {
		receiver = e.selectorReceiverType(selector)
	}

	if receiver == nil {
		return false
	}

	if pointer, ok := receiver.(*gotypes.Pointer); ok {
		receiver = pointer.Elem()
	}

	named, ok := receiver.(*gotypes.Named)
	if !ok {
		return false
	}

	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return false
	}

	key := obj.Pkg().Path() + "." + obj.Name() + "." + selector.Sel.Name
	if !stdlibMethodMultiReturn[key] {
		return false
	}

	return true
}

var stdlibMethodMultiReturn = map[string]bool{
	"bytes.Buffer.ReadString":      true,
	"bytes.Buffer.ReadBytes":       true,
	"bytes.Buffer.WriteTo":         true,
	"bytes.Buffer.ReadFrom":        true,
	"bytes.Buffer.Read":            true,
	"bytes.Buffer.ReadByte":        true,
	"text/template.Template.Parse": true,
	"text/template.Template.New":   true,
}

func (e *emitter) isErrorsAsCall(call *ast.CallExpr) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "As" || len(call.Args) != 2 {
		return false
	}

	pkg, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}

	if e.analysis != nil {
		if resolved, ok := e.analysis.Uses[pkg].(*gotypes.PkgName); ok {
			return resolved.Imported().Path() == "errors"
		}
	}

	return pkg.Name == "errors"
}

func (e *emitter) emitErrorsAs(call *ast.CallExpr) error {
	e.needsRuntime = true

	// A target whose type only the value carries is judged at the call, and one
	// that is plainly wrong is refused before the program runs at all.
	checkedTarget := e.errorsAsTargetPanic(call) == errorsAsRuntimeTarget

	if message := e.errorsAsTargetPanic(call); message != "" {
		if !checkedTarget {
			e.write("go2jsPanic(")
			e.write(strconv.Quote(message))
			e.write(")")

			return nil
		}

		e.needsRuntime = true
	}

	e.write("go2jsErrorsAs(")

	if err := e.emitExpr(call.Args[0]); err != nil {
		return err
	}

	e.write(",")

	if checkedTarget {
		e.write("go2jsErrorsAsCheckTarget(")
	}

	if err := e.emitExpr(call.Args[1]); err != nil {
		return err
	}

	if checkedTarget {
		e.write(")")
	}

	e.write(",")

	target := e.analysis.TypeOf(call.Args[1])
	if pointer, ok := target.(*gotypes.Pointer); ok {
		target = pointer.Elem()
	}

	if _, isInterface := target.Underlying().(*gotypes.Interface); isInterface {
		if newCall, ok := call.Args[1].(*ast.CallExpr); ok {
			if ident, ok := newCall.Fun.(*ast.Ident); ok && ident.Name == "new" && len(newCall.Args) == 1 {
				if element := e.analyzedType(newCall.Args[0]); element != nil {
					target = element
				}
			}
		}
	}

	e.write(strconv.Quote(concreteTypeName(target)) + ")")

	return nil
}

// The two complaints Go's errors.As makes about a target it cannot fill in.
const (
	nonPointerTargetMessage = "errors: target must be a non-nil pointer"
	errorTargetMessage      = "errors: *target must be interface or implement error"

	// errorsAsRuntimeTarget stands for a target whose type is only known once
	// the call runs, so it is handed to the runtime to judge.
	errorsAsRuntimeTarget = "\x00runtime"
)

// errorsAsTargetPanic reports the panic message Go's errors.As raises for an
// invalid target, or "" when the target is a non-nil pointer to an interface or
// to a type implementing error.
func (e *emitter) errorsAsTargetPanic(call *ast.CallExpr) string {
	if call == nil || len(call.Args) < 2 {
		return ""
	}

	argument := call.Args[1]
	if ident, ok := argument.(*ast.Ident); ok && ident.Name == "nil" && ident.Obj == nil {
		return "errors: target cannot be nil"
	}

	if e.analysis == nil {
		return ""
	}

	// The address of a variable is the one target whose value cannot be read
	// here, so a pointer to an interface is left to the existing runtime
	// behaviour. Every other target is judged on its own type.
	if address, ok := argument.(*ast.UnaryExpr); ok && address.Op == token.AND {
		element := e.analyzedType(address.X)

		if isInterfaceTarget(element) {
			return ""
		}

		if implementsErrorType(element) {
			return ""
		}

		return errorTargetMessage
	}

	// Anything else has to reach the call as a non-nil pointer, and what the
	// pointer points at has to be able to hold an error. Whether the pointer is
	// nil is a question about the value, so that is left to the runtime.
	newCall, isNew := argument.(*ast.CallExpr)
	if isNew {
		ident, ok := newCall.Fun.(*ast.Ident)

		if !ok || ident.Name != "new" || len(newCall.Args) != 1 {
			return nonPointerTargetMessage
		}

		if implementsErrorType(e.analyzedType(newCall.Args[0])) {
			return ""
		}

		return errorTargetMessage
	}

	target := e.analyzedType(argument)

	pointer, ok := target.(*gotypes.Pointer)
	if !ok {
		// A value of an interface type carries its own type with it, so which
		// of the two complaints Go makes is a question for the moment the call
		// runs rather than for the type of the variable.
		if isInterfaceTarget(target) {
			return errorsAsRuntimeTarget
		}

		return nonPointerTargetMessage
	}

	if implementsErrorType(pointer.Elem()) {
		return ""
	}

	// A pointer handed over as a value may still be standing for nothing, and
	// Go complains about that before it complains about the type behind it.
	return errorsAsRuntimeTarget
}

func implementsErrorType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	if isInterfaceTarget(t) {
		return true
	}

	declared := gotypes.Universe.Lookup("error")
	if declared == nil {
		return false
	}

	iface, ok := declared.Type().Underlying().(*gotypes.Interface)
	if !ok {
		return false
	}

	// errors.As does not take the address for the caller, so a type whose
	// Error method has a pointer receiver is not a type it can fill in.
	return gotypes.Implements(t, iface)
}

func (e *emitter) builtinSpreadsMultiValueCall(call *ast.CallExpr, arg ast.Expr) bool {
	if call.Ellipsis.IsValid() || !e.isMultiValueCall(arg) {
		return false
	}

	name, ok := e.builtinName(call)
	if !ok {
		return false
	}

	switch name {
	case "go2jsAppend", "go2jsBuiltinPrint", "go2jsBuiltinPrintln", "go2jsPrint", "go2jsPrintln", "go2jsMin", "go2jsMax", "go2jsSprintf":
		return true
	case "go2jsComplex", "go2jsSliceCopy", "go2jsMapDelete":
		return e.callResultCount(arg) == 2
	default:
		return false
	}
}

func (e *emitter) spreadsMultiValueCall(call *ast.CallExpr, arg ast.Expr) bool {
	if call.Ellipsis.IsValid() || !e.isMultiValueCall(arg) {
		return false
	}

	signature := e.callSignature(call)
	if signature == nil || signature.Variadic() {
		return false
	}

	params := signature.Params()
	if params.Len() == 0 {
		return false
	}

	results := e.callResultCount(arg)
	if results == 0 {
		return false
	}

	return results == params.Len()
}

// isStringSliceExpr reports a string slice, whose bounds are byte offsets.
func (e *emitter) isStringSliceExpr(x *ast.SliceExpr) bool {
	t := e.analyzedType(x.X)

	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*gotypes.Basic)

	return ok && basic.Info()&gotypes.IsString == gotypes.IsString
}

func (e *emitter) isStringIndexExpr(x *ast.IndexExpr) bool {
	t := e.analyzedType(x.X)
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*gotypes.Basic)

	return ok && basic.Info()&gotypes.IsString == gotypes.IsString
}

// pointeeTypeNameArgument writes the declared type of the value a pointer is
// taken to. errors.As judges its target by the type it points at, and reflect
// has to describe the pointer rather than the value behind it, so the name
// travels with the address itself rather than being read back out of a value
// that may be nil.
func (e *emitter) pointeeTypeNameArgument(expr ast.Expr) string {
	if e.analysis == nil || expr == nil {
		return ""
	}

	info, ok := e.analysis.Types[expr]
	if !ok || info.Type == nil {
		return ""
	}

	name := goTypeName(info.Type)

	if name == "" {
		return ""
	}

	return ", " + e.runtimeTypeNameExpression(info.Type, name)
}

// goOperatorPrecedence is where Go binds an operator, and jsOperatorPrecedence
// is where JavaScript binds the same one. The two do not agree: the bitwise
// operators sit with the arithmetic in Go and below the comparisons in
// JavaScript, while a shift sits with the bitwise in Go and above them in
// JavaScript. An expression that mixes them therefore has to say which way it
// is meant, or it means something else.
var goOperatorPrecedence = map[token.Token]int{
	token.MUL: 5, token.QUO: 5, token.REM: 5,
	token.SHL: 5, token.SHR: 5, token.AND: 5, token.AND_NOT: 5,
	token.ADD: 4, token.SUB: 4, token.OR: 4, token.XOR: 4,
	token.EQL: 3, token.NEQ: 3, token.LSS: 3, token.LEQ: 3, token.GTR: 3, token.GEQ: 3,
	token.LAND: 2,
	token.LOR:  1,
}

var jsOperatorPrecedence = map[token.Token]int{
	token.MUL: 13, token.QUO: 13, token.REM: 13,
	token.ADD: 12, token.SUB: 12,
	token.SHL: 11, token.SHR: 11,
	token.LSS: 10, token.LEQ: 10, token.GTR: 10, token.GEQ: 10,
	token.EQL: 9, token.NEQ: 9,
	token.AND:  8,
	token.XOR:  7,
	token.OR:   6,
	token.LAND: 4,
	token.LOR:  3,
}

// emitBinaryOperand writes one side of a binary expression, in brackets when
// that side has to be held together to mean in JavaScript what it means in Go.
func (e *emitter) emitBinaryOperand(operand ast.Expr, parent token.Token, right bool) error {
	brackets := false

	if binary, ok := operand.(*ast.BinaryExpr); ok {
		childGo := goOperatorPrecedence[binary.Op]
		parentGo := goOperatorPrecedence[parent]
		childJS := jsOperatorPrecedence[binary.Op]
		parentJS := jsOperatorPrecedence[parent]

		// JavaScript that binds the child looser than the parent reads the
		// child's own operands as part of the parent, and Go that binds it
		// looser than JavaScript does reads them the other way around.
		if childJS < parentJS || (childJS == parentJS && childGo < parentGo) {
			brackets = true
		}

		// A child of the parent's own standing on its right is read as the far
		// side of that operator, so a division of a division and a subtraction
		// of a subtraction both have to say which way round they are.
		if right && childGo == parentGo {
			brackets = true
		}
	}

	if brackets {
		e.write("(")
	}

	if err := e.emitExpr(operand); err != nil {
		return err
	}

	if brackets {
		e.write(")")
	}

	return nil
}

// emitDurationComparison answers a question about two spans of time by asking
// about the whole number of nanoseconds each one holds, since that is the value
// Go compares rather than the shape wrapped around it.
func (e *emitter) emitDurationComparison(x *ast.BinaryExpr) (bool, error) {
	switch x.Op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
	default:
		return false, nil
	}

	// a question about two spans of time answers with a yes or a no, so the
	// shape being asked about is the one either side of the question carries
	// rather than the one the answer has
	if !e.isDurationType(x.X) && !e.isDurationType(x.Y) {
		return false, nil
	}

	e.needsRuntime = true
	e.write("go2jsDurationCmp(")

	if err := e.emitExpr(x.X); err != nil {
		return true, err
	}

	e.write(", ")

	if err := e.emitExpr(x.Y); err != nil {
		return true, err
	}

	e.write(")")

	switch x.Op {
	case token.EQL, token.NEQ:
		e.write(" === 0")
	case token.LSS:
		e.write(" < 0")
	case token.LEQ:
		e.write(" <= 0")
	case token.GTR:
		e.write(" > 0")
	case token.GEQ:
		e.write(" >= 0")
	}

	return true, nil
}

// isSmallConstant is whether the compiler worked the value of an expression out
// before the program runs and it is a number a JavaScript operator turns inside
// out correctly, which needs it to be one the thirty-two bits it works in hold.
func (e *emitter) isSmallConstant(expr ast.Expr) bool {
	if e.analysis == nil {
		return false
	}

	info, ok := e.analysis.Types[expr]

	if !ok || info.Value == nil || info.Value.Kind() != constant.Int {
		return false
	}

	value, exact := constant.Int64Val(info.Value)

	return exact && value >= -(1<<31) && value < 1<<31 && !isUnsignedWideIntType(e.analyzedType(expr))
}

// constantLiteral writes the value of a constant as JavaScript.
func constantLiteral(value constant.Value) (string, bool) {
	switch value.Kind() {
	case constant.Bool:
		return strconv.FormatBool(constant.BoolVal(value)), true
	case constant.String:
		return javaScriptStringLiteral(constant.StringVal(value)), true
	case constant.Int:
		if i, exact := constant.Int64Val(value); exact {
			if i > 1<<53 || i < -(1<<53) {
				return strconv.FormatInt(i, 10) + "n", true
			}

			return strconv.FormatInt(i, 10), true
		}

		if u, exact := constant.Uint64Val(value); exact {
			return strconv.FormatUint(u, 10) + "n", true
		}
	case constant.Float:
		number, _ := constant.Float64Val(value)

		return strconv.FormatFloat(number, 'g', -1, 64), true
	}

	return "", false
}

// wholeShiftOperands writes the operands of a shift that a constant spells as a
// complex number, such as the count in x<<(1+0i), as the whole numbers they
// are, since a shift has no complex operand and the type of a constant that
// has not met a variable is left as it was written.
func (e *emitter) wholeShiftOperands(shift *ast.BinaryExpr) {
	if e.analysis == nil {
		return
	}

	for _, operand := range []ast.Expr{shift.X, shift.Y} {
		info, ok := e.analysis.Types[operand]
		if !ok || info.Value == nil {
			continue
		}

		whole := constant.ToInt(info.Value)
		if whole.Kind() != constant.Int || (info.Value.Kind() != constant.Complex && operand != shift.Y) {
			continue
		}

		text := whole.ExactString()

		// A count past every width a number has shifts all of it away, whatever
		// it is, and a count as large as the biggest unsigned number would ask
		// the runtime for a number of that many bits.
		if operand == shift.Y && constant.Compare(whole, token.GTR, constant.MakeInt64(1024)) {
			text = "1024"
		} else if info.Value.Kind() != constant.Complex {
			continue
		}

		if e.exprOverride == nil {
			e.exprOverride = map[ast.Expr]string{}
		}

		e.exprOverride[operand] = text
	}
}

func (e *emitter) tableMethodReceiver(x *ast.SelectorExpr, method *gotypes.Func) (string, bool) {
	t := e.analyzedType(x.X)
	if t == nil {
		return "", false
	}

	if ptr, ok := gotypes.Unalias(t).(*gotypes.Pointer); ok {
		t = ptr.Elem()
	}

	named, ok := gotypes.Unalias(t).(*gotypes.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Parent() != named.Obj().Pkg().Scope() || named.TypeParams().Len() != 0 || !e.declaresInSource(method) {
		return "", false
	}

	switch named.Underlying().(type) {
	case *gotypes.Slice, *gotypes.Map:
		return named.Obj().Name(), true
	}

	return "", false
}

func (e *emitter) isUniverseName(ident *ast.Ident) bool {
	if e.analysis == nil {
		return true
	}

	object := e.analysis.Uses[ident]

	return object == nil || object.Parent() == gotypes.Universe
}

// stubPackageName is the name the shim of a package given by a stub is known by
// when the program imports it under another name (import m "npm/matter-js"): the
// shim is an object named after the package, not after what the program calls it.
func (e *emitter) stubPackageName(ident *ast.Ident) string {
	if e.analysis == nil {
		return ""
	}

	pkg, ok := e.analysis.Uses[ident].(*gotypes.PkgName)

	if !ok || pkg.Imported() == nil || !go2jstypes.IsVirtualPackage(pkg.Imported().Path()) || pkg.Imported().Name() == ident.Name {
		return ""
	}

	return pkg.Imported().Name()
}

// is this identifier a use of a function the package declares at its top level?
func (e *emitter) namesPackageLevelFunc(ident *ast.Ident) bool {
	if e.analysis == nil || len(e.scopes) == 0 {
		return false
	}

	function, ok := e.analysis.Uses[ident].(*gotypes.Func)

	if !ok || function.Pkg() == nil || function.Pkg() != e.analysis.Package {
		return false
	}

	// methods have a receiver and live on their type, only plain functions
	signature, ok := function.Type().(*gotypes.Signature)

	return ok && signature.Recv() == nil && function.Parent() == function.Pkg().Scope()
}

// pointerCoreType finds the pointer behind a pointer type, a named pointer type
// or a type parameter whose only choice is a pointer.
func pointerCoreType(t gotypes.Type) (*gotypes.Pointer, bool) {
	t = gotypes.Unalias(t)
	if param, ok := t.(*gotypes.TypeParam); ok {
		set := param.Underlying().(*gotypes.Interface)
		var found *gotypes.Pointer
		for i := 0; i < set.NumEmbeddeds(); i++ {
			term := set.EmbeddedType(i)
			if union, ok := term.(*gotypes.Union); ok {
				if union.Len() != 1 {
					return nil, false
				}
				term = union.Term(0).Type()
			}
			inner, ok := term.Underlying().(*gotypes.Pointer)
			if !ok {
				return nil, false
			}
			found = inner
		}
		return found, found != nil
	}
	pointer, ok := t.Underlying().(*gotypes.Pointer)
	return pointer, ok
}

func genericComplexOp(op token.Token) (string, bool) {
	switch op {
	case token.ADD, token.SUB, token.MUL, token.QUO, token.EQL, token.NEQ:
		return op.String(), true
	}
	return "", false
}

// typeParamMayBeComplex tells whether t is a type parameter whose type set
// has a complex number in it.
func typeParamMayBeComplex(t gotypes.Type) bool {
	param, ok := gotypes.Unalias(t).(*gotypes.TypeParam)
	if !ok {
		return false
	}
	return interfaceHasComplex(param.Constraint().Underlying(), 0)
}

func interfaceHasComplex(t gotypes.Type, depth int) bool {
	iface, ok := t.(*gotypes.Interface)
	if !ok || depth > 8 {
		return false
	}
	for i := 0; i < iface.NumEmbeddeds(); i++ {
		embedded := iface.EmbeddedType(i)
		if union, ok := embedded.(*gotypes.Union); ok {
			for j := 0; j < union.Len(); j++ {
				term := union.Term(j).Type()
				if isComplexType(term) || interfaceHasComplex(term.Underlying(), depth+1) {
					return true
				}
			}
			continue
		}
		if isComplexType(embedded) || interfaceHasComplex(embedded.Underlying(), depth+1) {
			return true
		}
	}
	return false
}

// typeParamCoreStruct is the struct a type parameter is limited to, if there is one.
func typeParamCoreStruct(param *gotypes.TypeParam) *gotypes.Struct {
	set, ok := param.Constraint().Underlying().(*gotypes.Interface)
	if !ok {
		return nil
	}

	for i := 0; i < set.NumEmbeddeds(); i++ {
		term := set.EmbeddedType(i)
		if union, isUnion := term.(*gotypes.Union); isUnion {
			if union.Len() != 1 {
				continue
			}
			term = union.Term(0).Type()
		}
		if structType, isStruct := term.Underlying().(*gotypes.Struct); isStruct {
			return structType
		}
	}

	return nil
}

// captureFieldPointerParts writes the owner of a field and the field read off
// it as text. The member comes back written against go2jsOwner, so the owner
// can be worked out once and held, when the selector is plain enough to tell.
func (e *emitter) captureFieldPointerParts(selector *ast.SelectorExpr) (owner, member string, ok bool, err error) {
	saved := e.buf

	e.buf = bytes.Buffer{}
	err = e.emitExpr(selector.X)
	owner = e.buf.String()

	e.buf = bytes.Buffer{}
	if err == nil {
		err = e.emitExpr(selector)
	}
	whole := e.buf.String()

	e.buf = saved

	if err != nil {
		return "", "", false, err
	}

	// a call or a closure in the owner must not run twice, and an owner that
	// is not a prefix of the whole selector cannot be swapped for the name
	if owner == "" || !strings.HasPrefix(whole, owner) || strings.Contains(owner, "yield") || strings.Contains(owner, "=>") {
		return "", "", false, nil
	}

	return owner, "go2jsOwner" + strings.TrimPrefix(whole, owner), true, nil
}

func isStringBasic(t gotypes.Type) bool {
	basic, ok := t.Underlying().(*gotypes.Basic)
	return ok && basic.Info()&gotypes.IsString != 0
}

// typeSetHas tells whether any term in a constraint's type set satisfies match.
func typeSetHas(t gotypes.Type, match func(gotypes.Type) bool, depth int) bool {
	iface, ok := t.(*gotypes.Interface)
	if !ok || depth > 8 {
		return false
	}

	for i := 0; i < iface.NumEmbeddeds(); i++ {
		embedded := iface.EmbeddedType(i)
		if union, isUnion := embedded.(*gotypes.Union); isUnion {
			for j := 0; j < union.Len(); j++ {
				term := union.Term(j).Type()
				if match(term) || typeSetHas(term.Underlying(), match, depth+1) {
					return true
				}
			}
			continue
		}
		if match(embedded) || typeSetHas(embedded.Underlying(), match, depth+1) {
			return true
		}
	}

	return false
}
