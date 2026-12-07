package meowrt

// Add performs addition on same-type operands only.
// int+int→int, float+float→float, string+string→string.
func Add(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return carry(NewInt(AddInt(a.Val, b.Val)), a, b)
		}
	case *UInt:
		if b, ok := b.(*UInt); ok {
			return carry(NewUInt(AddUInt(a.Val, b.Val)), a, b)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return carry(NewFloat(a.Val+b.Val), a, b)
		}
	case *String:
		if b, ok := b.(*String); ok {
			return carry(NewString(a.Val+b.Val), a, b)
		}
	}
	return Defect("Hiss! Cannot add %s and %s, nya~", a.Type(), b.Type())
}

// Sub performs subtraction on same-type operands only.
// int-int→int, float-float→float.
func Sub(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return carry(NewInt(SubInt(a.Val, b.Val)), a, b)
		}
	case *UInt:
		if b, ok := b.(*UInt); ok {
			return carry(NewUInt(SubUInt(a.Val, b.Val)), a, b)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return carry(NewFloat(a.Val-b.Val), a, b)
		}
	}
	return Defect("Hiss! Cannot subtract %s and %s, nya~", a.Type(), b.Type())
}

// Mul performs multiplication on same-type operands only.
// int*int→int, float*float→float.
func Mul(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return carry(NewInt(MulInt(a.Val, b.Val)), a, b)
		}
	case *UInt:
		if b, ok := b.(*UInt); ok {
			return carry(NewUInt(MulUInt(a.Val, b.Val)), a, b)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return carry(NewFloat(a.Val*b.Val), a, b)
		}
	}
	return Defect("Hiss! Cannot multiply %s and %s, nya~", a.Type(), b.Type())
}

// Div performs division on same-type operands only.
// int/int→int, float/float→float.
func Div(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return carry(NewInt(DivInt(a.Val, b.Val)), a, b)
		}
	case *UInt:
		if b, ok := b.(*UInt); ok {
			return carry(NewUInt(DivUInt(a.Val, b.Val)), a, b)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			if b.Val == 0 {
				return Defect("Hiss! Division by zero, nya~")
			}
			return carry(NewFloat(a.Val/b.Val), a, b)
		}
	}
	return Defect("Hiss! Cannot divide %s and %s, nya~", a.Type(), b.Type())
}

// Mod performs modulo on integers only.
func Mod(a, b Value) Value {
	if ai, aok := a.(*Int); aok {
		if bi, bok := b.(*Int); bok {
			return carry(NewInt(ModInt(ai.Val, bi.Val)), ai, bi)
		}
	}
	if au, aok := a.(*UInt); aok {
		if bu, bok := b.(*UInt); bok {
			return carry(NewUInt(ModUInt(au.Val, bu.Val)), au, bu)
		}
	}
	return Defect("Hiss! Cannot modulo %s and %s, nya~", a.Type(), b.Type())
}

// Negate negates a value.
func Negate(v Value) Value {
	switch v := v.(type) {
	case *Int:
		return carry(NewInt(NegInt(v.Val)), v, v)
	case *Float:
		return carry(NewFloat(-v.Val), v, v)
	case *UInt:
		return Defect("Hiss! Cannot negate %s, an unsigned integer has no negative, nya~", v.Type())
	default:
		return Defect("Hiss! Cannot negate %s, nya~", v.Type())
	}
}

// Not performs logical NOT. Only a bool can be negated.
func Not(v Value) Value {
	return NewBool(!Cond(v))
}

// Equal checks equality between same-type operands. The unit value is equal
// only to itself, and comparing it to a value of another type answers false
// rather than failing: a value that came from Go or from JSON may be () where
// the program expected something else.
func Equal(a, b Value) Value {
	_, aNil := a.(*UnitValue)
	_, bNil := b.(*UnitValue)
	if aNil || bNil {
		return NewBool(aNil && bNil)
	}
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return NewBool(a.Val == b.Val)
		}
	case *UInt:
		if b, ok := b.(*UInt); ok {
			return NewBool(a.Val == b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewBool(a.Val == b.Val)
		}
	case *String:
		if b, ok := b.(*String); ok {
			return NewBool(a.Val == b.Val)
		}
	case *Bool:
		if b, ok := b.(*Bool); ok {
			return NewBool(a.Val == b.Val)
		}
	case *List:
		if b, ok := b.(*List); ok {
			return NewBool(listEqual(a, b))
		}
	case *Tuple:
		if b, ok := b.(*Tuple); ok {
			return NewBool(tupleEqual(a, b))
		}
	case *Furball:
		// Only a handled Furball reaches here: it is an ordinary value.
		if b, ok := b.(*Furball); ok {
			return NewBool(a.Msg() == b.Msg())
		}
	case *Kitty:
		if b, ok := b.(*Kitty); ok {
			return NewBool(kittyEqual(a, b))
		}
	}
	return Defect("Hiss! Cannot compare %s and %s, nya~", a.Type(), b.Type())
}

