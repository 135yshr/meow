---
title: "Meow Programming Language Compiler Internals"
description: "Architecture of the Meow Programming Language compiler pipeline — lexer, parser, checker, codegen, and the path from .nyan to a native binary."
weight: 4
---

This document describes the internal architecture of the Meow Programming Language compiler for contributors who want to understand or modify the compilation pipeline.

## Pipeline Overview

```mermaid
flowchart TD
    src[".nyan source"]
    lexer["Lexer<br/>pkg/lexer"]
    parser["Parser<br/>pkg/parser"]
    checker["Checker<br/>pkg/checker"]
    codegen["Codegen<br/>pkg/codegen"]
    gobuild["go build"]
    bin(["binary"])
    interp["Interpreter<br/>pkg/interpreter"]
    output(["output"])

    src --> lexer
    lexer -- "iter.Seq[Token]" --> parser
    parser -- "AST" --> checker
    checker -- "TypeInfo" --> codegen
    checker -- "TypeInfo" --> interp
    codegen -- "Go source" --> gobuild
    gobuild --> bin
    interp -- "direct execution" --> output
```

There are two execution paths from the AST:

**Compiler path** (CLI: `meow run`, `meow build`), orchestrated by `compiler/compiler.go`:
1. **Lexer** tokenizes `.nyan` source into a stream of tokens
2. **Parser** builds an AST from the token stream
3. **Checker** performs type checking and collects type information
4. **Codegen** transforms the AST into Go source code
5. **go build** compiles the Go source to a native binary

**Interpreter path** (Playground / WASM):
1. **Lexer**, **Parser**, and **Checker** are shared with the compiler path
2. **Interpreter** walks the AST directly, evaluating expressions and executing statements
3. Output is captured to an `io.Writer` (no `go build` required)

## Dialects (`pkg/dialect/`, `pkg/whisker/`)

The same compiler reads two surface languages. **meow** (`.nyan`, the `meow` command) is the cat-themed original. **Whisker** (`.wsk`, the `whisker` command) is a plain-spoken one, with Go-like syntax. Everything from the AST on is shared: the checker, codegen, the interpreter and the runtime. A dialect only decides how a program is read and how it is spoken to.

A `*dialect.Dialect` holds what a language spells its own way:

- **Reserved words.** The token each word lexes to (`nyan` and `let` both lex to `LET`). Token types are named by what they do, not by any one dialect's spelling. Whisker binds with `:=` (the token `DEFINE`) and keeps `let` reserved only to refuse it, pointing at `:=`.
- **Builtin names.** The name of each builtin in that dialect, resolved to its canonical (meow) name in `pkg/builtins`. Whisker's `print` reaches `nya`.
- **Syntax.** Comment syntax (`#` / `-~ ~-` or `//` / `/* */`) and the pipe (`|=|` or `|>`).
- **Error wording.** How an error names a token (`tokenNames`), and the dialect's word for a meow word in a checker message (`Dialect.Term`). A Whisker program reads `return used outside function` and `fn(int) int` where a meow one reads `bring` and `paw(int) int`. The `Hiss! … nya~` voice is shared.
- **Runtime words.** `Dialect.RuntimeWords` gives the runtime the same table, read through `meowrt.Word`. A compiled program installs it from a `dialect_words.go` the compiler writes beside `main.go`, so both dialects still transpile to the same Go. The interpreter installs it at the start of every run. A Whisker `map` on a non-list says `map requires a List`, not `lick`, and a function value prints as `<fn name>`.

Whisker's grammar differs enough that it has its own parser, `pkg/whisker`, which builds the same AST: a method becomes a `LearnStmt`, and a function whose body is one expression gets a `return`. `checker.NewWithDialect` resolves each builtin name to its canonical name and rewrites the identifier, so codegen and the interpreter see one language. `interpreter.SetDialect` lets the playground name an import the way the program wrote it.

