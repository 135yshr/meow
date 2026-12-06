package checker

import (
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/types"
)

// The decoder builtins (see runtime/meowrt/decoder.go) have types of their own:
// a decoder is a Decoder[T], and each builder says what it reads.

// decoderConstants are the builtins that are decoders themselves, with the
// type each reads.
var decoderConstants = map[string]types.Type{
	"taste_int":    types.IntType{},
	"taste_float":  types.FloatType{},
	"taste_string": types.StringType{},
	"taste_bool":   types.BoolType{},
}

// decoderBuiltins are the signatures of the decoder builtins that are
// functions. Each has its own type parameters, numbered from -1, since a
// builtin's signature is only ever instantiated with its own: T is what the
// decoder reads, and A, B, ... are what the decoders given to a mapN read.
var decoderBuiltins = func() map[string]types.FuncType {
	vars := func(n int) []types.TypeVar {
		names := []string{"T", "A", "B", "C", "D", "E", "F", "G", "H"}
		out := make([]types.TypeVar, n)
		for i := range out {
			out[i] = types.TypeVar{Name: names[i], ID: -(i + 1)}
		}
		return out
	}
	dec := func(t types.Type) types.Type { return types.DecoderType{Elem: t} }
	str := types.StringType{}
	sig := func(tp []types.TypeVar, ret types.Type, ps ...types.Type) types.FuncType {
		return types.FuncType{TypeParams: tp, Params: ps, Return: ret}
	}
	fn := func(ret types.Type, ps ...types.Type) types.Type { return types.FuncType{Params: ps, Return: ret} }

	one := vars(1)
	t := one[0]
	out := map[string]types.FuncType{
		"taste_litter": sig(one, dec(types.ListType{Elem: t}), dec(t)),
		"taste_basket": sig(one, dec(types.MapType{Val: t}), dec(t)),
		"sniff_out":    sig(one, dec(t), str, dec(t)),
		"sniff_maybe":  sig(one, dec(types.SumType{Name: prelude.Option, Args: []types.Type{t}}), str, dec(t)),
		"taste":        sig(one, types.SumType{Name: prelude.Result, Args: []types.Type{t, str}}, dec(t), types.AnyType{}),
		"taste_serve":  sig(one, dec(t), t),
		"taste_spit":   sig(one, dec(t), str),
		"taste_any":    sig(one, dec(t), types.ListType{Elem: dec(t)}),
	}
	// taste_map(f, d) .. taste_map8(f, d1 .. d8): f takes what each decoder
	// reads, and makes what the whole decoder reads.
	for n := 1; n <= 8; n++ {
		name := "taste_map"
		if n > 1 {
			name += string(rune('0' + n))
		}
		vs := vars(n + 1)
		result, readers := vs[0], vs[1:]
		fparams := make([]types.Type, n)
		ps := []types.Type{nil}
		for i, a := range readers {
			fparams[i] = a
			ps = append(ps, dec(a))
		}
		ps[0] = fn(result, fparams...)
		out[name] = sig(vs, dec(result), ps...)
	}
	// taste_then(f, d): f takes what d reads, and makes the decoder to read
	// the same value with.
	vs := vars(2)
	out["taste_then"] = sig(vs, dec(vs[0]), fn(dec(vs[0]), vs[1]), dec(vs[1]))
	return out
}()
