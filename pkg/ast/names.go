package ast

import "reflect"

// IdentNames lists the names an expression refers to, at any depth, in the
// order they are met. It looks through every node an expression can hold —
// operands, arguments, elements, lambda bodies — without knowing each kind.
func IdentNames(e Expr) []string {
	var out []string
	var visit func(v reflect.Value)
	visit = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer, reflect.Interface:
			if v.IsNil() {
				return
			}
			if id, ok := v.Interface().(*Ident); ok {
				out = append(out, id.Name)
				return
			}
			visit(v.Elem())
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					visit(v.Field(i))
				}
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				visit(v.Index(i))
			}
		}
	}
	visit(reflect.ValueOf(e))
	return out
}
