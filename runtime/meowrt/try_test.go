package meowrt

import "testing"

func TestTryMappedMakesTheError(t *testing.T) {
	wrap := NewFunc("wrap", func(args ...Value) Value {
		return NewVariant("Oops", "Bad", []string{"why"}, args[0])
	})
	gone := NewFunc("gone", func(args ...Value) Value { return NewVariant("Oops", "Gone", nil) })
	tests := []struct {
		name string
		v, f Value
		want string
	}{
		{"an Err is mapped", Err(NewString("odd")), wrap, "Bad(odd)"},
		{"a None calls f with nothing", None(), gone, "Gone"},
		{"a None with a variant that has no fields", None(), NewVariant("Oops", "Gone", nil), "Gone"},
	}
	for _, tt := range tests {
		if got := TryMapped(tt.v, tt.f).String(); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.name, got, tt.want)
		}
	}
}
