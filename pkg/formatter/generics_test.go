package formatter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

func TestFormatGenericsWhisker(t *testing.T) {
	in := `type Pair[A, B] struct { first A, second B }

type Pred[T] = fn(T) bool

fn id[T](x T) T { x }

fn map_option[A, B](o Option[A], f fn(A) B) list[Option[B]] { [] }

fn max_of[T ordered](a T, b T) dict[int] { {} }

fn (o Option[T]) get(d T) T { d }
`
	messy := `type Pair[A,B] struct { first A, second B }

type Pred[T]=fn(T) bool

fn  id[T](x T)T { x }

fn map_option[A,B](o Option[A],f fn(A)B) list[Option[B]] { [] }

fn max_of[T  ordered](a T,b T) dict[int] { {} }

fn (o Option[T]) get(d T) T { d }
`
	if got := FormatSourceIn(dialect.Whisker, messy, "t.wsk"); got != in {
		t.Errorf("got:\n%s\nwant:\n%s", got, in)
	}
	if again := FormatSourceIn(dialect.Whisker, in, "t.wsk"); again != in {
		t.Errorf("not stable:\n%s", again)
	}
}

func TestFormatGenericsMeow(t *testing.T) {
	in := `kitty Pair[A, B] { first: A, second: B }

breed Pred[T] = paw(T) bool

meow f[A, B](o Option[A], g paw(A) B) litter[Option[B]] { [] }

meow m[T ordered](a T, b T) basket[int] { {} }

groom Option[T] {
  meow get(d T) T { d }
}
`
	messy := `kitty Pair[A,B] { first: A, second: B }

breed Pred[T]=paw(T) bool

meow f[A,B](o Option[A],g paw(A) B) litter [Option[B]] { [] }

meow m[T  ordered](a T,b T) basket [int] { {} }

groom Option[T] {
  meow get(d T) T { d }
}
`
	if got := FormatSource(messy, "t.nyan"); got != in {
		t.Errorf("got:\n%s\nwant:\n%s", got, in)
	}
	if again := FormatSource(in, "t.nyan"); again != in {
		t.Errorf("not stable:\n%s", again)
	}
}
