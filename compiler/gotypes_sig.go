package compiler

import (
	gotypes "go/types"

	"github.com/135yshr/meow/pkg/types"
)

// convertSignature maps a Go signature to the neutral one the checker reads. A
// generic function has none: what it takes and gives depends on its type
// arguments, which the checker does not infer, so a call of it is left to run.
func convertSignature(sig *gotypes.Signature) *types.GoFunc {
	if sig.TypeParams().Len() > 0 {
		return nil
	}
	f := &types.GoFunc{Variadic: sig.Variadic()}
	params := sig.Params()
	for i := range params.Len() {
		pt := params.At(i).Type()
		if i == 0 && isContext(pt) {
			// The bridge supplies the context; a program never passes one.
			continue
		}
		if f.Variadic && i == params.Len()-1 {
			if s, ok := pt.Underlying().(*gotypes.Slice); ok {
				pt = s.Elem()
			}
		}
		f.Params = append(f.Params, convertParam(pt))
	}
	results := sig.Results()
	n := results.Len()
	if n > 0 && implementsError(results.At(n-1).Type()) {
		f.Fails = true
		n--
	}
	for i := range n {
		f.Results = append(f.Results, convertGoType(results.At(i).Type()))
	}
	return f
}

func convertParam(pt gotypes.Type) types.GoParam {
	p := types.GoParam{
		Type: convertGoType(pt),
		Go:   gotypes.TypeString(pt, func(p *gotypes.Package) string { return p.Name() }),
	}
	switch u := pt.Underlying().(type) {
	case *gotypes.Pointer:
		p.Out = convertGoType(u.Elem())
		p.Nilable = true
	case *gotypes.Interface:
		if u.NumMethods() == 0 && u.IsMethodSet() {
			p.Out = types.AnyType{}
		}
		p.Nilable = true
	case *gotypes.Slice, *gotypes.Map:
		p.Nilable = true
	}
	return p
}

func isContext(t gotypes.Type) bool {
	n, ok := gotypes.Unalias(t).(*gotypes.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "context" && n.Obj().Name() == "Context"
}

var errorIface = gotypes.Universe.Lookup("error").Type().Underlying().(*gotypes.Interface)

// implementsError mirrors the bridge, which reads a last result as the failure
// when it implements error.
func implementsError(t gotypes.Type) bool { return gotypes.Implements(t, errorIface) }