Both dialects have the same two numeric types, `int` (64-bit, overflow is a defect) and `float`; see [`docs/dialects.md`](https://github.com/135yshr/meow/blob/main/docs/dialects.md#numbers).

The tests hold the two dialects to each other. A program in `testdata/whisker` that has a meow equivalent names it on its first line. The two must transpile to the same Go and print the same output on the interpreter. The few that use what only Whisker has, such as conversions by a type's name, are listed as unpaired.

The design, and how to add a dialect, is in [`docs/dialects.md`](https://github.com/135yshr/meow/blob/main/docs/dialects.md). Whisker's language is specified in [`docs/whisker/spec.md`](https://github.com/135yshr/meow/blob/main/docs/whisker/spec.md).

## Lexer (`pkg/lexer/`)

### Design

The lexer produces an `iter.Seq[Token]` — the push-based iterator from the standard library's `iter` package, which arrived in Go 1.23. (Meow's own toolchain requires Go 1.27, for unrelated reasons.) The lexer doesn't allocate a slice of all tokens upfront; instead, it yields tokens lazily as they're consumed.

### Token Emission

A `Lexer` is constructed over the source, and `Tokens()` hands back the sequence:

```go
func New(input, file string) *Lexer

func (l *Lexer) Tokens() iter.Seq[token.Token] {
    return func(yield func(token.Token) bool) {
        // scan characters, yield tokens
    }
}
```

### Scanning

The lexer operates character-by-character:

1. Skips whitespace (spaces, tabs, carriage returns)
2. Recognizes single/multi-character operators (`==`, `!=`, `|=|`, `~>`, `..`, `=>`)
3. Scans identifiers and looks them up in the keyword table (`token.LookupIdent`)
4. Scans numeric literals (integers and floats)
5. Scans string literals (double-quoted, with escape sequences)
6. Handles line comments (`#`) and block comments (`-~ ... ~-`)
7. Emits `NEWLINE` tokens as statement separators

### Position Tracking

Every token carries a `Position` with file name, 1-based line number, and column number.

## Parser (`pkg/parser/`)

### Design

The parser uses **Pratt parsing** (top-down operator precedence) for expressions, with recursive descent for statements. The token stream arrives as `iter.Seq[Token]`, which is converted to a pull-based iterator via `iter.Pull`:

```go
func New(tokens iter.Seq[token.Token]) *Parser {
    next, stop := iter.Pull(tokens)
    p := &Parser{next: next, stop: stop}
    p.advance()
    p.advance()
    return p
}
```

The parser maintains two tokens: `cur` (current) and `peek` (lookahead). Where it must look further (`peekAt`, as to tell the block of a `peek` arm from a basket literal) it reads ahead into a small buffer.

### Precedence Levels

```go
const (
    precNone  = iota
    precCatch // ~>
    precOr    // ||
    precAnd   // &&
    precEq    // == !=
    precCmp   // < > <= >=
    precPipe  // |=|
    precAdd   // + -
    precMul   // * / %
    precUnary // ! -
    precCall  // () []
)
```

### Expression Parsing

The core of Pratt parsing:

```go
func (p *Parser) parseExpr(minPrec int) ast.Expr {
    left := p.parsePostfix(p.parsePrefix())
    for {
        p.continueAcrossPipeLine(minPrec)
        prec := p.infixPrec(p.cur.Type)
        if prec <= minPrec {
            break
        }
        left = p.parseInfix(left, prec)  // Parse infix (binary, pipe, catch)
    }
    return left
}
```

Prefix parsers handle: literals, identifiers, `self`, unary operators, lambdas, lists, maps, match expressions, and grouped expressions `(...)`.

`parsePostfix` applies trailing index suffixes `[...]`. Calls `(...)` and member access `.name` are read by the prefix parser for identifiers (`parseIdentOrCall`), so they bind tighter than any infix operator.

Infix parsers handle: binary operators, pipe `|=|`, and catch `~>`. The postfix `?` is read with the other postfix forms, so it binds tighter than any operator.

### Statement Parsing

`parseStmt()` dispatches on the current token type:

| Token | Parser |
|-------|--------|
| `NYAN` | `parseVarStmt` |
| `MEOW` | `parseFuncStmt` |
| `TRILL` | `parsePureFuncStmt` |
| `BRING` | `parseReturnStmt` |
| `SNIFF` | `parseIfStmt` |
| `PURR` | `parsePurrStmt` |
| `BOLT` | inline — `ast.BoltStmt` |
| `SLINK` | inline — `ast.SlinkStmt` |
| `NAB` | `parseFetchStmt` |
| `KITTY` | `parseKittyStmt` |
| `BREED` | `parseBreedStmt` |
| `COLLAR` | `parseCollarStmt` |
| `POSE` | `parseTrickStmt` |
| `GROOM` | `parseLearnStmt` |
| other | `parseExprStmtOrAssign` |

### Newline Handling

Newlines are significant as statement terminators. The parser skips consecutive newlines and comments between statements via `skipNewlines()`. Inside a list literal `[...]` or a map literal `{...}`, newlines after the opening bracket, after each comma, and before the closing bracket are skipped, so those literals can be written down the page. An argument list `(...)` does not skip newlines.

One operator may lead a line. `continueAcrossPipeLine` drops a newline whose very next token is `|=|`, so a chain can be written a stage per line:

```meow
[1, 2, 3]
  |=| picky(even)
  |=| nya
```

The rule reaches exactly one token past the newline, so a blank line or a comment between two stages still ends the statement — and a `|=|` left at the head of a line then reports that directly rather than as "unexpected token".

## AST (`pkg/ast/`)

### Node Hierarchy

```mermaid
classDiagram
    class Node {
        <<interface>>
    }
    class Expr {
        <<interface>>
        produces a value
    }
    class Stmt {
        <<interface>>
        performs an action
    }
    class Pattern {
        <<interface>>
        for pattern matching
    }
    class TypeExpr {
        <<interface>>
        type annotations
    }

    Node <|-- Expr
    Node <|-- Stmt
    Node <|-- Pattern
    Node <|-- TypeExpr

    Expr <|-- IntLit
    Expr <|-- FloatLit
    Expr <|-- StringLit
    Expr <|-- BoolLit
    Expr <|-- UnitLit
    Expr <|-- Ident
    Expr <|-- UnaryExpr
    Expr <|-- BinaryExpr
    Expr <|-- CallExpr
    Expr <|-- LambdaExpr
    Expr <|-- ListLit
    Expr <|-- MapLit
    Expr <|-- IndexExpr
    Expr <|-- PipeExpr
    Expr <|-- CatchExpr
    Expr <|-- MatchExpr
    Expr <|-- MemberExpr
    Expr <|-- SelfExpr

    Stmt <|-- VarStmt
    Stmt <|-- FuncStmt
    Stmt <|-- ReturnStmt
    Stmt <|-- IfStmt
    Stmt <|-- FetchStmt
    Stmt <|-- KittyStmt
    Stmt <|-- BreedStmt
    Stmt <|-- CollarStmt
    Stmt <|-- TrickStmt
    Stmt <|-- LearnStmt
    Stmt <|-- ExprStmt

    Pattern <|-- LiteralPattern
    Pattern <|-- RangePattern
    Pattern <|-- WildcardPattern

    TypeExpr <|-- BasicType
    TypeExpr <|-- NamedType
```

### Key Nodes

- **PipeExpr**: `Left |=| Right` — desugared to a function call in codegen
- **CatchExpr**: `Left ~> Right` or `Left ~> err { ... }` (Whisker: `catch`) — a default value in `Right`, or a handler lambda in `Handler`; generated as `meow.Recover` or `meow.RecoverWith`
- **TryExpr**: `X?` — the value of `X`, or, when `X` holds a failure, a return of that failure from the enclosing function; lowered to statements by `pkg/codegen/try.go`
- **KittyStmt**: Defines struct types; collected before code generation so constructors can be generated

## Type Checker (`pkg/checker/`)

### Pre-Passes, Then Checking

`Check` walks the top-level statements five times before it checks anything:

1. **Top-level names**: Records the name of every top-level `nyan` binding, so a function written above a binding it reads can still name it
2. **Imports**: Records each `nab` under its effective name and reports two imports claiming the same name
3. **Declaration registration**: Registers `breed`, `collar`, `kitty` and `pose` names as placeholders whose underlying type is still `AnyType`, and records each top-level `meow` signature in `FuncTypes`
4. **Collisions**: Reports a top-level definition that shadows an imported package
5. **Underlying types**: Now that every name exists, resolves what each `breed`, `collar`, `kitty` and `pose` actually stands for, so a declaration may refer forward to one written below it. A fixup follows, replacing a snapshot taken before the type it wrapped had itself been resolved — `breed A = B` resolved ahead of `breed B = int` holds a stale `B`

Only then does the third pass check the statements: verifying type annotations, checking calls, and recording every expression's type in `ExprTypes`.

### TypeInfo

The checker produces a `TypeInfo` struct passed to codegen (and, on the other path, to the interpreter):

```go
type TypeInfo struct {
    ExprTypes   map[ast.Expr]types.Type
    VarTypes    map[string]types.Type
    FuncTypes   map[string]types.FuncType
    KittyTypes  map[string]types.KittyType
    AliasTypes  map[string]types.AliasType
    CollarTypes map[string]types.CollarType
    TrickTypes  map[string]types.TrickType
    LearnImpls  map[string]map[string]types.FuncType // typeName → methodName → FuncType
    ImportNames map[string]string                    // effective name → package path
    FuncRefs    map[*ast.Ident]bool
}
```

`FuncRefs` records the identifier occurrences that reach a top-level function declaration rather than a local that took the name over. Which declaration a name reaches is settled in the scope it was written in and cannot be recovered from its type, so codegen reads the answer from here.

`TailCalls` records the `bring f(...)` statements of a top-level function `f` that call `f` itself with every argument, where the name still reaches `f` (it is in `FuncRefs`). Only the function's own statements are looked at, through `sniff` blocks, never a lambda or a nested `meow`. Both backends read it to run those calls without growing the stack; see [Self Tail Calls](#self-tail-calls).

### Gradual Typing

The type system is gradual, but the gradualness is not "annotate whatever you like". A `meow` function is required to annotate every parameter:

```go
for _, p := range fn.Params {
    if p.TypeAnn == nil {
        c.addError(fn.Token.Pos, "Parameter %q of function %s must have a type annotation", p.Name, fn.Name)
    }
}
```

and to annotate its return type whenever its body contains a `bring`. Once it declares a return type, it must return on every path. The same rule holds for `groom` methods.

What stays gradual is everything else:

- `nyan` takes its type from the value bound to it when no annotation is written
- `paw` lambdas annotate nothing: unannotated parameters are `AnyType`, and the result type is inferred from the body (a block body with no trailing expression stays open, since `bring` may return from anywhere in it)
- The annotation you choose may itself be imprecise. `litter` is `ListType{Elem: AnyType}` and `basket` is `MapType{Val: AnyType}` — annotated, but saying nothing about what is inside

`AnyType` represents a dynamically-typed value, and `types.IsAny` is what the checker consults before comparing two types: a comparison with `AnyType` on either side is skipped rather than failed.

### Result Types and Failure

A function that can fail declares it: `int | furball` (Whisker `int | error`) is parsed into an `ast.ResultType`, and `furball` alone stays a `BasicType`. `resolveResult` splits a declaration into what the function returns and whether it may fail, and the second part is kept in `types.FuncType.MayFail` (with `NoValue` for a function declared `furball` alone) and not in `Return`, so codegen's `isFullyTypedFuncType` and the interpreter see the same return types as before. The right of the bar is `furball` and nothing else: `int | ParseError` is refused, because the kind of a failure is a runtime matter for `peek`.

A call of such a function has the type `types.ResultType{Value}`: either the value or a failure. The checker lets a result be bound, stored in a list or basket and passed as an argument, and refuses to use it as the value it may hold (an operand, a condition, an index, a builtin's argument) until it is handled. The two forms that handle it are checked in `inferTry` and `inferCatch`:

- `x?` needs an enclosing function that may fail (a function with no declared type, a lambda and the top level also count, and there it ends the run), and an operand that can fail. The checker's `lazy` counter is above zero while it checks a part that may not run (the right of `&&`/`||`, the default of a catch, an arm of a match), and a `?` there is refused: codegen lowers `?` by hoisting, which would run it whether or not that part was reached.
- `x ~> ...` needs a left side that can fail; `rejectCatchOfNonFailing` refuses one known not to be a result.

Results from outside are typed the same way: `to_int` and `fluff` of text, `file.snoop` and `file.stalk`, every `http` call (`stdPackageResult`), and a Go function that returns an `error` when it is reached with `nab go` (typed `any` statically, since the checker cannot see into the package, but a real failure value at run time).

### The Prelude: Option and Result

The shared AST, the checker and the runtime know these two sums by the names `Option`, `Result`, `Some`, `None`, `Ok` and `Err`. Whisker writes them so. meow reserves a word for each (`hunt`, `landing`, `caught`, `missed`, `landed`, `tumbled`; tokens `TYPE_OPTION`, `TYPE_RESULT`, `SOME`, `NONE`, `OK`, `ERR`), and `parser.Parser.read` turns each into the shared name before anything else sees it, so every position (type, construction, pattern) works with no other change. The old PascalCase spellings are a parse error in meow unless the program declares the name itself. Messages and printed values go back to meow's words through the dialect's `terms` (`Checker.term`, `meowrt.Word`); a program's own `Option` or `Result` keeps its own names (`meowrt.NewOwnVariant`).

`Option[T]` and `Result[T, E]` are declared by `pkg/prelude`, which builds the two `ast.KittyStmt`s (flagged `Prelude`) by hand, so one declaration serves both dialects. `Checker.Check` calls `prelude.Inject` first, which puts them before the program's statements and leaves out any whose name, or whose variant names, the program declares itself (a program's own `Option` wins). From there they are sum kitties like any other: the checker registers them, codegen and the interpreter collect their variants from the same statements, and a sum has no Go definition, so nothing is emitted. `head` and `stalk` build `Some`/`None` in `runtime/meowrt/option.go`, and their generic signatures in `genericBuiltins` return `Option[A]`.

`Result[T, furball]` is the one place the prelude is not an ordinary sum: the checker resolves it to `types.ResultType` (`failureResult`), so it is the type `T | furball`, whose failures keep the representation of a `*Furball`. Two rewrites and one pattern flag carry that through. `checkReturnStmt` calls `returnFailureForm`, which rewrites `bring Ok(v)` to `bring v` and `bring Err(e)` to `bring hiss(e)` in a function declared to fail (the same kind of tree rewrite `failWith` does), so codegen, the interpreter, `verify` and `export lean` see only what they already knew. A `peek` that names `Ok` or `Err` is inferred without refusing a result as its subject, and `checkFailurePattern` sets `ast.ConstructorPattern.Failure` on the pattern; codegen and the interpreter then test `meow.MatchOk` / `meow.MatchErr` (not a failure / a failure) and bind the subject itself, rather than `MatchConstructor` and a field. The coverage check (`columnConstructors`) gives a result the two constructors `Ok` and `Err`. A `Result` with any other error type is never rewritten and is matched like any sum; `?` on one is refused in `inferTry`.

### Defects

A failure that is the program's own mistake is not a `Furball`. `meowrt.Defect(format, args...)` panics with a `*Violation` of kind `KindDefect`, the same type that carries a broken `beg` or `vow`, and the same machinery reports it: `RunMain` prints it and exits with status 3, the test runner fails the test and runs the next, `RunSafe` in the interpreter answers with a `ViolationError`, and the playground shows it. Nothing in `Recover`/`RecoverWith` looks at one, which is why `~>` cannot take it. The defects are a broken contract, an operation that cannot be done (a zero divisor, an index out of range, recursion that is too deep), a builtin or library call made wrongly, a failure used as something it is not, and an unbound name. A failed assertion is a third kind: `AssertionFailure` fails the test it is in and ends a program with status 1.

### Scope Stack

Variables are tracked in a scope stack. Function bodies push a new scope containing the parameters. The checker resolves variable references by walking up the scope chain.

## Codegen (`pkg/codegen/`)

### Value Boxing

In untyped mode, all values are boxed as `meow.Value`:

| Meow | Generated Go |
|------|-------------|
| `42` | `meow.NewInt(42)` |
| `3.14` | `meow.NewFloat(3.14)` |
| `"hello"` | `meow.NewString("hello")` |
| `yarn` | `meow.NewBool(true)` |
| `()` | `meow.NewUnit()` |
| `[1, 2]` | `meow.NewList(meow.NewInt(1), meow.NewInt(2))` |

### Typed Code Generation

Being annotated is not enough to leave the boxed path. Codegen generates native Go only for the types that have a native Go counterpart, which `isNativeType` decides:

```go
func isNativeType(t types.Type) bool {
    switch t.(type) {
    case types.IntType, types.ByteType, types.FloatType, types.StringType, types.BoolType:
        return true
    case types.AliasType:
        return isNativeType(types.Unwrap(t))
    }
    return false
}
```

| Meow Type | Go Type |
|-----------|---------|
| `int` | `int64` |
| `byte` | `byte` |
| `float` | `float64` |
| `string` | `string` |
| `bool` | `bool` |
| a `breed` alias | whatever it unwraps to |

Everything else — `litter`, `basket`, `furball`, a `kitty`, a `collar`, and of course an unannotated parameter — is `meow.Value`.

`isFullyTypedFuncType` then applies that test to a whole signature: the return type and *every* parameter must be native. One `litter` parameter puts the entire function back on the boxed path, return type included:

```meow
meow total(xs litter) int { len(xs) }
```

```go
func total(xs meow.Value) meow.Value { ... }
```

The gate applies to top-level functions only. A `meow` written inside another is emitted by `genNestedFunc` as a `meow.NewFuncWithArity` closure, boxed like a lambda's body however it is annotated, so it can read the enclosing function's parameters through the same boxing an ordinary runtime call gets.

When a signature does pass, the typed path avoids boxing overhead:

```meow
meow add(a int, b int) int { a + b }
```

Generates:

```go
func add(a int64, b int64) int64 {
    __caller := meow.Where()
    _ = __caller
    meow.Here("add.nyan:2:3")
    return meow.Returning(__caller, (a + b))
}
```

(`Where`/`Here`/`Returning` are the position bookkeeping that lets a failure report the line it happened on; both backends make the same note in the same place.)

When typed functions are called from untyped contexts, values are unboxed at call sites (`unboxToNative` → `meow.AsInt`, `meow.AsString`, …) and re-boxed for the return value (`boxNativeCall` → `meow.NewInt`, …).

### Stdlib Import Resolution

The `stdPackages` map defines available packages:

```go
var stdPackages = map[string]string{
    "clock":   "github.com/135yshr/meow/runtime/clock",
    "env":     "github.com/135yshr/meow/runtime/env",
    "file":    "github.com/135yshr/meow/runtime/file",
    "http":    "github.com/135yshr/meow/runtime/http",
    "json":    "github.com/135yshr/meow/runtime/json",
    "random":  "github.com/135yshr/meow/runtime/random",
    "testing": "github.com/135yshr/meow/runtime/testing",
}
```

`nab "file"` registers the import, and member calls like `file.snoop(x)` are generated as `meow_file.Snoop(x)` — the function name is capitalized by `capitalizeFirst`.

`nab go "path"` is a separate map (`goImports`). It imports a Go package into the program being built, under a `go_` prefix rather than `meow_`, and its members go through the bridge in `runtime/meowrt/bridge.go`: `pkg.Thing` becomes `meow.FromGo(go_pkg.Thing)`, and `pkg.do(x)` becomes `meow.CallGo("pkg.do", go_pkg.Do, x)`.

### Pipe Desugaring

The pipe `|=|` is desugared to a function call:

```meow
x |=| f(y)    →    f(x, y)
x |=| f       →    f(x)
```

### Catch and Try

The catch `~>` is generated as `meow.Recover` when it has a default value and as `meow.RecoverWith` when it has a handler block. There is no `recover` and no closure around the left side: it is an ordinary value by then.

```meow
expr ~> fallback
```

Becomes:

```go
meow.Recover(<expr>, <fallback>)
```

and

```meow
expr ~> err { ... }
```

Becomes:

```go
meow.RecoverWith(<expr>, <the handler, generated as a lambda of one parameter>)
```

`Recover` returns the fallback as it stands, even when it is a function; `RecoverWith` calls the handler with the failure. Both return the left side as it is when it is not a `Furball`. The interpreter makes the same two calls.

`x?` cannot be written as an expression in Go, since it has to return from the function that holds it. `hoistTries` in `pkg/codegen/try.go` writes the statement that holds a `?` as the steps it is made of: each `?` is worked out first into a name of its own, followed by `if __f, __ok := meow.AsFurball(...); __ok { return __f }`, and then the statement reads the names. A sibling evaluated before a `?` that could do something is spilled to a name too, so it still runs first. The interpreter evaluates the operand and, when it is a `Furball`, panics with `returnSignal` carrying it, as `bring` would.

### Self Tail Calls

A function with any statement in `TailCalls` is generated as a loop. Its Go parameters are renamed `__tail_<name>`, and each turn of a labelled `for` binds the Meow names afresh from them, so a lambda made on one turn captures that turn's values:

```go
func count(__tail_n int64, __tail_acc int64) int64 {
	__caller := meow.Where()
	_ = __caller
__meow_tail:
	for {
		n := __tail_n
		acc := __tail_acc
		// ... the body ...
		__tail_n, __tail_acc = (n - int64(1)), (acc + int64(1)) // bring count(n - 1, acc + 1)
		continue __meow_tail
	}
}
```

The tail call evaluates every argument before assigning any, as a call binds them, and the label keeps the `continue` aimed at the function's own loop, wherever in the body it is written. A native-typed body that can run off its end leaves the loop with `break __meow_tail`, so Go still reports the missing return rather than looping forever.

In the interpreter, a statement in `TailCalls` evaluates its arguments and raises a `tailCallSignal`, which `callUserFunc` answers by running the body again with them in a fresh environment, without counting another level of depth.

### Kitty (Struct) Handling

Kitty definitions are collected in a pre-pass (`collectKittyDefs`). They don't generate Go struct types — instead, they use the runtime `Kitty` value with dynamic field lookup:

```meow
Cat("Nyantyu", 3)
```

Generates:

```go
meow.NewKitty("Cat", []string{"name", "age"}, meow.NewString("Nyantyu"), meow.NewInt(3))
```

Field access `cat.name` generates `meow.GetMember(cat, "name")`, which resolves a field on a `Kitty`, a `groom` method registered for its type, or a member of a value held from Go — whichever the receiver turns out to be. A `Furball` receiver is returned unchanged, so a failure earlier in a chain is the answer to the whole chain.

### Test Mode

In test mode (`GenerateTest`), the codegen:
1. Auto-imports the testing package
2. Collects the functions with the dialect's `Test` prefix (`test_`) and wraps them with `meow_testing.Run()`
3. Collects the functions with the dialect's `Output` prefix (`catwalk_` in meow, `example` in Whisker) and wraps them with `meow_testing.Catwalk()`; a function with a prefix the dialect retired (Whisker's `catwalk_`) is refused with a rename instead
4. Collects the functions with the dialect's `Prop` prefix (`prop_`) and wraps them with `meow_testing.Prop()`, with the `seed(...)` examples of each (`pkg/codegen/prop.go`)
5. Wraps each pure function (one not marked `pounce`) that has a `vow`, at least one parameter and only parameters of types that can be generated, and is defined in the source file under test, with `meow_testing.ContractProp()` (`pkg/codegen/contractprop.go`); any other function is left alone, without a message
6. Appends `meow_testing.Report()` at the end of `main()`

