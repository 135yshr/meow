package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/pkg/types"
)

func check(t *testing.T, input string) (*checker.TypeInfo, []*checker.TypeError) {
	t.Helper()
	l := lexer.New(input, "test.nyan")
	p := parser.New(l.Tokens())
	prog, errs := p.Parse()
	if len(errs) > 0 {
		for _, e := range errs {
			t.Errorf("parse error: %s", e)
		}
		t.FailNow()
	}
	c := checker.New()
	return c.Check(prog)
}

func TestInferIntLiteral(t *testing.T) {
	info, errs := check(t, `nyan x = 42`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.IntType); !ok {
		t.Errorf("expected int, got %v", info.VarTypes["x"])
	}
}

func TestInferFloatLiteral(t *testing.T) {
	info, errs := check(t, `nyan x = 3.14`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.FloatType); !ok {
		t.Errorf("expected float, got %v", info.VarTypes["x"])
	}
}

func TestInferStringLiteral(t *testing.T) {
	info, errs := check(t, `nyan x = "hello"`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.StringType); !ok {
		t.Errorf("expected string, got %v", info.VarTypes["x"])
	}
}

func TestInferBoolLiteral(t *testing.T) {
	info, errs := check(t, `nyan x = yarn`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.BoolType); !ok {
		t.Errorf("expected bool, got %v", info.VarTypes["x"])
	}
}