func listEqual(a, b *List) bool {
	if len(a.Items) != len(b.Items) {
		return false
	}
	for i := range a.Items {
		r := Equal(a.Items[i], b.Items[i])
		if !r.(*Bool).Val {
			return false
		}
	}
	return true
}

func kittyEqual(a, b *Kitty) bool {
	if a.TypeName != b.TypeName {
		// Two variants of one sum kitty are simply unequal: telling them apart
		// is the question being asked.
		if a.Sum != "" && a.Sum == b.Sum {
			return false
		}
		// Two different collars are simply unequal; two different kitties (or a
		// kitty and a collar) are not comparable at all.
		if a.isCollar() && b.isCollar() {
			return false
		}
		Defect("Hiss! Cannot compare %s and %s, nya~", a.TypeName, b.TypeName)
		return false
	}
	if len(a.FieldNames) != len(b.FieldNames) {
		return false
	}
	for _, name := range a.FieldNames {
		r := Equal(a.Fields[name], b.Fields[name])
		if !r.(*Bool).Val {
			return false
		}
	}
	return true
}

// NotEqual checks inequality between same-type operands only.
func NotEqual(a, b Value) Value {
	r := Equal(a, b)
	if f, ok := r.(*Furball); ok {
		return f
	}
	return NewBool(!r.(*Bool).Val)
}

// LessThan performs less-than comparison on same-type operands only.
func LessThan(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return NewBool(a.Val < b.Val)
		}
	case *UInt:
		if b, ok := b.(*UInt); ok {
			return NewBool(a.Val < b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewBool(a.Val < b.Val)
		}
	}
	return Defect("Hiss! Cannot compare %s and %s, nya~", a.Type(), b.Type())
}

// GreaterThan performs greater-than comparison on same-type operands only.
func GreaterThan(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return NewBool(a.Val > b.Val)
		}
	case *UInt:
		if b, ok := b.(*UInt); ok {
			return NewBool(a.Val > b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewBool(a.Val > b.Val)
		}
	}
	return Defect("Hiss! Cannot compare %s and %s, nya~", a.Type(), b.Type())
}

// LessEqual performs less-than-or-equal comparison on same-type operands only.
func LessEqual(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return NewBool(a.Val <= b.Val)
		}
	case *UInt:
		if b, ok := b.(*UInt); ok {
			return NewBool(a.Val <= b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewBool(a.Val <= b.Val)
		}
	}
	return Defect("Hiss! Cannot compare %s and %s, nya~", a.Type(), b.Type())
}

// GreaterEqual performs greater-than-or-equal comparison on same-type operands only.
func GreaterEqual(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return NewBool(a.Val >= b.Val)
		}
	case *UInt:
		if b, ok := b.(*UInt); ok {
			return NewBool(a.Val >= b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewBool(a.Val >= b.Val)
		}
	}
	return Defect("Hiss! Cannot compare %s and %s, nya~", a.Type(), b.Type())
}

// And performs logical AND (short-circuit). Both operands are bools, and the
// answer is one.
func And(a, b Value) Value {
	if !Cond(a) {
		return NewBool(false)
	}
	return NewBool(Cond(b))
}

// Or performs logical OR (short-circuit). Both operands are bools, and the
// answer is one.
func Or(a, b Value) Value {
	if Cond(a) {
		return NewBool(true)
	}
	return NewBool(Cond(b))
}

// Cond reads a condition: the test of an if, a guard, an operand of `&&`, `||`
// or `!`. There is no truthiness, so only a bool is one; anything else is a
// defect, which is how a value of a type the checker could not see gets
// refused where a bool was needed.
func Cond(v Value) bool {
	if b, ok := v.(*Bool); ok {
		return b.Val
	}
	if f, ok := v.(*Furball); ok {
		f.IsTruthy() // a failure has its own report
	}
	Defect("Hiss! condition must be bool, got %s, nya~", v.Type())
	return false
}