The prefixes are `dialect.Prefixes`, set on the generator with `SetDialect`; no prefix is written into codegen, the compiler or the CLI as a string. The expected output of an `Output` function comes from its `Output:` comment block, which `codegen.ExtractOutputs` reads from the token stream with the dialect's prefix and line comment before parsing; the runtime's own names (`testing.Catwalk`) are internal and the same in every dialect.

## Contracts, Properties and Proofs

A function may carry `beg` and `vow` clauses between its signature and its body (`requires` and `ensures` in Whisker). The clauses are kept in `FuncStmt.Requires` and `FuncStmt.Ensures`, and `prey` (`result`) is an `ast.ResultExpr`. Four stages read them.

### Checking (`pkg/checker/`)

`checkContracts` checks each clause as a `bool` expression in the scope of the parameters, with the returned value bound under a name the lexer cannot produce, so that a parameter called `result` cannot hide it: a function with a `vow` and a parameter of that name is refused, with a message that asks for the parameter to be renamed. A clause is a pure place: it may call any function without effects, and nothing that has them (the effect rules live in `pkg/checker/effects.go`).

### Run-time checks (`pkg/codegen/contract.go`, `pkg/interpreter/`)

`genContractedFunc` moves the body into `__meow_body_<name>`, and the function itself checks every `beg` on the way in, calls the body, binds the result to `__result`, and checks every `vow` on the way out. A violation is a defect, not an error, so it is not a Furball: the check calls `meowrt.Violated`, which panics with a `*meowrt.Violation` (kind `beg` or `vow`, the function, the clause, the names the clause mentions with their values, and the position). The panic is the same in boxed and native-typed functions, and in the interpreter. Everything that recovers a panic passes it on: `Gag` (so `~>`, `catch`, `gag` and `try` cannot catch it) and the reflection bridge of `nab go`. What stops at it is `RunMain`, which writes `Violation.Report()` to standard error and ends with status 3 (`meowrt.ExitContract`; 2 is the Go runtime's own status for an unrecovered panic, so it is left alone); `testing.Run`, `Catwalk` and `callProp`, which fail the test or the property with the report and go on; `testing.Betray`, which returns the report as a kitty; and `Interpreter.RunSafe`, which answers a `*ViolationError` and sets `ExitCode` to 3. A fuzz target meets it in a deferred `recover` the generator writes, and fails the case.

A `beg` reports the call that broke it, so the caller says where it is: a call by name of a function that has a `beg` wraps its last argument in `meow.Site(pos, arg)`, which runs after every argument is worked out and just before the function is entered, and the function reads it first of all with `meow.TakeSite` (the interpreter calls `meow.NoteSite` in `evalCall`). A pipe into a named function is marked the same way, at the name after the pipe. A call with no such mark, one made by value or a method call, reports `meow.Where()`, the statement it was made from. A `vow` reports `FuncStmt.Pos()`. The clause is `ast.ExprStringIn(e, resultWord)` with the dialect's word for the returned value (`prey` or `result`), and the values are those of the names `ast.ClauseNames` finds in it that are parameters, plus the returned value for a `vow`. The text is in the runtime's voice: the dialect's `Yowl!` term says `contract violated:` in Whisker, and meow's own words are the default.

A function with a contract is not turned into a loop by the self tail call rewrite, because its `vow` has to see each result. The interpreter does the same in `checkRequires` and `checkEnsures`, so the playground agrees.

### Property tests (`pkg/codegen/prop.go`, `runtime/testing/`)

A `prop_` function is collected in test mode and run by `testing.Prop` on generated inputs: `gen.go` produces the edge values of a type first and random values after them, and `shrink.go` shrinks a failing input one argument at a time in at most 1,000 steps. `compiler.propEnv` hands the seed and the count of `-seed` and `-prop-count` to the test binary as `MEOW_PROP_SEED` and `MEOW_PROP_COUNT`; a failure always prints the seed, so a run can be replayed. A `seed(...)` example is worked out before the body, so the codegen refuses one that names a parameter or a name the body binds at its top level.

### Proofs (`pkg/verify/`, `pkg/leanexport/`)

`verify.Translate` turns a pure function into SMT-LIB over fixed-width bit vectors (`QF_BV`), so that overflow wraps as it does in the program. A function yields one obligation for each `vow`, one for each divisor that must not be zero, and one for each call whose `beg` must hold; an `if` becomes an `ite` and a join of two paths a constant defined on the paths that reach it. A call to another pure function is not inlined: its contract stands in for its body. `verify.Run` hands each script to z3 and answers `proved`, `counterexample`, `unknown` or `skipped` (the function uses a loop, a float, a string or another type outside the translation). Because a proof rests on the contracts of the functions it calls, `internal/cli/verify.go` does not report a function as proved while one it relies on is not.

`leanexport.Export` writes the same functions as Lean 4: a `def` for each, ordered after what it calls (functions that call each other go in a `mutual` block), and a theorem `f_ensures_N` for each `vow`, with the `beg` clauses as hypotheses and `sorry` for the proof. Where Lean and Meow differ (division by zero is `0` in Lean) the file says so at the top. Both packages read the checked AST and never run the program.

## Compiler Orchestration (`compiler/`)

The `Compiler` struct ties the pipeline together:

```go
func (c *Compiler) CompileToGo(source, filename string) (string, error) {
    l := lexer.New(source, filename)
    p := parser.New(l.Tokens())
    prog, errs := p.Parse()
    // ... error handling ...
    ch := checker.New()
    typeInfo, typeErrs := ch.Check(prog)
    // ... error handling ...
    gen := codegen.New()
    gen.SetTypeInfo(typeInfo)
    raw, err := gen.Generate(prog)
    // ...
    formatted, err := format.Source([]byte(raw))
    if err != nil {
        // If formatting fails, return raw code for debugging
        return raw, nil
    }
    return string(formatted), nil
}
```

`CompileTestToGo`, `CompileFuzzToGo` and `RunMutationTest` follow the same shape with a different `codegen` entry point; each lexes the source again rather than reusing a spent iterator.

For `Build` and `Run`, the compiler:
1. Creates a temporary directory
2. Writes a `go.mod` and `main.go` with the generated code
3. Fetches the versions any `nab go` pinned, then runs `go mod tidy`
4. Runs `go build` in the temp directory
5. Copies or executes the resulting binary

## Runtime (`runtime/meowrt/`)

### Value Interface

All Meow values implement:

```go
type Value interface {
    Type() string     // "Int", "Float", "String", "Bool", etc.
    String() string   // String representation
    IsTruthy() bool   // read by judge/refuse and contract clauses; conditions use Cond
}
```

### Concrete Types

- `Int` — wraps `int64`
- `Byte` — wraps `byte`
- `Float` — wraps `float64`
- `String` — wraps `string`
- `Bool` — wraps `bool`
- `UnitValue` — the unit value, printed as `()`
- `Func` — wraps a Go function `func(args ...Value) Value`, with an `Arity` (`-1` = variadic, no currying)
- `Furball` — a failure: `Message string`, and for a structured error the value it carries
- `List` — wraps `[]Value` with helper methods
- `Map` — wraps `map[string]Value`
- `Kitty` — dynamic struct with `TypeName`, `FieldNames`, `Fields map[string]Value`
- `Opaque` — a Go value Meow has no shape for, carried so it can be passed back into the next call

`List` and `Map` also embed `origin`, remembering the Go value they were read out of, so a record read field by field is still passable whole.

### Operator Dispatch

Operators in `operators.go` use type switches to dispatch on operand types. All arithmetic requires same-type operands. Each operator first calls `propagate`, which returns the first `Furball` among its arguments, so a failure short-circuits without a panic. A type mismatch returns a new `Furball`:

```go
return &Furball{Message: fmt.Sprintf("Hiss! Cannot add %s and %s, nya~", a.Type(), b.Type())}
```

### Error Convention

A failure is a **value**: a `*Furball` whose `Message` reads `"Hiss! <message>, nya~"`. It is returned like any other value, stored, put in a list and passed, and nothing happens to it until `?` passes it on or `~>` handles it. A function declared to fail returns it; a typed function that may fail keeps its result boxed (`isResultTyped`) so the failure has somewhere to go.

An operator or builtin handed a `Furball` where it needs a value does not carry it along: that is the program using something it had not handled, and it is a defect (`refuseFailure`). The same goes for the other mistakes in the list under [Defects](#defects): they call `meowrt.Defect`, which panics, and nothing but the top level, the test runner and `RunSafe` recovers.

- `AsInt`, `AsString` and the rest of the unboxing helpers panic with a defect rather than hand back a silent zero on the native path
- `callAndRecover` (the bridge into Go) re-panics a `*Violation`, an `AssertionFailure` and a `ScramSignal` and turns any other panic of the Go function into a defect; a Go `error` return becomes a `Furball` result
- `ScramSignal` is deliberately re-raised — a program asking to end is not a failure to be caught

Test assertion failures are `meowrt.AssertionFailure` panics, built by `assertionFailure` and inspected by `Run`: they fail the test and cannot be caught.

### Method Registry

`tricks.go` maintains a package-level method registry for `groom` method dispatch:

```go
var (
    methodRegistry   = map[string]map[string]func(...Value) Value{}
    methodRegistryMu sync.RWMutex
)
```

- `RegisterMethod(typeName, methodName, fn)` — registers a method
- `LookupMethod(typeName, methodName)` — looks up a method
- `DispatchMethod(obj, methodName, args...)` — calls a method on a `Kitty` value
- `ClearMethods()` — clears all registered methods (used by the interpreter between runs)

## Interpreter (`pkg/interpreter/`)

The interpreter provides an alternative execution path that walks the AST directly, without generating Go source or invoking `go build`. It is used by the WASM-based Playground to run `.nyan` code in the browser.

### Why an Interpreter?

The compiler pipeline requires `go build`, which cannot run in a browser. The interpreter reuses the existing Lexer, Parser, Checker, and `runtime/meowrt` packages, replacing only the Codegen + `go build` step with direct AST evaluation.

### Architecture

```go
type Interpreter struct {
    globals    *Environment      // top-level scope
    typeInfo   *checker.TypeInfo // optional type info from checker
    output     io.Writer         // nya() output destination
    kittyDefs  map[string]*ast.KittyStmt
    collarDefs map[string]*ast.CollarStmt
    funcDefs   map[string]*ast.FuncStmt
    stepCount  int64
    stepLimit  int64             // infinite loop protection (default 10M)
    exitCode   int               // the status scram asked to end with
}
```

### Environment (Scope Chain)

Variable bindings are managed by a linked list of `Environment` scopes:

```go
type Environment struct {
    vars   map[string]meowrt.Value
    parent *Environment
}
```

- `Define(name, val)` — bind in current scope
- `Set(name, val)` — update existing binding (walks up chain, panics if not found)
- `Get(name)` — lookup (walks up chain, panics if not found)
- `Has(name)` — report whether the chain defines the name
- `Child()` — create child scope

### Two-Pass Execution

Like the codegen, the interpreter uses a two-pass approach:

1. **Pass 1 (Declaration collection)**: Records `KittyStmt` and `CollarStmt` definitions, registers `FuncStmt` in the globals, and installs `LearnStmt` methods in the registry. `BreedStmt` and `TrickStmt` are type-level and need nothing at runtime
2. **Pass 2 (Execution)**: Runs all other top-level statements sequentially

`Run` also calls `meowrt.ClearMethods()` and resets the step count, the exit code and the recorded position first, since the playground runs one program after another in the same process.

### Return Signal

`bring` (return) is implemented via `panic(returnSignal{Value: val})`. Each function call wraps its body in a `defer/recover` block that catches `returnSignal` and extracts the return value. Other panics (e.g., `Hiss!` errors) propagate normally.

### Output Capture

`meowrt.Nya` writes to `fmt.Print` (stdout), which cannot be captured in the interpreter. Instead, the interpreter implements its own `builtinNya` that writes to `interp.output` (`io.Writer`). The logic is identical to `meowrt.Nya`.

### Step Limit

To prevent infinite loops (critical in the browser), every call to `evalExpr` and `execStmt` increments a step counter. When `stepLimit` is exceeded, a `stepLimitExceeded` panic is raised and caught by `RunSafe`.

### Runtime Reuse

The interpreter reuses `runtime/meowrt` extensively:

| Category | Reused Functions |
|----------|-----------------|
| Values | `NewInt`, `NewFloat`, `NewString`, `NewBool`, `NewUnit`, `NewFunc`, `NewList`, `NewMap`, `NewKitty` |
| Operators | `Add`, `Sub`, `Mul`, `Div`, `Mod`, `Negate`, `Not`, `Equal`, `NotEqual`, `LessThan`, `GreaterThan`, `LessEqual`, `GreaterEqual` |
| Builtins | `Hiss`, `Recover`, `RecoverWith`, `AsFurball`, `Defect`, `ToInt`, `ToFloat`, `ToString`, `Len`, `Call` |
| Lists | `Lick`, `Picky`, `Curl`, `Head`, `Tail`, `Append` |
| Methods | `RegisterMethod`, `LookupMethod`, `DispatchMethod`, `ClearMethods` |
| Matching | `MatchValue`, `MatchRange` |

### Limitations

- `nab` is not supported in either form. Meow's own packages want OS-level APIs the browser does not have, and `nab go` wants a Go toolchain, which the browser does not have either. Reaching one raises `Hiss! nab "..." is not supported in the playground, nya~`, naming the import the way the program wrote it
- Method registry is global — `ClearMethods()` is called at the start of each `Run` to avoid accumulation across invocations

## WASM Playground (`cmd/playground/`, `playground/`)

The Playground compiles the interpreter pipeline to WebAssembly, allowing `.nyan` code to run in the browser.

### WASM Entry Point (`cmd/playground/main_wasm.go`)

Exports a single JavaScript function `runMeow(source)` that:
1. Lexes and parses the source
2. Runs the checker
3. Executes via the interpreter
4. Returns a JSON string `{output, error}`

Build: `GOOS=js GOARCH=wasm go build -o playground/meow.wasm ./cmd/playground/`

### Frontend (`playground/`)

| File | Purpose |
|------|---------|
| `index.html` | Editor, Run button, output panel, example selector |
| `style.css` | Dark theme with cat-themed accents |
| `app.js` | WASM loading, `runMeow()` invocation, Ctrl+Enter shortcut |
| `examples.js` | Sample programs (Hello World, Fibonacci, FizzBuzz, etc.) |
| `consent.css`, `consent.js` | Analytics consent banner; analytics stay denied until accepted |
| `wasm_exec.js` | Go WASM runtime (copied from `$(go env GOROOT)/lib/wasm/wasm_exec.js`) |
| `meow.wasm` | Compiled WASM binary, built by `make wasm` |
