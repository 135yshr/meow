package interpreter

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/types"
	"github.com/135yshr/meow/runtime/meowrt"
)

// sizedConst answers a numeric literal the checker gave a sized type, as a
// value of that type. A meow program has none, and is not asked about.
func (interp *Interpreter) sizedConst(lit ast.Expr) (meowrt.Value, bool) {
	if interp.typeInfo == nil || !interp.typeInfo.Sized {
		return nil, false
	}
	nt, ok := types.Unwrap(interp.typeInfo.ExprTypes[lit]).(types.NumType)
	if !ok {
		return nil, false
	}
	k := meowrt.NumKind(nt.Kind)
	switch lit := lit.(type) {
	case *ast.IntLit:
		if lit.Big {
			return meowrt.NewSized(k, uint64(lit.Value)), true
		}
		return meowrt.NewSized(k, lit.Value), true
	case *ast.FloatLit:
		return meowrt.NewSized(k, lit.Value), true
	}
	return nil, false
}

// conversion answers the type a call converts to, when it is a conversion.
func (interp *Interpreter) conversion(e *ast.CallExpr) (types.Type, bool) {
	if interp.typeInfo == nil || !interp.typeInfo.Sized {
		return nil, false
	}
	t, ok := interp.typeInfo.Conversions[e]
	return t, ok
}

// evalConversion converts a number to another numeric type, as the compiled
// program's Go conversion does.
func (interp *Interpreter) evalConversion(e *ast.CallExpr, target types.Type, env *Environment) meowrt.Value {
	if len(e.Args) != 1 {
		return meowrt.NewFurball("Hiss! a conversion takes one argument, nya~")
	}
	return convertTo(interp.evalExpr(e.Args[0], env), target)
}

// convertTo converts a value to a conversion's target type.
func convertTo(v meowrt.Value, target types.Type) meowrt.Value {
	switch t := types.Unwrap(target).(type) {
	case types.NumType:
		return meowrt.Convert(v, meowrt.NumKind(t.Kind))
	case types.FloatType:
		return meowrt.ConvertFloat(v)
	}
	return meowrt.ConvertInt(v)
}

// sizedParam holds an argument to the sized type its parameter declares, as
// the compiled program does when it reads the argument as that Go type.
func (interp *Interpreter) sizedParam(fn *ast.FuncStmt, i int, arg meowrt.Value) meowrt.Value {
	if interp.typeInfo == nil || !interp.typeInfo.Sized || !interp.topLevelFuncs[fn] {
		return arg
	}
	ft, ok := interp.typeInfo.FuncTypes[fn.Name]
	if !ok || i >= len(ft.Params) {
		return arg
	}
	nt, ok := types.Unwrap(ft.Params[i]).(types.NumType)
	if !ok {
		return arg
	}
	return coerceSized(arg, nt)
}

// coerceSized reads a value as a sized type: a number is converted to it, as
// meow.AsSized does in the compiled program, and anything else is a Furball.
func coerceSized(v meowrt.Value, nt types.NumType) meowrt.Value {
	k := meowrt.NumKind(nt.Kind)
	switch v := v.(type) {
	case *meowrt.Furball:
		return v
	case *meowrt.Sized:
		if v.Kind == k {
			return v
		}
		return meowrt.Convert(v, k)
	case *meowrt.Int, *meowrt.Float, *meowrt.Byte:
		return meowrt.Convert(v, k)
	}
	return meowrt.NewFurball("Hiss! expected %s but got %s, nya~", nt, v.Type())
}