func TestTypedVarMatchesLiteral(t *testing.T) {
	_, errs := check(t, `nyan x int = 42`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestTypedVarMismatch(t *testing.T) {
	_, errs := check(t, `nyan x int = "hello"`)
	if len(errs) == 0 {
		t.Fatal("expected type error, got none")
	}
}

func TestInferAddIntInt(t *testing.T) {
	info, errs := check(t, `nyan x = 1 + 2`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.IntType); !ok {
		t.Errorf("expected int, got %v", info.VarTypes["x"])
	}
}

func TestInferAddStringString(t *testing.T) {
	info, errs := check(t, `nyan x = "a" + "b"`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.StringType); !ok {
		t.Errorf("expected string, got %v", info.VarTypes["x"])
	}
}

func TestErrorAddIntString(t *testing.T) {
	_, errs := check(t, `nyan x = 1 + "hello"`)
	if len(errs) == 0 {
		t.Fatal("expected type error, got none")
	}
}

func TestInferComparison(t *testing.T) {
	info, errs := check(t, `nyan x = 1 < 2`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.BoolType); !ok {
		t.Errorf("expected bool, got %v", info.VarTypes["x"])
	}
}

func TestUntypedParamRequiresAnnotation(t *testing.T) {
	_, errs := check(t, `
meow greet(name) {
  bring "Hello, " + name
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for missing type annotation, got none")
	}
}

func TestMissingReturnTypeWithBring(t *testing.T) {
	_, errs := check(t, `
meow greet(name string) {
  bring "Hello, " + name
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for missing return type, got none")
	}
}

func TestVoidFunctionNoReturnType(t *testing.T) {
	// Void functions (no bring) don't need return type
	_, errs := check(t, `
meow noop() {
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestTypedFuncCallTypeCheck(t *testing.T) {
	_, errs := check(t, `
meow add(a int, b int) int {
  bring a + b
}
nyan result = add(1, 2)
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestTypedFuncCallTypeMismatch(t *testing.T) {
	_, errs := check(t, `
meow add(a int, b int) int {
  bring a + b
}
nyan result = add(1, "two")
`)
	if len(errs) == 0 {
		t.Fatal("expected type error for argument mismatch")
	}
}

func TestInferFuncReturnType(t *testing.T) {
	info, errs := check(t, `
meow double(x int) int {
  bring x + x
}
nyan result = double(5)
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["result"].(types.IntType); !ok {
		t.Errorf("expected int for result, got %v", info.VarTypes["result"])
	}
}

func TestClipReturnsInt(t *testing.T) {
	info, errs := check(t, `nyan x = clip(3.14)`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.IntType); !ok {
		t.Errorf("expected int, got %v", info.VarTypes["x"])
	}
}

func TestToStringReturnsString(t *testing.T) {
	info, errs := check(t, `nyan x = voice(42)`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.StringType); !ok {
		t.Errorf("expected string, got %v", info.VarTypes["x"])
	}
}

func TestReturnTypeMismatch(t *testing.T) {
	_, errs := check(t, `
meow greet(name string) int {
  bring "hello"
}
`)
	if len(errs) == 0 {
		t.Fatal("expected return type mismatch error, got none")
	}
}

func TestReturnTypeMatch(t *testing.T) {
	_, errs := check(t, `
meow add(a int, b int) int {
  bring a + b
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestUntypedFunctionRejected(t *testing.T) {
	_, errs := check(t, `
meow identity(x) {
  bring x
}
`)
	if len(errs) == 0 {
		t.Fatal("expected errors for untyped function, got none")
	}
}

func TestTypedIdentityPasses(t *testing.T) {
	_, errs := check(t, `
meow identity(x int) int {
  bring x
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestBringOutsideFunction(t *testing.T) {
	_, errs := check(t, `bring 42`)
	if len(errs) == 0 {
		t.Fatal("expected error for bring outside function, got none")
	}
}

func TestBareBringWithReturnType(t *testing.T) {
	_, errs := check(t, `
meow f(x int) int {
  bring
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for bare bring with return type, got none")
	}
}

func TestIfNonBoolCondition(t *testing.T) {
	_, errs := check(t, `sniff (42) {}`)
	if len(errs) == 0 {
		t.Fatal("expected error for non-bool if condition, got none")
	}
}

func TestSameScopeRedeclaration(t *testing.T) {
	_, errs := check(t, `
nyan x = 1
nyan x = 2
`)
	if len(errs) == 0 {
		t.Fatal("expected error for same-scope redeclaration, got none")
	}
}

func TestCrossScopeShadowingAllowed(t *testing.T) {
	_, errs := check(t, `
nyan x = 1
sniff (yarn) {
  nyan x = 2
  nya(x)
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for cross-scope shadowing: %v", errs)
	}
}

func TestMatchArmTypeMismatch(t *testing.T) {
	_, errs := check(t, `
nyan x = 1
nyan y = peek(x) {
  1 => 42,
  2 => "hello",
  _ => 0
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for match arm type mismatch, got none")
	}
}

func TestAndNonBoolOperands(t *testing.T) {
	_, errs := check(t, `nyan x = 1 && 2`)
	if len(errs) == 0 {
		t.Fatal("expected error for non-bool AND operands, got none")
	}
}

func TestFuncArityTooMany(t *testing.T) {
	_, errs := check(t, `
meow add(a int, b int) int {
  bring a + b
}
nyan x = add(1, 2, 3)
`)
	if len(errs) == 0 {
		t.Fatal("expected error for too many arguments, got none")
	}
}

func TestFuncPartialApplication(t *testing.T) {
	info, errs := check(t, `
meow add(a int, b int) int {
  bring a + b
}
nyan x = add(1)
nyan y = x(2)
`)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors for partial application: %v", errs)
	}
	// x should be a FuncType (int) -> int
	xType := info.VarTypes["x"]
	if xType == nil {
		t.Fatal("x should have a type")
	}
	ft, ok := xType.(types.FuncType)
	if !ok {
		t.Fatalf("x should be FuncType, got %T", xType)
	}
	if len(ft.Params) != 1 {
		t.Fatalf("partial add(1) should have 1 remaining param, got %d", len(ft.Params))
	}
	// y should be IntType (result of calling x(2))
	if _, ok := info.VarTypes["y"].(types.IntType); !ok {
		t.Fatalf("y should be int, got %T", info.VarTypes["y"])
	}
}

func TestLambdaUntypedParam(t *testing.T) {
	_, errs := check(t, `nyan f = paw(x) { x }`)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors for untyped lambda parameter: %v", errs)
	}
}

func TestFuncNotAllPathsReturn(t *testing.T) {
	_, errs := check(t, `
meow abs(x int) int {
  sniff (x < 0) {
    bring -x
  }
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for not returning on all paths, got none")
	}
}

func TestFuncAllPathsReturn(t *testing.T) {
	_, errs := check(t, `
meow abs(x int) int {
  sniff (x < 0) {
    bring -x
  } scratch {
    bring x
  }
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

// A litter of mixed things is a litter of anything. `[Cat(...), Dog(...)]` was
// always read that way; primitives alone were refused on top of it, so the two
// halves of the same idea disagreed — and the playground, which does not run
// the checker, ran both.
func TestListOfMixedThingsIsAListOfAnything(t *testing.T) {
	inputs := []string{
		`nyan xs = [1, "hello"]`,
		`nyan xs = [1, yarn, "a", 2.5]`,
		`nyan xs = [1, ()]`,
	}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			info, errs := check(t, input)
			if len(errs) > 0 {
				t.Fatalf("got %v, want no errors", errs)
			}
			list, ok := info.VarTypes["xs"].(types.ListType)
			if !ok {
				t.Fatalf("got %v, want a litter", info.VarTypes["xs"])
			}
			if !types.IsAny(list.Elem) {
				t.Errorf("elements are %v, want anything", list.Elem)
			}
		})
	}
}

// One kind all the way through still says which kind it is.
func TestListOfOneKindKeepsIt(t *testing.T) {
	info, errs := check(t, `nyan xs = [1, 2, 3]`)
	if len(errs) > 0 {
		t.Fatalf("got %v, want no errors", errs)
	}
	list, ok := info.VarTypes["xs"].(types.ListType)
	if !ok {
		t.Fatalf("got %v, want a litter", info.VarTypes["xs"])
	}
	if _, ok := list.Elem.(types.IntType); !ok {
		t.Errorf("elements are %v, want int", list.Elem)
	}
}

func TestNotNeedsABool(t *testing.T) {
	// There is no truthiness: `!` negates a bool, and gives one.
	if _, errs := check(t, `nyan x = !123`); len(errs) == 0 || !strings.Contains(errs[0].Message, "needs a bool") {
		t.Fatalf("expected !123 to be refused, got %v", errs)
	}
	info, errs := check(t, `nyan x = !yarn`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["x"].(types.BoolType); !ok {
		t.Errorf("expected bool, got %v", info.VarTypes["x"])
	}
}

func TestNotBoolOperand(t *testing.T) {
	_, errs := check(t, `nyan x = !yarn`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestBreedForwardReference(t *testing.T) {
	_, errs := check(t, `
breed Score = Points
breed Points = int
nyan s Score = 42
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for breed forward reference: %v", errs)
	}
}

func TestUnknownNamedType(t *testing.T) {
	_, errs := check(t, `nyan x Nonexistent = 42`)
	if len(errs) == 0 {
		t.Fatal("expected error for unknown named type, got none")
	}
}

func TestBreedAliasInCondition(t *testing.T) {
	_, errs := check(t, `
breed Flag = bool
nyan f Flag = yarn
sniff (f) {
  nya(f)
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for breed alias in condition: %v", errs)
	}
}

func TestBreedAliasInRange(t *testing.T) {
	_, errs := check(t, `
breed Count = int
nyan n Count = 5
nyan xs = pace(0, n)
nya(xs)
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for breed alias in range: %v", errs)
	}
}

func TestBreedAliasUnaryMinus(t *testing.T) {
	_, errs := check(t, `
breed Num = int
nyan x Num = 42
nyan y = -x
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for breed alias unary minus: %v", errs)
	}
}

func TestCollarForwardReferenceToAlias(t *testing.T) {
	_, errs := check(t, `
collar Wrapper = Points
breed Points = int
nyan w = Wrapper(42)
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for collar forward reference to alias: %v", errs)
	}
}

func TestBreedAliasToCollarMemberAccess(t *testing.T) {
	_, errs := check(t, `
collar UserId = int
breed MyId = UserId
nyan id MyId = UserId(42)
nyan v = id.value
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for breed alias to collar member access: %v", errs)
	}
}

func TestBreedAliasToKittyMemberAccess(t *testing.T) {
	info, errs := check(t, `
kitty Cat {
  name: string,
  age: int
}
breed Pet = Cat
nyan p Pet = Cat("Nyantyu", 3)
nyan n = p.name
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for breed alias to kitty member access: %v", errs)
	}
	if _, ok := info.VarTypes["n"].(types.StringType); !ok {
		t.Errorf("expected string for n, got %v", info.VarTypes["n"])
	}
}

func TestAliasToCollarForwardChain(t *testing.T) {
	// breed -> collar -> breed chain with forward references
	_, errs := check(t, `
breed Wrapped = MyCollar
collar MyCollar = Points
breed Points = int
nyan w Wrapped = MyCollar(42)
nyan v = w.value
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for alias->collar->alias forward chain: %v", errs)
	}
}

func TestLearnUnknownType(t *testing.T) {
	_, errs := check(t, `
groom Unknown {
    meow show() string {
        bring "hello"
    }
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for groom on unknown type, got none")
	}
}

func TestLearnDuplicateMethod(t *testing.T) {
	_, errs := check(t, `
kitty Cat {
    name: string
}
groom Cat {
    meow show() string {
        bring self.name
    }
    meow show() string {
        bring self.name
    }
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for duplicate method, got none")
	}
}

func TestTrickSatisfaction(t *testing.T) {
	// Cat has show() string, so it structurally satisfies Showable
	info, errs := check(t, `
pose Showable {
    meow show() string
}
kitty Cat {
    name: string
}
groom Cat {
    meow show() string {
        bring self.name
    }
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	// Verify pose type was registered
	if _, ok := info.TrickTypes["Showable"]; !ok {
		t.Error("expected Showable pose to be registered")
	}
	// Verify groom method was registered
	if methods, ok := info.LearnImpls["Cat"]; !ok {
		t.Error("expected Cat groom impls to be registered")
	} else if _, ok := methods["show"]; !ok {
		t.Error("expected show method in Cat groom impls")
	}
}

func TestLearnMemberExprType(t *testing.T) {
	info, errs := check(t, `
kitty Cat {
    name: string
}
groom Cat {
    meow show() string {
        bring self.name
    }
}
nyan c = Cat("Nyantyu")
nyan s = c.show()
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := info.VarTypes["s"].(types.StringType); !ok {
		t.Errorf("expected string for s, got %v", info.VarTypes["s"])
	}
}

func TestSelfOutsideLearn(t *testing.T) {
	_, errs := check(t, `
nyan x = self.name
`)
	if len(errs) == 0 {
		t.Fatal("expected error for self outside groom, got none")
	}
	found := false
	for _, e := range errs {
		if contains(e.Message, "self can only be used inside groom methods") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'self can only be used inside groom methods' error, got: %v", errs)
	}
}

// A method read rather than called is that method, bound to what it was
// reached through, and so has the method's own type. Writing one without
// calling it used to be an error, which made a method the one thing in the
// language that could not be piped into or handed to lick.
func TestAMethodReadRatherThanCalledHasTheMethodsType(t *testing.T) {
	info, errs := check(t, `
kitty Cat {
    name: string
}
groom Cat {
    meow older(by int) string {
        bring self.name
    }
}
nyan c = Cat("Nyantyu")
nyan f = c.older
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	ft, ok := info.VarTypes["f"].(types.FuncType)
	if !ok {
		t.Fatalf("expected a function for f, got %v", info.VarTypes["f"])
	}
	if len(ft.Params) != 1 {
		t.Errorf("takes %d arguments, want the one the method takes", len(ft.Params))
	}
	if _, isString := ft.Return.(types.StringType); !isString {
		t.Errorf("gives back %v, want what the method gives back", ft.Return)
	}
}

// A member that is neither a field nor a method is still an error, and still
// says so where it is written.
func TestAMemberThatIsNeitherFieldNorMethod(t *testing.T) {
	_, errs := check(t, `
kitty Cat {
    name: string
}
groom Cat {
    meow show() string {
        bring self.name
    }
}
nyan c = Cat("Nyantyu")
nyan f = c.purr
`)
	if len(errs) == 0 {
		t.Fatal("expected an error for a member that is not there, got none")
	}
	found := false
	for _, e := range errs {
		if contains(e.Message, "has no field or method purr") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected it to name the member, got: %v", errs)
	}
}

func TestLearnMethodMissingParamType(t *testing.T) {
	_, errs := check(t, `
kitty Cat {
    name: string
}
groom Cat {
    meow greet(msg) string {
        bring msg
    }
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for missing param type in groom method, got none")
	}
}

func TestLearnMethodMissingReturnType(t *testing.T) {
	_, errs := check(t, `
kitty Cat {
    name: string
}
groom Cat {
    meow show() {
        bring self.name
    }
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for missing return type in groom method with bring, got none")
	}
}

func TestLearnMethodNotAllPathsReturn(t *testing.T) {
	_, errs := check(t, `
kitty Cat {
    name: string,
    age: int
}
groom Cat {
    meow describe() string {
        sniff (self.age < 1) {
            bring "kitten"
        }
    }
}
`)
	if len(errs) == 0 {
		t.Fatal("expected error for not returning on all paths in groom method, got none")
	}
}

func TestLearnMethodCallArityMismatch(t *testing.T) {
	_, errs := check(t, `
kitty Cat {
    name: string
}
groom Cat {
    meow greet(prefix string) string {
        bring prefix + self.name
    }
}
nyan c = Cat("Nyantyu")
nyan s = c.greet("Hi", "extra")
`)
	if len(errs) == 0 {
		t.Fatal("expected error for method arity mismatch, got none")
	}
}

func TestLearnMethodCallUnknownMethod(t *testing.T) {
	_, errs := check(t, `
kitty Cat {
    name: string
}
nyan c = Cat("Nyantyu")
nyan s = c.nonexistent()
`)
	if len(errs) == 0 {
		t.Fatal("expected error for unknown method call, got none")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchString(s, sub)
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestCollarToCollarForwardRef(t *testing.T) {
	// collar whose underlying is another collar (resolved later)
	// Outer wraps Inner, so Outer(Inner(42)) is valid but Outer(42) is not
	_, errs := check(t, `
collar Outer = Inner
collar Inner = int
nyan o = Outer(Inner(42))
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for collar->collar forward ref: %v", errs)
	}
}

func TestImportVarCollision(t *testing.T) {
	_, errs := check(t, `
nab "file"
nyan file = 1
`)
	if len(errs) == 0 {
		t.Fatal("expected error for import-variable name collision, got none")
	}
	found := false
	for _, e := range errs {
		if contains(e.Message, "shadows imported package") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'shadows imported package' error, got: %v", errs)
	}
}

func TestImportAliasAvoidCollision(t *testing.T) {
	_, errs := check(t, `
nab "clock" tag f
nyan clock = 1
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: alias should avoid collision: %v", errs)
	}
}

func TestImportAliasCollision(t *testing.T) {
	_, errs := check(t, `
nab "file" tag f
nyan f = 1
`)
	if len(errs) == 0 {
		t.Fatal("expected error for alias-variable collision, got none")
	}
	found := false
	for _, e := range errs {
		if contains(e.Message, "shadows imported package") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'shadows imported package' error, got: %v", errs)
	}
}

func TestImportDuplicateAlias(t *testing.T) {
	_, errs := check(t, `
nab "file" tag f
nab "http" tag f
`)
	if len(errs) == 0 {
		t.Fatal("expected error for duplicate import alias, got none")
	}
	found := false
	for _, e := range errs {
		if contains(e.Message, "import name 'f' already used") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'import name already used' error, got: %v", errs)
	}
}

func TestImportBlockScopeNoCollision(t *testing.T) {
	// Block-level variable should not collide with import
	_, errs := check(t, `
nab "clock"
meow test_fn() {
  nyan clock = 1
  nya(clock)
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: block-level var should not collide: %v", errs)
	}
}

// hasPurityError reports whether any error is a purity violation. All purity
// messages share the "must not" phrasing, so matching it confirms the purity
// rule fired rather than an incidental parse/type error.
func hasPurityError(errs []*checker.TypeError) bool {
	for _, e := range errs {
		if contains(e.Error(), "is pure, so it cannot") {
			return true
		}
	}
	return false
}

func TestPureFuncCallsImpureBuiltin(t *testing.T) {
	_, errs := check(t, `
meow noisy(a int) int {
  nya(a)
  bring a
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for a function calling nya, got: %v", errs)
	}
}

// A failure is a value, so making one is pure.
func TestPureFuncMakesAnErr(t *testing.T) {
	_, errs := check(t, `
meow boom(a int) landing[int, string] {
  bring tumbled("bad")
}
`)
	if hasPurityError(errs) || len(errs) > 0 {
		t.Fatalf("a pure function may make an Err, got: %v", errs)
	}
}

func TestPureFuncCallsNyaAsAnExpressionStatement(t *testing.T) {
	_, errs := check(t, `
meow loud(a int) int {
  nya(a)
  bring a
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for a function calling nya, got: %v", errs)
	}
}

func TestPureFuncCallsNonPureFunc(t *testing.T) {
	_, errs := check(t, `
pounce meow helper(a int) int {
  nya(a)
  bring a + 1
}
meow user(a int) int {
  bring helper(a)
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for a function calling an effect function, got: %v", errs)
	}
}

func TestPureFuncCallsImportedPackage(t *testing.T) {
	_, errs := check(t, `
nab "http"
meow grab(url string) landing[any, string] {
  bring http.pounce(url)
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for a function using an imported package, got: %v", errs)
	}
}

func TestPureFuncCallsGroomMethod(t *testing.T) {
	// A method marked pounce has effects, so a pure function may not call it.
	_, errs := check(t, `
kitty Cat {
  name: string
}
groom Cat {
  pounce meow noisy() int {
    nya(self.name)
    bring 1
  }
}
meow f(c Cat) int {
  bring c.noisy()
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for a function calling an effect method, got: %v", errs)
	}
}

func TestPureFuncDefinesImpureNestedFunc(t *testing.T) {
	// A function nested inside a body is judged on its own.
	_, errs := check(t, `
meow f(x int) int {
  meow noisy(y int) int {
    nya(y)
    bring y
  }
  bring x
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for a nested function that prints, got: %v", errs)
	}
}

func TestPureFuncDefinesImpureNestedGroom(t *testing.T) {
	// A groom block nested in a body is judged method by method.
	_, errs := check(t, `
kitty Cat {
  name: string
}
meow f(x int) int {
  groom Cat {
    meow noisy() int {
      nya(x)
      bring 1
    }
  }
  bring x
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for a nested method that prints, got: %v", errs)
	}
}

func TestPureFuncPassesImpureLambdaToLick(t *testing.T) {
	_, errs := check(t, `
meow shout(xs litter) litter {
  bring lick(xs, paw(x int) { nya(x) })
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for an effect lambda passed to lick, got: %v", errs)
	}
}

func TestPureFuncCallsPureFuncAndBuiltins(t *testing.T) {
	_, errs := check(t, `
meow inc(a int) int {
  bring a + 1
}
meow twice(a int) int {
  bring inc(inc(a))
}
meow sized(xs litter) int {
  bring len(xs)
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for pure functions: %v", errs)
	}
}

func TestPureFuncFullyPure(t *testing.T) {
	_, errs := check(t, `
meow square(a int) int {
  nyan r = a * a
  bring r
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for a fully pure function: %v", errs)
	}
}

// --- effect functions named as values ---

// Naming a function with effects is not calling it, so a pure function may
// bind one; it may not call it through the binding.
func TestPureFuncBindsEffectFuncAsValue(t *testing.T) {
	_, errs := check(t, `
pounce meow helper(a int) int {
  nya(a)
  bring a
}
meow user(a int) int {
  nyan f = helper
  bring a
}
`)
	if len(errs) > 0 {
		t.Fatalf("naming an effect function is allowed, got: %v", errs)
	}
	_, errs = check(t, `
pounce meow helper(a int) int {
  nya(a)
  bring a
}
meow user(a int) int {
  nyan f = helper
  bring f(a)
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for calling the effect function through a binding, got: %v", errs)
	}
}

func TestPureFuncPassesEffectFuncAsArg(t *testing.T) {
	// Handing a function with effects to a higher-order builtin is an effect
	// call of that builtin.
	_, errs := check(t, `
pounce meow dbl(a int) int {
  nya(a)
  bring a * 2
}
meow user(xs litter) litter {
  bring lick(xs, dbl)
}
`)
	if !hasPurityError(errs) {
		t.Fatalf("expected an effect error for an effect function passed to lick, got: %v", errs)
	}
}

func TestPureFuncReturnsEffectFuncAsValue(t *testing.T) {
	// A function may hand out a function that has effects, if its type says so.
	_, errs := check(t, `
pounce meow helper(a int) int {
  nya(a)
  bring a
}
meow user() pounce paw(int) int {
  bring helper
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestPureFuncReferencesPureFuncAsValue(t *testing.T) {
	_, errs := check(t, `
meow inc(a int) int {
  bring a + 1
}
meow user(a int) int {
  nyan f = inc
  bring a
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors for pure function referenced as value: %v", errs)
	}
}

// `x = ...` declares a variable rather than assigning to one, so inside a block
// it shadows the outer binding and leaves it untouched. That used to pass the
// checker and produce Go that either did nothing useful or failed to compile
// with "declared and not used", so it is now reported directly.
func TestImplicitReassignmentInBlockIsRejected(t *testing.T) {
	_, errs := check(t, `
nyan total = 0
sniff (yarn) {
  total = total + 1
}
nya(total)
`)
	if len(errs) == 0 {
		t.Fatal("expected an error for reassigning an outer binding")
	}
	if !strings.Contains(errs[0].Message, "cannot be reassigned") {
		t.Errorf("expected a reassignment error, got %q", errs[0].Message)
	}
}

func TestImplicitReassignmentInsideFunctionIsRejected(t *testing.T) {
	_, errs := check(t, `
meow tally(n int) int {
  nyan total = 0
  sniff (yarn) {
    total = total + 1
  }
  bring total
}
`)
	if len(errs) == 0 {
		t.Fatal("expected an error for reassigning an outer binding")
	}
}

// Declaring a fresh name in an inner scope is not a reassignment.
func TestImplicitDeclarationOfNewNameIsAllowed(t *testing.T) {
	_, errs := check(t, `
nyan total = 0
sniff (yarn) {
  running = total + 1
  nya(running)
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

// An explicit nyan declaration still shadows, which is a deliberate act rather
// than a mistaken assignment.
func TestExplicitShadowingIsAllowed(t *testing.T) {
	_, errs := check(t, `
nyan total = 0
sniff (yarn) {
  nyan total = 2
  nya(total)
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

// () is the unit value and is not "missing": only a unit compares with it, and
// a value Go or JSON handed back (of any type) may be asked.
func TestCompareAgainstUnit(t *testing.T) {
	for _, src := range []string{
		`nyan x = ()
nyan same = x == ()`,
		`nab go "os"
nyan x = os.Getenv("HOME")
nyan same = x == ()`,
	} {
		if _, errs := check(t, src); len(errs) > 0 {
			t.Errorf("unexpected errors for %q: %v", src, errs)
		}
	}
	for _, src := range []string{
		`nyan x = "cat"
nyan missing = x == ()`,
		`nyan x = 42
nyan present = () != x`,
	} {
		if _, errs := check(t, src); !hasError(errs, "Cannot compare") {
			t.Errorf("%q: expected Cannot compare, got %v", src, errs)
		}
	}
}

func TestCompareMismatchedTypesStillErrors(t *testing.T) {
	_, errs := check(t, `nyan bad = 1 == "one"`)
	if len(errs) == 0 {
		t.Fatal("expected a type error comparing int and string")
	}
	if !strings.Contains(errs[0].Error(), "Cannot compare") {
		t.Errorf("expected a Cannot compare error, got %v", errs[0])
	}
}

// hasError reports whether any error's message contains want.
func hasError(errs []*checker.TypeError, want string) bool {
	for _, e := range errs {
		if strings.Contains(e.Message, want) {
			return true
		}
	}
	return false
}

// A Go import path can end in something that is not a name a program can
// write. Rather than invent one, the program is asked to name it.
func TestGoImportThatCannotBeNamed(t *testing.T) {
	_, errs := check(t, `nab go "github.com/aws/aws-sdk-go-v2"`)

	if len(errs) == 0 {
		t.Fatal("got no errors, want one asking for a tag")
	}
	if !strings.Contains(errs[0].Error(), "tag") {
		t.Errorf("says %q, want it to say what to do about it", errs[0])
	}
}

// Named with a tag, the same path is fine.
func TestGoImportNamedWithATag(t *testing.T) {
	if _, errs := check(t, `nab go "github.com/aws/aws-sdk-go-v2" tag aws`); len(errs) > 0 {
		t.Errorf("got %v, want no errors", errs)
	}
}

// Two imports cannot share one name, however each came by it.
func TestGoImportsThatCollide(t *testing.T) {
	_, errs := check(t, "nab go \"net/url\"\nnab go \"example.com/url\"")

	if len(errs) == 0 {
		t.Fatal("got no errors, want one about the name being taken")
	}
	if !strings.Contains(errs[0].Error(), "url") {
		t.Errorf("says %q, want it to name the name", errs[0])
	}
}

// Which declaration a name reaches is settled by the scope it was written in.
// A local holding a function has the same type as the function it shadows, so
// the type cannot say which is which and the resolution is recorded instead.
func TestWhichDeclarationANameReaches(t *testing.T) {
	info, errs := check(t, `
meow double(n int) int { bring n * 2 }
meow shadowed() litter {
    nyan double = paw(x) { bring x + 100 }
    bring lick([1, 2], double)
}
nya(lick([1, 2], double))
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	var reaching, taken int
	for node := range info.ExprTypes {
		id, isIdent := node.(*ast.Ident)
		if !isIdent || id.Name != "double" {
			continue
		}
		if info.FuncRefs[id] {
			reaching++
			continue
		}
		taken++
	}
	if reaching != 1 || taken != 1 {
		t.Errorf("%d occurrences reach the function and %d were taken over, want 1 of each", reaching, taken)
	}
}

// A call through a name a local took over is checked against what the local
// is. Checking it against the function it shadows would refuse a call that is
// perfectly good — here, one that takes two arguments where the top-level
// function takes one.
func TestACallThroughALocalIsCheckedAgainstTheLocal(t *testing.T) {
	_, errs := check(t, `
meow greet(who string) string { bring "hi " + who }
meow shadowed() string {
    nyan greet = paw(a, b) { bring a + "/" + b }
    bring greet("x", "y")
}
nya(shadowed())
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

// And a call that still reaches the top-level function is checked against it.
func TestACallThatReachesTheFunctionIsStillChecked(t *testing.T) {
	_, errs := check(t, `
meow greet(who string) string { bring "hi " + who }
nya(greet("x", "y"))
`)
	if len(errs) == 0 {
		t.Fatal("expected an error for too many arguments, got none")
	}
}

// A name a local took over reaches no top-level function, so what the function
// it shadows does is not the local's business. A pure body may call a pure
// local of its own even where an impure function shares the name.
func TestAPureBodyMayCallAPureLocalThatShadowsAnImpureFunction(t *testing.T) {
	_, errs := check(t, `
pounce meow helper(x int) int {
    nya("side effect")
    bring x + 1
}
meow adds(n int) int {
    nyan helper = paw(x) { bring x + 1 }
    bring helper(n)
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

// What the guard is for is untouched: an impure function reached by its own
// name is still refused, wherever it is written. A name in a range pattern is
// an expression like any other.
func TestAPureBodyStillRefusesAnImpureFunction(t *testing.T) {
	tests := []struct {
		name string
		body string
		says string
	}{
		{"called", "bring impure(n)", "cannot call impure, which has side effects"},
		{"referenced as a value", "bring lick([n], impure)[0]", "cannot call lick with a function that has side effects"},
		{"called in a range pattern", "bring peek(n) {\n    1..impure(2) => 1\n    _ => 0\n}", "cannot call impure, which has side effects"},
		{"inside a nested meow", "meow inner(k int) int { bring impure(k) }\n    bring inner(n)", "function inner is pure, so it cannot call impure, which has side effects"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, `
pounce meow impure(x int) int {
    nya("side effect")
    bring x + 1
}
meow bad(n int) int {
    `+tt.body+`
}
`)
			if len(errs) == 0 {
				t.Fatal("expected an error, got none")
			}
			found := false
			for _, e := range errs {
				if contains(e.Message, tt.says) {
					found = true
				}
			}
			if !found {
				t.Errorf("expected %q, got: %v", tt.says, errs)
			}
		})
	}
}

// A builtin named rather than called has to be told apart from a local that
// took its name, and the type cannot say which is which: a local holding a
// function of one argument looks exactly like `upper`. The scope it was
// written in settles it, so the checker records the occurrences that still
// reach the builtin.
func TestWhichOccurrencesReachABuiltin(t *testing.T) {
	info, errs := check(t, `
meow shadowed() litter {
    nyan upper = paw(s) { bring s + "!" }
    bring lick(["a", "b"], upper)
}
nya(lick(["a", "b"], upper))
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	var reaching, taken int
	for node := range info.ExprTypes {
		id, isIdent := node.(*ast.Ident)
		if !isIdent || id.Name != "upper" {
			continue
		}
		if info.BuiltinRefs[id] {
			reaching++
			continue
		}
		taken++
	}
	if reaching != 1 || taken != 1 {
		t.Errorf("%d occurrences reach the builtin and %d were taken over, want 1 of each", reaching, taken)
	}
}

// A bare reference to an impure builtin handed to lick is an effect call of
// lick: nya still gets invoked.
func TestAPureBodyRefusesAnImpureBuiltinReferencedAsAValue(t *testing.T) {
	_, errs := check(t, `
meow bad(xs litter) litter {
    bring lick(xs, nya)
}
`)
	if len(errs) == 0 {
		t.Fatal("expected an error, got none")
	}
	if !strings.Contains(errs[0].Message, "cannot call lick with a function that has side effects") {
		t.Errorf("got %q, want it to name nya as impure", errs[0].Message)
	}
}

// A pure builtin named as a value is fine.
func TestAPureBodyMayReferenceAPureBuiltinAsAValue(t *testing.T) {
	_, errs := check(t, `
meow ok(xs litter) litter {
    bring lick(xs, upper)
}
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

// A top-level binding is hoisted to package scope, so a function written
// above it can still read it once it runs — the same rule #136 documented for
// a top-level function is true for any top-level name, builtin-shaped or not.
// bound() alone cannot see this, because it only reflects the scope stack at
// the point checking has reached, not what the pre-pass already knows.
func TestATopLevelBindingWrittenBelowStillShadowsABuiltin(t *testing.T) {
	info, errs := check(t, `
meow f() litter {
    bring lick(["a"], upper)
}
nyan upper = paw(s) { bring s + "!" }
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	for node := range info.ExprTypes {
		id, isIdent := node.(*ast.Ident)
		if !isIdent || id.Name != "upper" {
			continue
		}
		if info.BuiltinRefs[id] {
			t.Errorf("expected the later top-level binding to shadow the builtin, but it was recorded as reaching upper")
		}
	}
}

func TestTypeErrorUsesPositionPrefix(t *testing.T) {
	e := &checker.TypeError{Pos: token.Position{Line: 3, Column: 7}, Message: "boom"}
	if got, want := e.Error(), e.Pos.String()+": Hiss! boom, nya~"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
