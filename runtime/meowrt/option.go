package meowrt

// The Option the language predeclares: Some(value) and None. Generated code
// and the interpreter build one of a program's own sums by the name of its
// variant, and these build the predeclared one the same way, so that a builtin
// such as head can answer with a value a match takes apart.

// Some is the Option that holds v.
func Some(v Value) Value {
	return NewVariant("Option", "Some", []string{"value"}, v)
}

// None is the Option that holds nothing.
func None() Value {
	return NewVariant("Option", "None", nil)
}

// UnwrapOr is the value an Option holds, or def when it is None.
func UnwrapOr(opt, def Value) Value {
	if f, failed := opt.(*Furball); failed {
		return Defect("Hiss! %s needs an Option, but got a failure: %s", Word("unwrap_or"), f.Msg())
	}
	k, ok := opt.(*Kitty)
	if ok && k.Sum == "Option" {
		switch k.TypeName {
		case "Some":
			return k.Fields[k.FieldNames[0]]
		case "None":
			return def
		}
	}
	return Defect("Hiss! %s needs an Option (Some or None), got %s, nya~", Word("unwrap_or"), opt.Type())
}

// Get reads a basket by key as an Option: Some(value) when the key is there,
// None when it is not. It is the way to ask whether a key is present, since
// indexing an absent key is a defect.
func Get(m, key Value) Value {
	mp, ok := m.(*Map)
	if !ok {
		if f, failed := m.(*Furball); failed {
			return Defect("Hiss! %s needs a basket, but got a failure: %s", Word("get"), f.Msg())
		}
		return Defect("Hiss! %s needs a basket, got %s, nya~", Word("get"), typeNameOf(m))
	}
	k, f := TryAsString(key)
	if f != nil {
		return Defect("%s", f.Msg())
	}
	if v, ok := mp.Get(k); ok {
		return Some(v)
	}
	return None()
}
