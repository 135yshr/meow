package checker_test

import (
	"strings"
	"testing"
)

const poseDecls = `pose Showable {
  meow show() string
}
kitty Cat { name: string }
kitty Rock { weight: int }
groom Cat {
  meow show() string {
    bring self.name
  }
}
groom Rock {
  meow show() int {
    bring self.weight
  }
}
meow display(s Showable) string {
  bring s.show()
}
`

func TestPoseIsSatisfiedStructurally(t *testing.T) {
	_, errs := check(t, poseDecls+`nya(display(Cat("tama")))
nyan s Showable = Cat("mike")
nya(s.show())
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestPoseRejectsATypeWithoutTheMethod(t *testing.T) {
	_, errs := check(t, poseDecls+`kitty Bare { x: int }
nya(display(Bare(1)))
`)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "Bare does not satisfy Showable: missing method show") {
		t.Fatalf("want a missing-method error, got %v", errs)
	}
}

func TestPoseRejectsAMismatchedSignature(t *testing.T) {
	_, errs := check(t, poseDecls+`nyan s Showable = Rock(3)
`)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "method show returns int, not string") {
		t.Fatalf("want a signature error, got %v", errs)
	}
}

func TestUnknownTypeIsReportedOnce(t *testing.T) {
	_, errs := check(t, "meow f(x Nope) int {\n  bring 1\n}\n")
	if len(errs) != 1 {
		t.Fatalf("want one error, got %v", errs)
	}
}
