package meowrt

// Add performs addition on same-type operands only.
// int+int→int, float+float→float, string+string→string.
func Add(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return NewInt(a.Val + b.Val)
		}
	case *Byte:
		if b, ok := b.(*Byte); ok {
			return NewByte(a.Val + b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewFloat(a.Val + b.Val)
		}
	case *String:
		if b, ok := b.(*String); ok {
			return NewString(a.Val + b.Val)
		}
	}
	if r, ok := sizedBinary("+", a, b); ok {
		return r
	}
	return Defect("Hiss! Cannot add %s and %s, nya~", a.Type(), b.Type())
}

// Sub performs subtraction on same-type operands only.
// int-int→int, float-float→float.
func Sub(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return NewInt(a.Val - b.Val)
		}
	case *Byte:
		if b, ok := b.(*Byte); ok {
			return NewByte(a.Val - b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewFloat(a.Val - b.Val)
		}
	}
	if r, ok := sizedBinary("-", a, b); ok {
		return r
	}
	return Defect("Hiss! Cannot subtract %s and %s, nya~", a.Type(), b.Type())
}

// Mul performs multiplication on same-type operands only.
// int*int→int, float*float→float.
func Mul(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return NewInt(a.Val * b.Val)
		}
	case *Byte:
		if b, ok := b.(*Byte); ok {
			return NewByte(a.Val * b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewFloat(a.Val * b.Val)
		}
	}
	if r, ok := sizedBinary("*", a, b); ok {
		return r
	}
	return Defect("Hiss! Cannot multiply %s and %s, nya~", a.Type(), b.Type())
}

// Div performs division on same-type operands only.
// int/int→int, float/float→float.
func Div(a, b Value) Value {
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			if b.Val == 0 {
				return Defect("Hiss! Division by zero, nya~")
			}
			return NewInt(a.Val / b.Val)
		}
	case *Byte:
		if b, ok := b.(*Byte); ok {
			if b.Val == 0 {
				return Defect("Hiss! Division by zero, nya~")
			}
			return NewByte(a.Val / b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			if b.Val == 0 {
				return Defect("Hiss! Division by zero, nya~")
			}
			return NewFloat(a.Val / b.Val)
		}
	}
	if r, ok := sizedBinary("/", a, b); ok {
		return r
	}
	return Defect("Hiss! Cannot divide %s and %s, nya~", a.Type(), b.Type())
}

// Mod performs modulo on integers only.
func Mod(a, b Value) Value {
	if ai, aok := a.(*Int); aok {
		if bi, bok := b.(*Int); bok {
			if bi.Val == 0 {
				return Defect("Hiss! Division by zero, nya~")
			}
			return NewInt(ai.Val % bi.Val)
		}
	}
	if ab, aok := a.(*Byte); aok {
		if bb, bok := b.(*Byte); bok {
			if bb.Val == 0 {
				return Defect("Hiss! Division by zero, nya~")
			}
			return NewByte(ab.Val % bb.Val)
		}
	}
	if r, ok := sizedBinary("%", a, b); ok {
		return r
	}
	return Defect("Hiss! Cannot modulo %s and %s, nya~", a.Type(), b.Type())
}

// Negate negates a value.
func Negate(v Value) Value {
	switch v := v.(type) {
	case *Int:
		return NewInt(-v.Val)
	case *Float:
		return NewFloat(-v.Val)
	case *Sized:
		return negateSized(v)
	default:
		return Defect("Hiss! Cannot negate %s, nya~", v.Type())
	}
}

// Not performs logical NOT.
func Not(v Value) Value {
	return NewBool(!v.IsTruthy())
}

// Equal checks equality between same-type operands, plus catnap against
// anything. Comparing a value to catnap is how a program asks "is this
// missing?" — an unset environment variable, an absent map key — so it has to
// answer rather than fail. catnap is equal only to catnap.
func Equal(a, b Value) Value {
	_, aNil := a.(*NilValue)
	_, bNil := b.(*NilValue)
	if aNil || bNil {
		return NewBool(aNil && bNil)
	}
	switch a := a.(type) {
	case *Int:
		if b, ok := b.(*Int); ok {
			return NewBool(a.Val == b.Val)
		}
	case *Byte:
		if b, ok := b.(*Byte); ok {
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
			eq, err := listEqual(a, b)
			if err != nil {
				return err
			}
			return NewBool(eq)
		}
	case *Furball:
		// Only a handled Furball reaches here: it is an ordinary value.
		if b, ok := b.(*Furball); ok {
			return NewBool(a.Msg() == b.Msg())
		}
	case *Kitty:
		if b, ok := b.(*Kitty); ok {
			eq, err := kittyEqual(a, b)
			if err != nil {
				return err
			}
			return NewBool(eq)
		}
	}
	if r, ok := sizedBinary("==", a, b); ok {
		return r
	}
	return Defect("Hiss! Cannot compare %s and %s, nya~", a.Type(), b.Type())
}

func listEqual(a, b *List) (bool, *Furball) {
	if len(a.Items) != len(b.Items) {
		return false, nil
	}
	for i := range a.Items {
		r := Equal(a.Items[i], b.Items[i])
		if f, ok := r.(*Furball); ok {
			return false, f
		}
		if !r.(*Bool).Val {
			return false, nil
		}
	}
	return true, nil
}

func kittyEqual(a, b *Kitty) (bool, *Furball) {
	if a.TypeName != b.TypeName {
		// Two variants of one sum kitty are simply unequal: telling them apart
		// is the question being asked.
		if a.Sum != "" && a.Sum == b.Sum {
			return false, nil
		}
		// Two different collars are simply unequal; two different kitties (or a
		// kitty and a collar) are not comparable at all.
		if a.isCollar() && b.isCollar() {
			return false, nil
		}
		return false, defectF("Hiss! Cannot compare %s and %s, nya~", a.TypeName, b.TypeName)
	}
	if len(a.FieldNames) != len(b.FieldNames) {
		return false, nil
	}
	for _, name := range a.FieldNames {
		r := Equal(a.Fields[name], b.Fields[name])
		if f, ok := r.(*Furball); ok {
			return false, f
		}
		if !r.(*Bool).Val {
			return false, nil
		}
	}
	return true, nil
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
	case *Byte:
		if b, ok := b.(*Byte); ok {
			return NewBool(a.Val < b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewBool(a.Val < b.Val)
		}
	}
	if r, ok := sizedBinary("<", a, b); ok {
		return r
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
	case *Byte:
		if b, ok := b.(*Byte); ok {
			return NewBool(a.Val > b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewBool(a.Val > b.Val)
		}
	}
	if r, ok := sizedBinary(">", a, b); ok {
		return r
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
	case *Byte:
		if b, ok := b.(*Byte); ok {
			return NewBool(a.Val <= b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewBool(a.Val <= b.Val)
		}
	}
	if r, ok := sizedBinary("<=", a, b); ok {
		return r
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
	case *Byte:
		if b, ok := b.(*Byte); ok {
			return NewBool(a.Val >= b.Val)
		}
	case *Float:
		if b, ok := b.(*Float); ok {
			return NewBool(a.Val >= b.Val)
		}
	}
	if r, ok := sizedBinary(">=", a, b); ok {
		return r
	}
	return Defect("Hiss! Cannot compare %s and %s, nya~", a.Type(), b.Type())
}

// And performs logical AND (short-circuit).
func And(a, b Value) Value {
	if !a.IsTruthy() {
		return a
	}
	return b
}

// Or performs logical OR (short-circuit).
func Or(a, b Value) Value {
	if a.IsTruthy() {
		return a
	}
	return b
}
