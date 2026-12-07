package formatter

import "testing"

func TestFormatGenericsMeow(t *testing.T) {
	in := `kitty Pair[A, B] { first: A, second: B }

breed Pred[T] = paw(T) bool

meow f[A, B](o hunt[A], g paw(A) B) litter[hunt[B]] { [] }

meow m[T ordered](a T, b T) basket[int] { {} }
`
	messy := `kitty Pair[A,B] { first: A, second: B }

breed Pred[T]=paw(T) bool

meow f[A,B](o hunt[A],g paw(A) B) litter [hunt[B]] { [] }

meow m[T  ordered](a T,b T) basket [int] { {} }
`
	if got := plain(messy, "t.nyan"); got != in {
		t.Errorf("got:\n%s\nwant:\n%s", got, in)
	}
	if again := plain(in, "t.nyan"); again != in {
		t.Errorf("not stable:\n%s", again)
	}
}
