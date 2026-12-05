package checker

import (
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

// untypedConst answers the integer literal an expression is, with its sign:
// `300` or `-1`. Only a literal written directly — perhaps negated — is a
// constant that can take the type of where it is used.
func untypedConst(e ast.Expr) (lit *ast.IntLit, negative, ok bool) {
	switch e := e.(type) {
	case *ast.IntLit:
		return e, false, true
	case *ast.UnaryExpr:
		if lit, ok := e.Right.(*ast.IntLit); ok && e.Op == token.MINUS {
			return lit, true, true
		}
	}
	return nil, false, false
}

// untypedFloat reports whether an expression is a float literal, perhaps
// negated.
func untypedFloat(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.FloatLit:
		return true
	case *ast.UnaryExpr:
		_, ok := e.Right.(*ast.FloatLit)
		return ok && e.Op == token.MINUS
	}
	return false
}

// adaptConst gives a constant the sized numeric type it is used as, as Go
// gives an untyped constant the type of its context: in `let b uint8 = 200`
// the 200 is a uint8. A constant that does not fit the type is an error. An
// expression that is not a constant, or a context that is not a sized
// number, is left as it is.
func (c *Checker) adaptConst(e ast.Expr, have, want types.Type) types.Type {
	if want == nil || have == nil {
		return have
	}
	nt, ok := types.Unwrap(want).(types.NumType)
	if !ok {
		return have
	}
	if lit, negative, ok := untypedConst(e); ok {
		if _, isInt := have.(types.IntType); !isInt {
			return have
		}
		if !c.fits(lit, negative, nt.Kind) {
			c.addError(lit.Token.Pos, "%s overflows %s", constText(lit, negative), nt)
		}
		delete(c.bigLits, lit)
		c.retype(e, want)
		return want
	}
	if nt.Kind.IsFloat() && untypedFloat(e) {
		if _, isFloat := have.(types.FloatType); isFloat {
			c.retype(e, want)
			return want
		}
	}
	return have
}

// fits reports whether a literal, with its sign, fits a kind.
func (c *Checker) fits(lit *ast.IntLit, negative bool, k types.NumKind) bool {
	magnitude := uint64(lit.Value)
	if !lit.Big && lit.Value < 0 {
		magnitude = uint64(-lit.Value)
	}
	return k.Fits(magnitude, negative)
}

func constText(lit *ast.IntLit, negative bool) string {
	if negative {
		return "-" + lit.Token.Literal
	}
	return lit.Token.Literal
}

// retype records a constant, and the literal inside a negation, as the type
// it was given.
func (c *Checker) retype(e ast.Expr, t types.Type) {
	c.info.Sized = true
	c.info.ExprTypes[e] = t
	if u, ok := e.(*ast.UnaryExpr); ok {
		c.info.ExprTypes[u.Right] = t
	}
}

// mismatchedNumbers reports two numeric types that may not meet in one
// operation because at least one of them is sized and they differ. int and
// float keep meow's own rules.
func mismatchedNumbers(a, b types.Type) bool {
	_, aSized := a.(types.NumType)
	_, bSized := b.(types.NumType)
	if !aSized && !bSized {
		return false
	}
	if types.IsAny(a) || types.IsAny(b) {
		return false
	}
	return types.IsNumeric(a) && types.IsNumeric(b) && !a.Equals(b)
}

// reportBigLiterals reports the literals too large for int that nothing gave
// a type wide enough to hold them.
func (c *Checker) reportBigLiterals() {
	for lit := range c.bigLits {
		c.addError(lit.Token.Pos, "%s overflows int", lit.Token.Literal)
	}
}

// conversionTarget answers the numeric type a call converts to: a call of a
// predeclared numeric type's name, `uint8(x)`, in a dialect that has them and
// where nothing the program declared has taken the name.
func (c *Checker) conversionTarget(ident *ast.Ident) (types.Type, bool) {
	if c.dialect == nil {
		return nil, false
	}
	t, ok := types.NumericByName(ident.Name)
	if !ok || c.bound(ident.Name) || c.topLevelNames[ident.Name] {
		return nil, false
	}
	// A type or constructor the program declared under the name is that, not
	// the predeclared numeric type.
	if _, ok := c.info.FuncTypes[ident.Name]; ok {
		return nil, false
	}
	if _, ok := c.info.KittyTypes[ident.Name]; ok {
		return nil, false
	}
	if _, ok := c.info.CollarTypes[ident.Name]; ok {
		return nil, false
	}
	if _, ok := c.info.AliasTypes[ident.Name]; ok {
		return nil, false
	}
	if _, ok := c.info.ImportNames[ident.Name]; ok {
		return nil, false
	}
	return t, true
}

// inferConversion checks a conversion: one number or string argument. A
// string is read as a number of the target type, and text that is not one is
// a Furball at run time. A literal that does not fit an integer target is an
// error, as converting a constant is in Go; a value known only at run time
// keeps its low bits.
func (c *Checker) inferConversion(e *ast.CallExpr, ident *ast.Ident, target types.Type) types.Type {
	c.info.Sized = true
	c.info.Conversions[e] = target
	// A piped call, `"42" |> int()`, takes the piped value as its argument.
	args := c.callArgs(e)
	if len(args) != 1 {
		c.addError(e.Token.Pos, "conversion to %s takes one argument, got %d", ident.Name, len(args))
		return target
	}
	arg := args[0]
	argType := types.Unwrap(c.info.ExprTypes[arg])
	if nt, ok := target.(types.NumType); ok && !nt.Kind.IsFloat() {
		if lit, negative, ok := untypedConst(arg); ok {
			if !c.fits(lit, negative, nt.Kind) {
				c.addError(lit.Token.Pos, "%s overflows %s", constText(lit, negative), nt)
			}
			delete(c.bigLits, lit)
		}
	}
	if _, isString := argType.(types.StringType); isString {
		// Text may not be a number: reading it gives a result.
		c.callees[e] = ident.Name
		return types.ResultType{Value: target}
	}
	// int takes a bool as to_int does, 1 or 0, so that int called and int
	// passed as a function value take the same inputs.
	if _, isBool := argType.(types.BoolType); isBool && types.Unwrap(target).Equals(types.IntType{}) {
		return target
	}
	if argType != nil && !types.IsAny(argType) && !types.IsNumeric(argType) {
		c.addError(e.Token.Pos, "Cannot convert %s to %s%s", argType, ident.Name, c.argHint(argType))
	}
	if argType == nil || types.IsAny(argType) {
		// Text may be what arrives, and then the conversion gives a result;
		// nothing is promised of a value nothing is known about.
		return types.AnyType{}
	}
	return target
}
