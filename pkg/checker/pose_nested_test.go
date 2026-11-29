package checker_test

import "testing"

func TestPoseSeesAGroomWrittenInsideAFunction(t *testing.T) {
	_, errs := check(t, `pose Showable {
  meow show() string
}
kitty Cat { name: string }
meow run() string {
  groom Cat {
    meow show() string {
      bring self.name
    }
  }
  nyan s Showable = Cat("tama")
  bring s.show()
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestCollarOverAPoseAcceptsASatisfyingType(t *testing.T) {
	_, errs := check(t, `pose Showable {
  meow show() string
}
kitty Cat { name: string }
groom Cat {
  meow show() string {
    bring self.name
  }
}
collar Wrapped = Showable
nyan w = Wrapped(Cat("tama"))
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}
