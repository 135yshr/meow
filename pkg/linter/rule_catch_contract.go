package linter

import (
	"fmt"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/dialect"
)

// CatchContractRule reports a `~>` (Whisker: `catch`), `gag` (Whisker: `try`)
// placed around a call to a function that has a contract.
//
// A broken contract is a defect, not an error: nothing catches it, so the
// handler of such a line can never see the one thing the function is most
// likely to fail with, and the program ends at it with status 3. The line is
// legal and means what it says for every other failure, which is why only a
// linter can tell its writer that the safety net has a hole exactly where they
// were probably looking.
//
// The linter has no types, so a call is of a contracted function when its name
// is one the program declares with a contract; a method call, when any method of
// that name has one.
//
// A catch that has more to catch than the contract is left alone: around a call
// of a function that is declared to fail (`| error`, `| T`, `error`; meow
// `| furball`, `furball`), or around any other call that may fail, it is there
// for those failures. Only a catch whose one possible use is the contract is
// reported. A failure the linter cannot see without types, a division by zero
// or an index out of range, does not count.
type CatchContractRule struct {
	// Dialect decides how the operator and the builtins are spelled; nil is meow.
	Dialect *dialect.Dialect
}

func (r *CatchContractRule) Name() string { return "catch-contract" }

func (r *CatchContractRule) Check(prog *ast.Program, report func(Diagnostic)) {
	d := r.Dialect
	if d == nil {
		d = dialect.Meow
	}
	functions, methods := map[string]bool{}, map[string]bool{}
	failing, failingMethods := map[string]bool{}, map[string]bool{}
	hasContract := func(fn *ast.FuncStmt) bool { return len(fn.Requires) > 0 || len(fn.Ensures) > 0 }
	for node := range ast.Preorder(prog) {
		switch n := node.(type) {
		case *ast.FuncStmt:
			if hasContract(n) {
				functions[n.Name] = true
			}
			if declaresFailure(n) {
				failing[n.Name] = true
			}
		case *ast.LearnStmt:
			for i := range n.Methods {
				if hasContract(&n.Methods[i]) {
					methods[n.Methods[i].Name] = true
				}
				if declaresFailure(&n.Methods[i]) {
					failingMethods[n.Methods[i].Name] = true
				}
			}
		}
	}
	if len(functions) == 0 && len(methods) == 0 {
		return
	}

	// mayFail reports whether e holds a call that may fail with an error.
	mayFail := func(e ast.Node) bool {
		for node := range ast.Preorder(e) {
			switch n := node.(type) {
			case *ast.CallExpr:
				switch fn := n.Fn.(type) {
				case *ast.Ident:
					if failing[fn.Name] {
						return true
					}
					if canonical, ok := d.Builtin(fn.Name); ok && canonical == "hiss" {
						return true
					}
				case *ast.MemberExpr:
					if failingMethods[fn.Member] {
						return true
					}
				}
			case *ast.PipeExpr:
				if id, ok := n.Right.(*ast.Ident); ok && failing[id.Name] {
					return true
				}
			}
		}
		return false
	}

	// contractedCall is the first call under e of a function with a contract,
	// when nothing in e may fail with an error as well.
	contractedCall := func(e ast.Node) (name string, found bool) {
		if mayFail(e) {
			return "", false
		}
		for node := range ast.Preorder(e) {
			switch n := node.(type) {
			case *ast.CallExpr:
				switch fn := n.Fn.(type) {
				case *ast.Ident:
					if functions[fn.Name] {
						return fn.Name, true
					}
				case *ast.MemberExpr:
					if methods[fn.Member] {
						return fn.Member, true
					}
				}
			case *ast.PipeExpr:
				// `x |> clamp` calls the name it pipes into.
				if id, ok := n.Right.(*ast.Ident); ok && functions[id.Name] {
					return id.Name, true
				}
			}
		}
		return "", false
	}

	op := "~>"
	if d.Catch != "" {
		op = d.Catch
	}
	gag := "gag"
	if spelled, ok := d.BuiltinName("gag"); ok {
		gag = spelled
	}
	hiss := d.Term("hiss")
	say := func(callee, around string) string {
		return fmt.Sprintf("%s has a contract (%s / %s), and a broken contract is a defect, not an error: %s does not catch it, and the program ends with status 3. A handler here sees only ordinary errors; check what the contract needs before the call, with %s",
			callee, d.Term("beg"), d.Term("vow"), around, hiss)
	}

	for node := range ast.Preorder(prog) {
		switch n := node.(type) {
		case *ast.CatchExpr:
			if n.Recover {
				continue
			}
			if callee, ok := contractedCall(n.Left); ok {
				report(Diagnostic{Pos: n.Token.Pos, Severity: Warning, Rule: r.Name(), Message: say(callee, op)})
			}
		case *ast.CallExpr:
			id, ok := n.Fn.(*ast.Ident)
			if !ok || len(n.Args) != 1 {
				continue
			}
			if canonical, isBuiltin := d.Builtin(id.Name); !isBuiltin || canonical != "gag" {
				continue
			}
			if callee, ok := contractedCall(n.Args[0]); ok {
				report(Diagnostic{Pos: n.Pos(), Severity: Warning, Rule: r.Name(), Message: say(callee, gag)})
			}
		}
	}
}

// declaresFailure reports whether fn is declared to fail: its result type is
// written `T | error` or `error`, meow `T | furball` or `furball`.
func declaresFailure(fn *ast.FuncStmt) bool {
	switch t := fn.ReturnType.(type) {
	case *ast.ResultType:
		return true
	case *ast.BasicType:
		return t.Name == "furball"
	}
	return false
}
