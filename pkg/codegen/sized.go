package codegen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// runtimeKind names a sized kind's constant in runtime/meowrt.
func runtimeKind(k types.NumKind) string {
	return "meow.K" + strings.ToUpper(k.String()[:1]) + k.String()[1:]
}

// boxSized wraps a native value of a sized type in its meow.Value.
func boxSized(nt types.NumType, native string) string {
	return fmt.Sprintf("meow.NewSized(%s, %s(%s))", runtimeKind(nt.Kind), nt.Kind.GoType(), native)
}

// sizedOf answers the sized type of an expression, if it has one.
func (g *Generator) sizedOf(e ast.Expr) (types.NumType, bool) {
	t := g.getExprType(e)
	if t == nil {
		return types.NumType{}, false
	}
	nt, ok := types.Unwrap(t).(types.NumType)
	return nt, ok
}

// sizedConstText writes a numeric literal the checker gave a sized type, as
// Go source: the digits as written, negated when the literal is. Written with
// its sign inside the conversion, `int8(-128)` is a constant Go accepts where
// `-(int8(128))` would overflow.
func sizedConstText(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.IntLit:
		return e.Token.Literal, true
	case *ast.FloatLit:
		return strconv.FormatFloat(e.Value, 'g', -1, 64), true
	case *ast.UnaryExpr:
		if e.Op != token.MINUS {
			return "", false
		}
		if inner, ok := sizedConstText(e.Right); ok {
			return "-" + inner, true
		}
	}
	return "", false
}

// genSizedConst generates a sized constant natively, or reports that the
// expression is not one.
func (g *Generator) genSizedConst(e ast.Expr) (string, bool) {
	nt, ok := g.sizedOf(e)
	if !ok {
		return "", false
	}
	text, ok := sizedConstText(e)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("%s(%s)", nt.Kind.GoType(), text), true
}

// genBoxedSizedConst generates a sized constant as a meow.Value.
func (g *Generator) genBoxedSizedConst(e ast.Expr) (string, bool) {
	nt, ok := g.sizedOf(e)
	if !ok {
		return "", false
	}
	native, ok := g.genSizedConst(e)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("meow.NewSized(%s, %s)", runtimeKind(nt.Kind), native), true
}

// conversion answers the type a call converts to, when it is a conversion.
func (g *Generator) conversion(e *ast.CallExpr) (types.Type, bool) {
	if g.typeInfo == nil {
		return nil, false
	}
	t, ok := g.typeInfo.Conversions[e]
	return t, ok
}

// genTypedConversion generates a conversion as a native Go value. A native
// numeric argument is converted by Go itself — which keeps an integer's low
// bits, as the language says — and a float headed for an integer goes through
// int64 first, so that the truncation is Go's defined one. Anything else is
// converted by the runtime and unboxed.
func (g *Generator) genTypedConversion(e *ast.CallExpr, target types.Type) string {
	if len(e.Args) == 1 {
		// A float headed for int goes through the runtime, which refuses NaN,
		// an infinity and a float past int64's range, as to_int always has.
		if at, ok := g.operandKind(e.Args[0]); ok && types.IsNumeric(at) && !floatToPlainInt(at, target) {
			arg := g.genTypedExpr(e.Args[0])
			goType := goTypeString(target)
			if isFloatType(at) && !isFloatType(target) {
				// Through the widest integer of the target's signedness, as
				// the runtime's own conversion goes: through int64 a float
				// past MaxInt64 would overflow before it reached a uint64.
				wide := "int64"
				if nt, ok := types.Unwrap(target).(types.NumType); ok && !nt.Kind.Signed() {
					wide = "uint64"
				}
				arg = fmt.Sprintf("%s(%s)", wide, arg)
			}
			return fmt.Sprintf("%s(%s)", goType, arg)
		}
	}
	return unboxToNative(g.genBoxedConversion(e, target), target)
}

// genBoxedConversion generates a conversion as a meow.Value.
func (g *Generator) genBoxedConversion(e *ast.CallExpr, target types.Type) string {
	arg := "meow.NewNil()"
	if len(e.Args) == 1 {
		arg = g.genExpr(e.Args[0])
	}
	switch t := types.Unwrap(target).(type) {
	case types.NumType:
		return fmt.Sprintf("meow.Convert(%s, %s)", arg, runtimeKind(t.Kind))
	case types.FloatType:
		return fmt.Sprintf("meow.ConvertFloat(%s)", arg)
	default:
		return fmt.Sprintf("meow.ConvertInt(%s)", arg)
	}
}

// floatToPlainInt reports a conversion of a float to int.
func floatToPlainInt(from, to types.Type) bool {
	_, toInt := types.Unwrap(to).(types.IntType)
	return toInt && isFloatType(from)
}

func isFloatType(t types.Type) bool {
	switch t := types.Unwrap(t).(type) {
	case types.FloatType:
		return true
	case types.NumType:
		return t.Kind.IsFloat()
	}
	return false
}
