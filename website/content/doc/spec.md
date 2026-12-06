---
title: "Meow Programming Language Specification: Syntax, Types, Functions, and Pattern Matching"
description: "The official Meow Programming Language specification covering .nyan syntax, types, functions, control flow, pattern matching, and standard behavior."
weight: 1
---

This document defines the syntax and semantics of the Meow Programming Language.

Meow is a cat-themed programming language that transpiles to Go. Source files use the `.nyan` extension and are encoded in UTF-8.

## Notation

This specification uses Extended Backus-Naur Form (EBNF) for grammar productions:

```ebnf
Production  = name "=" Expression "." .
Expression  = Term { "|" Term } .
Term        = Factor { Factor } .
Factor      = name | literal | "(" Expression ")" | "[" Expression "]" | "{" Expression "}" .
```

- `[ ... ]` denotes optional (0 or 1).
- `{ ... }` denotes repetition (0 or more).
- `" ... "` denotes terminal symbols.

## Source Code Representation

Source code is UTF-8 encoded text in `.nyan` files. Newlines serve as statement terminators (semicolons are not used); the one exception is a line beginning with `|=|`, which continues the expression on the line above — see [Pipe Expression](#pipe-expression). The compiler processes a single `.nyan` file at a time.

## Lexical Elements

### Comments

Two forms of comments:

```ebnf
LineComment  = "#" { any_char } newline .
BlockComment = "-~" { any_char } "~-" .
```

Line comments start with `#` and extend to the end of the line. Block comments start with `-~` and end with `~-`, and may span multiple lines. Comments are treated as whitespace by the parser.

### Keywords

The following 26 identifiers are reserved as keywords:

```ebnf
keyword = "nyan"   | "meow"  | "bring"    | "sniff" | "scratch"
        | "paw"    | "nya"   | "lick"     | "picky" | "curl"
        | "peek"   | "hiss"  | "nab"      | "flaunt"
        | "yarn"   | "hairball" | "kitty" | "breed"
        | "collar" | "pose"  | "groom"    | "self"  | "pounce"
        | "beg"    | "vow"   | "prey" .
```

`flaunt` is reserved for a future export form and has no meaning yet; using it is a syntax error.

`purr`, `bolt` and `slink` are reserved too, but only so that the parser can refuse them: the loop forms were removed, and writing one is a syntax error that names the functions to iterate with instead. They have no other meaning.

`catnap` is reserved for the same reason. It was the nil literal; there is no nil now, and writing `catnap` is a syntax error that points at `missed` (a `hunt`, for a missing value) and `()` (the unit value).

`trill` is reserved for the same reason. It used to mark a function as pure; functions are pure by default now, so writing it is a syntax error that says to remove it and to mark side effects with `pounce` instead.

`beg`, `vow` and `prey` (contract clauses, see [Contracts](#contracts-beg-and-vow)) are reserved like every other keyword in Meow: Meow has no contextual keywords, so `nyan beg = 1` is a syntax error, as `nyan pounce = 1` is. A program that used one of these words as a name must rename it. (Whisker, which reserves few words, reads `requires`, `ensures` and `result` as contextual words, so `requires := 1` is still a binding there.)

### Type Keywords

The following 8 identifiers are reserved as type keywords:

```ebnf
type_keyword = "int" | "float" | "string" | "bool" | "furball" | "litter" | "basket" | "unit" .
```

### Identifiers

```ebnf
identifier = letter { letter | digit | "_" } .
letter     = "a" ... "z" | "A" ... "Z" | "_" .
digit      = "0" ... "9" .
```

Identifiers name variables, functions, types, and struct fields. By convention, all user-facing identifiers use `snake_case`.

### Integer Literals

```ebnf
int_lit = digit { digit } .
```

Integer literals are sequences of decimal digits representing 64-bit signed integers. A literal larger than `9223372036854775807` is a compile error (`9223372036854775808 overflows int`).

An `int` does not wrap around: an operation whose result does not fit in 64 bits (`+`, `-`, `*`, the negation of the smallest `int`, and the smallest `int` divided by `-1`, with `/` or `%`) is a defect, as a division by zero is, and ends the program with exit status 3.

### Float Literals

```ebnf
float_lit = digit { digit } "." digit { digit } .
```

Float literals contain a decimal point and represent 64-bit IEEE 754 floating-point numbers.

### String Literals

```ebnf
string_lit = '"' { char | escape } '"' .
escape     = "\" ( '"' | "\" | "n" | "t" | "r" ) .
```

String literals are enclosed in double quotes. Supported escape sequences: `\"`, `\\`, `\n`, `\t`, `\r`.

### Operators and Delimiters

```text
Operators:
  +    -    *    /    %
  =    ==   !=   <    >    <=   >=
  &&   ||   !
  |=|  >>   <<   ~>   ?    .    ..   =>

Delimiters:
  (    )    {    }    [    ]    ,    :    |
```

`|` is written in two places: between a function's return type and `furball`, the
word that says it may fail (see [Result Types](#result-types)), and after the
value of a [record update](#record-update-expression), `{ u | age: 21 }`. In an
expression a `|` can only be the second.

`>>` and `<<` compose functions (see [Composition Expression](#composition-expression)).
Operators associate to the left. From loosest to tightest: `~>`, `||`, `&&`,
`==` `!=`, `<` `>` `<=` `>=`, `>>` `<<`, `|=|`, `+` `-`, `*` `/` `%`, unary `!`
`-`, then calls, indexes, members and `?`.

## Types

Meow uses a gradual type system. Values are dynamically typed at runtime (boxed as `Value`), but static type annotations enable compile-time checking and optimized code generation. They are optional on variables and `paw` parameters, and required on `meow` function signatures (see [Type Annotations](#type-annotations)).

### Primitive Types

| Type | Description | Examples |
|------|-------------|---------|
| `int` | 64-bit signed integer | `42`, `-7`, `0` |
| `float` | 64-bit floating-point | `3.14`, `-0.5` |
| `string` | UTF-8 text | `"hello"`, `""` |
| `bool` | Boolean | `yarn` (true), `hairball` (false) |

### Special Types

| Type | Description |
|------|-------------|
| `furball` | Error value carrying a message string; after a `\|` in a signature, "may fail" (see [Result Types](#result-types)) |
| `unit` | The type of what has no value, with the one value `()`: an `sniff` with no `scratch`, a call of `nya` or `prowl`, a function with no declared result type. There is no `catnap`: it is reserved, and writing it is a compile error that points at `missed` (a `hunt`, for a missing value) and `()` |

### Composite Types

| Type | Description | Syntax |
|------|-------------|--------|
| `litter` | Ordered collection of values; `litter[T]` names the element type | `[1, 2, 3]` |
| `basket` | String-keyed dictionary — keys are string literals | `{"key": value}` |
| `kitty` | User-defined struct | `kitty Name { field: type }` |
| sum `kitty` | One of several variants | `kitty Shape { Circle(r: float), Dot }` |
| `hunt[T]`, `landing[T, E]` | Predeclared sum kitties (see [Prelude](#prelude)) | `caught(1)`, `landed(1)`, `tumbled("no")` |
| generic `kitty` | A struct or sum with type parameters | `kitty Option[T] { Some(value: T), None }` |
| `breed` | Type alias (transparent) | `breed Nickname = string` |
| `collar` | Newtype (nominal wrapper) | `collar UserId = int` |
| `pose` | Interface (method signatures) | `pose Showable { meow show() string }` |

A `litter` written out with one kind of thing in it is a litter of that kind,
and one written with several is a litter of anything — `[1, 2, 3]` holds ints,
`[1, "a"]` holds whatever it holds. Nothing is refused for being mixed; what
changes is only how much is known about an element before the program runs.

### Type Alias (breed)

A `breed` declaration creates a transparent alias for an existing type. The alias is fully interchangeable with the original type in all operations.

```ebnf
BreedStmt = "breed" identifier "=" TypeExpr newline .
```

```meow
breed Nickname = string
nyan name Nickname = "Nyantyu"   # string and Nickname are interchangeable
nya(name + " chan")              # string operations work directly
```

`breed` is a compile-time construct only — it leaves no trace in the generated code.

### Newtype (collar)

A `collar` declaration creates a distinct new type that wraps an existing type. Values must be constructed explicitly, and the inner value is accessed via `.value`.

```ebnf
CollarStmt = "collar" identifier "=" TypeExpr newline .
```

```meow
collar UserId = int
nyan id = UserId(42)       # constructor wraps the value
nya(id.value)              # .value unwraps it => 42
nya(id)                    # => UserId{value: 42}
```

Two `collar` types with the same underlying type are distinct:

```meow
collar Temperature = int
collar Humidity = int
nyan temp = Temperature(72)
nyan humid = Humidity(72)
# temp != humid — different collar types are never equal
```

### Type Annotations

Type annotations appear after identifiers. They are optional on variable
declarations and on `paw` parameters, where the type is inferred, and required
on `meow` function signatures: every parameter must have a type, and a function
containing `bring` must declare its return type. Grouped parameters satisfy the
requirement without repeating the type — in `meow add(a, b int)`, `a` takes the
type of the next parameter that has one.

```ebnf
TypeExpr     = type_keyword [ TypeArgs ] | identifier [ TypeArgs ] | FuncTypeExpr .
TypeArgs     = "[" TypeExpr { "," TypeExpr } "]" .
FuncTypeExpr = [ "pounce" ] "paw" "(" [ TypeExpr { "," TypeExpr } ] ")" [ ResultType ] .
ResultType   = TypeExpr [ "|" "furball" ] .
```

A function type is written the way a lambda's head is: `paw`, the parameter
types in parentheses, and the return type. It can stand anywhere a type can —
a parameter, a return type, a binding, a kitty field, a pose method, or a
`breed` — so a higher-order function can say what it takes and what it gives:

```meow
breed Pred = paw(int) bool

meow twice(f paw(int) int, x int) int { f(f(x)) }
meow adder(n int) paw(int) int { paw(x int) { x + n } }

nya(twice(adder(3), 1)) # => 7
```

The return type may be left out (`paw(string)`), and is then unknown, as a
lambda's is. A function type is satisfied by any function of the same number
of parameters whose known types agree with it; a type left unknown on either
side agrees with anything, so `paw(x) { x + 1 }` is a fine `paw(int) int`.
Calling a value of a function type checks the arguments against its parameter
types and has its return type, and a call with too few arguments is a partial
application, as it is for a `meow`.

A type can take type arguments in brackets: `litter[int]`, `basket[string]`,
`hunt[int]`, nested as in `litter[hunt[int]]`. `litter` and `basket` take one,
the type of what they hold; written bare they hold values of no known type. A
`litter[int]` fits a `litter` and the other way round, but not a
`litter[string]`. See [Generics](#generics).

A value whose type is known and is not a function cannot be called: writing
`f furball` or `f litter` for a parameter and then calling `f` is a compile
error. A kitty field of a function type is called the way a method is,
`h.run(x)`.

#### Result Types

A call of a function that can fail is a value of a *result type*: either what the function returns, or a failure. A function says that it can fail in its return type. `int | furball` is an `int` when the function succeeds and a `furball` (a failure) when it does not:

```meow
meow divide(a int, b int) int | furball {
  sniff (b == 0) { hiss("division by zero") } scratch {
    a / b
  }
}
```

The right of `|` is `furball` and nothing else. The *kind* of a failure is not part of the type: a failure that carries a value of a type the program defined (see [Error Model](#error-model)) is still a `furball`, and a receiver that wants to tell kinds apart does so with `peek` on the value it carries. `int | ParseError` is a compile error that points at `int | furball`, as is a second `|`.

`furball` written alone as the return type, `meow validate(x int) furball`, is a function that returns no value when it succeeds and may fail: the `int | furball` with the left side left out. It returns `()` on success, and what it gives is a statement to handle, not a value.

A result is a value like any other. It can sit in a variable, in a litter or a basket, or be passed as an argument, and nothing happens until it is handled where it is used:

```meow
nyan r = divide(10, 0)               # r holds the failure; nothing has failed yet
nyan rs = [divide(6, 3), divide(1, 0)]
nya(len(rs))                         # => 2
nya(rs[0] ~> -1, rs[1] ~> -1)        # => 2 -1
```

To use it as the `int` it may hold, handle it where it is used: `x?` passes the failure on to the caller, and `x ~> fallback` or `x ~> err { ... }` turns it into a value (see [Try Expression](#try-expression) and [Catch Expression](#catch-expression)). Using a result as an `int` without either is a compile error: `divide(10, 2) + 1` says that `divide` may fail and names the two ways to handle it. A function of no declared type is not checked: a failure that reaches an operation there is a defect (see [Defects](#defects)).

**`landing[T, furball]` is `int | furball`.** The predeclared `landing[T, E]` (see [Prelude](#prelude)) with `furball` as its error type is the type `T | furball` written another way: `meow divide(a int, b int) landing[int, furball]` declares the same function as `int | furball`, and `landing[int, furball]` may stand where a result is a parameter's, a binding's or a `kitty` field's type, which `int | furball` may not (a `|` belongs to the return type of a function). A value of that type is *not* a variant: it is the value on success, or a failure, exactly as before. `landed(v)` and `tumbled(e)` build and take it apart:

- `bring landed(v)` from a function that may fail returns `v`, and `bring tumbled(e)` fails with `e`, as `bring hiss(e)` does (an `e` that is already a `furball` is failed with again, and any other value is treated as `hiss` treats it). The same holds for a branch of a `sniff` or an arm of a `peek` that ends the function. The checker holds `v` to the type the function returns, and refuses `tumbled` of a value `hiss` could not make an error from, such as an `int`.
- `peek r { landed(v) => ..., tumbled(e) => ... }` over such a value takes the arm of `landed` when `r` is not a failure, with `v` bound to `r` itself, and the arm of `tumbled` when it is, with `e` bound to the `furball`. `landed` and `tumbled` together cover it, so the `peek` is exhaustive without a `_` arm; a guard, or one of them alone, is not enough. The subject of such a `peek` is a result and is not refused as one, as it would be anywhere else.
- `?` and `~>` work on it as on any `T | furball`.

```meow
meow parse(s string) landing[int, furball] {
  sniff (s == "") { tumbled("empty") } scratch {
    landed(len(s))
  }
}

meow show(r landing[int, furball]) string {
  peek(r) {
    landed(n) => "length " + voice(n),
    tumbled(e) => "failed: " + voice(e)
  }
}

nya(show(parse("abc"))) # => length 3
nya(show(parse(""))) # => failed: Hiss! empty
```

`landed(v)` and `tumbled(e)` are the failure form only in those two places, the `bring` of a function declared to fail and the patterns of a `peek` over a result. Anywhere else, in a binding or an argument or a function that is not declared to fail, they are the variants of an ordinary `landing` (see [Prelude](#prelude)), and are not a `T | furball`.

`lick(xs, parse)` with a function that may fail is a litter of results, one for each element, and each is handled where it is used. `picky` wants a function that gives a `bool`: a predicate that may fail is a compile error, and `curl` is the same.

A result type can be written in a function type too, where it says the same of the functions that satisfy it:

```meow
nyan f paw(string) int | furball = parse
```

Whether a function may stand where a function type is expected depends on what each says about failing. A function that can fail is accepted only where the type says it may, whether it is an argument, a binding, a returned value, a `kitty` field or the method of a `trick`. A parameter written `paw(string) int` does not take `parse`, because its caller would not know to handle a failure; declare it `paw(string) int | furball`. A function that cannot fail is accepted anywhere, including where `| furball` is written. A function with no declared return type, and a `paw` that declares none, say nothing about failing and are accepted anywhere, as the gradual typing of the rest of the language has it. A function type written with no return type at all, `paw(string)`, says the function cannot fail, so it does not take `parse` either; write `paw(string) furball` for a function that may fail and returns no value. A function value of unknown type is accepted anywhere.

The `| furball` at the end of a function type binds to that type's own result. `meow mk() paw(string) int | furball` is a function `mk` that returns a function of type `paw(string) int | furball`, one that may fail; `mk` itself cannot. There are no parentheses in a type, so a function that may fail and returns a function is written with a name for the function type, made with a `breed`:

```meow
breed Parser = paw(string) int

meow mk(ok bool) Parser | furball {
  sniff (!ok) { hiss("no parser") } scratch {
    paw(s) { 2 }
  }
}
```

A function declared with `furball` alone returns no value on success, so a call of it is a statement that has to be handled (`validate(x)?` or `validate(x) ~> ...`); it is a compile error to bind it, pass it, compute with it, put it in a litter or basket literal, use it as a condition, or `bring` it from a function that returns a value (`validate returns no value on success`). Leaving the result of any call that may fail unhandled, as a statement of its own, is a compile error too.

What a declaration obliges the checker to enforce is described under [Error Model](#error-model).

Variable declaration with type:

```ebnf
VarStmt = "nyan" identifier [ TypeExpr ] "=" Expr .
```

Function with typed parameters and return type:

```ebnf
FuncStmt = [ "pounce" ] "meow" identifier [ TypeParams ] "(" [ ParamList ] ")" [ ResultType ] Block .
ParamList = Param { "," Param } .
Param = identifier [ TypeExpr ] .
```

Go-style grouped types propagate right-to-left: in `(a, b int)`, both `a` and `b` receive type `int`.

## Expressions

### Literal Expressions

```ebnf
IntLit     = int_lit .
FloatLit   = float_lit .
StringLit  = string_lit .
BoolLit    = "yarn" | "hairball" .
UnitLit    = "(" ")" .
ListLit    = "[" [ Expr { "," Expr } [ "," ] ] "]" .
MapLit     = "{" [ MapEntry { "," MapEntry } [ "," ] ] "}" .
MapEntry   = StringLit ":" Expr .
```

### Identifier Expression

```ebnf
Ident = identifier .
```

Evaluates to the value bound to the identifier in the current scope.

### Unary Expressions

```ebnf
UnaryExpr = ( "-" | "!" ) Expr .
```

- `-` negates an `int` or `float`.
- `!` negates a `bool`. There is no [truthiness](#truthiness): any other operand
  is an error.

### Binary Expressions

```ebnf
BinaryExpr = Expr op Expr .
```

Arithmetic operators (`+`, `-`, `*`, `/`, `%`) require operands of the same type. `+` also concatenates strings.

Comparison operators (`<`, `>`, `<=`, `>=`) work on `int` and `float`.

Equality operators (`==`, `!=`) require operands of the same type — comparing
two different types, as in `1 == "one"`, is an error. One thing is excepted.

`()` is not a missing value and is not compared as one: it equals only `()`. A
value that came from Go or from JSON may be `()` where a program expected
something else, and is asked with `== ()`. A value that may be missing is an
`hunt`, and `snag(m, key)` and `head(xs)` give one.

```meow
nyan token = env.hunt("API_TOKEN")
sniff (token == ()) { bring hiss("API_TOKEN is not set") }
nyan m = {"a": "A"}
nya(snag(m, "missing"))   # => missed
```

The exception is `collar`: any two collars may be compared, even when they are
not the same collar. A collar exists to keep apart values that share an
underlying type, so asking whether a temperature is a humidity is a fair
question with a settled answer — no. Two collars of the same name compare
their underlying values; two of different names are never equal.

```meow
collar Temperature = int
collar Humidity = int

nya(Temperature(72) == Temperature(72))   # => true
nya(Temperature(72) == Humidity(72))      # => false
```

Two different `kitty` types are not excepted: comparing them is an error, as
`1 == "one"` is.

Logical operators (`&&`, `||`) take `bool` operands, give a `bool`, and use short-circuit evaluation: `&&` does not look at its right operand when the left is `hairball`, and `||` does not when the left is `yarn`. An operand that is not a `bool` is an error, or, where its type is known only when the program runs, a defect (see [Truthiness](#truthiness)).

### Call Expression

```ebnf
CallExpr = Expr "(" [ Expr { "," Expr } ] ")" .
```

Calls a function, lambda, or built-in. Also used to construct `kitty` instances by calling the type name.

Recursion depth: a compiled program recurses as deep as Go's stack allows. The
interpreter behind the playground bounds it instead of crashing: a call nested
deeper than its limit fails with `Hiss! recursion depth exceeded (N calls
deep), nya~`, which is a defect: it ends the program with exit status 3 and
nothing catches it. The limit
is 250000 calls for the interpreter by default and 10000 in the playground, so
a deeply recursive program can succeed when compiled and fail there.

A *self tail call* takes no depth at all. When a top-level function's
`bring` calls that same function with every argument, as in
`bring count(n - 1, acc + 1)`, there is nothing left for the function to do
afterwards, so both backends start the function over with the new arguments
instead of nesting a call. Such a recursion runs in constant space however
deep it goes, and is never stopped by the depth limit:

```meow
meow count(n int, acc int) int {
  sniff (n == 0) { acc } scratch {
    count(n - 1, acc + 1) # a tail call
  }
}
nya(count(10000000, 0)) # => 10000000

meow fact(n int) int {
  sniff (n <= 1) { 1 } scratch {
    n * fact(n - 1) # not a tail call: the * is still to do
  }
}
```

The arguments are worked out before the next turn begins, so
`bring gcd(b, a % b)` swaps as a call would, and a lambda made on one turn keeps
the values it saw then. A tail call may be written anywhere in the function's
own body, including inside `sniff` and as the last expression of a `peek` arm
that ends the function (see [Match Expression](#match-expression)). Only a call of the function to
itself counts: a call to another function, one inside a lambda or a nested
`meow`, one written as a pipe (`bring x |=| f`), and a groomed method calling
itself are ordinary calls.

### Lambda Expression

```ebnf
LambdaExpr = [ "pounce" ] "paw" "(" [ ParamList ] ")" "{" ( Expr | { Stmt } ) "}" .
```

Creates an anonymous function. The body is either a single expression, whose
value is the result, or a block of statements.

In a block body, a trailing expression statement is the result — matching the
way the single-expression form yields its value — and `bring` returns from the
lambda rather than from any enclosing function. A block that does neither
evaluates to `()`. A block that ends in a `sniff` with a `scratch` gives the value of the branch taken (see [If Expression](#if-expression)).

```meow
paw(x int) { x * 2 }

paw(n) { sniff (n > 10) { bring "big" } scratch { bring "small" } }

paw(w, h) {
  nyan a = w * h
  a + 1
}
```

### If Expression

```ebnf
IfExpr = "sniff" "(" Expr ")" Block "scratch" ( IfExpr | Block ) .
```

`sniff` is an expression: wherever a value is wanted (a binding, an argument, an operand, a lambda body, an arm of a `peek`, a returned value) it is the value of the branch taken, and a branch is a block worth its last expression. Both branches are then needed, and an `else if` chain is written with `scratch sniff`.

```meow
nyan size = sniff (n > 10) { "big" } scratch { "small" }

meow classify(n int) string {
  sniff (n % 15 == 0) { "FizzBuzz" }
  scratch sniff (n % 3 == 0) { "Fizz" }
  scratch { voice(n) }
}
```

The type of the expression is the type the two branches share; branches of different types are refused with `Branches of the sniff have inconsistent types`. A branch that may fail and a branch that gives the value make a result (`int | furball`), as two `bring`s of them would, and the result has to be handled before it is used as the value.

A `sniff` with no `scratch` has no value. Its type is `unit`, so its branch must give nothing too: `nyan x = sniff (c) { 1 }` is refused with `sniff without scratch has no value; add a scratch branch`. Written as a statement (where a statement is expected, with nothing to its left) it is the [Conditional Statement](#conditional-statement), and needs no `scratch`.

In a branch used as a value, `bring` is refused, since it would leave the branch and not the function around it, and so is `?`, since the branch may not run. Give each branch its value as its last expression, and handle a failure before the `sniff`. An `sniff` at the end of a function body whose branches `bring` or end in expressions is not affected: it is a statement, and each path returns.

### Index Expression

```ebnf
IndexExpr = Expr "[" Expr "]" .
```

Accesses a list element by zero-based index, or the value stored under a key of a `basket`. A basket key that is not present is a defect, as an index out of range is; `snag(m, key)` asks for a `hunt` instead: `caught(value)`, or `missed`.

### Member Expression

```ebnf
MemberExpr = Expr "." MemberName .
MemberName = identifier | keyword | type_keyword .
```

Reaches a field on a `kitty` instance, a method defined by `groom`, or a member of an imported package. Reaching one is all this does; calling it is a `CallExpr` around it.

A member that is read rather than called is a value of its own. A field is what
it holds; a method — one groomed on, or one belonging to something from Go — is
that method bound to what it was reached through, which is a function like any
other:

```meow
nab go "strings"

nyan swap = strings.new_replacer("cat", "nyan")
nyan speak = swap.replace              # a function, not yet called

nya(speak("the cat"))                  # => the nyan
nya("the cat" |=| swap.replace)        # => the nyan
nya(lick(["cat", "dog"], swap.replace))
```

A member taken as a function can be passed along like this — piped into,
mapped over a list — and read left to right with the value going in. A member
that is not there fails where it is written rather than where the function it
would have been is called.

#### Chains

A call, a subscript and a member are postfix forms, and each can follow any
operand: a name, a literal, a parenthesised expression, or another postfix form.
They chain in any order, as many times as they are written, and read left to
right:

```meow
nya(make().name)                # a member of what a call returned
nya(cats[0].shout())            # a method of a subscripted element
nya(c.home.x)                   # a member of a member
nya(adder(1)(2))                # a call of what a call returned
nya(handlers[0](3))             # a call through a subscript
nya((5 |=| Point).x)            # a member of a parenthesised expression
nya(paw(x) { x * 2 }(5))        # a lambda called where it is written
```

A postfix form binds tighter than any operator, so it attaches to the operand
beside it: `a - b.c` subtracts `b.c`, and `-f(1)` negates the call. To reach
into the result of an operator, parenthesise it, as `(5 |=| Point).x` does.

A postfix form continues the expression only on the line it is written on. A
line that opens with `(` starts a parenthesised expression of its own rather
than calling whatever ended the line above, and a line that opens with `[`
starts a list literal.

A member may be named after a keyword. Nothing but a member can follow a dot,
so there is nothing for `x.string` to be ambiguous with, and a Go method named
`String` is spelled `.string()` — see [Importing a Go package](#importing-a-go-package).
Everywhere a keyword can stand, it is still a keyword: `nyan string = 1` remains
an error.

### Pipe Expression

```ebnf
PipeExpr = Expr "|=|" Expr .
```

Passes the left expression as the first argument to the right expression. If the right side is a function call, the left value is prepended to its arguments:

```meow
x |=| f(y)    # equivalent to f(x, y)
x |=| f       # equivalent to f(x)
```

A newline is not a terminator when the token after it is `|=|`. A line
beginning with `|=|` continues the expression on the line above, so a chain may
be written over several lines:

```meow
xs
  |=| picky(even)
  |=| lick(square)
  |=| nya
```

The continuation reaches exactly one token past the newline, so anything
between the two stages — a blank line, a comment — ends the statement. A `|=|`
that opens a statement is an error.

### Composition Expression

```ebnf
ComposeExpr = Expr ( ">>" | "<<" ) Expr .
```

`f >> g` is the function `paw(x) { g(f(x)) }`: f runs first, then g on what f
gave. `f << g` is `paw(x) { f(g(x)) }`, the same two the other way round. Both
operands are evaluated once, where the composition is written, and give a
function of one argument. They associate to the left, and bind one level looser
than `|=|`, so `f >> g |=| h` is `f >> (g |=| h)`, and a composition that is
piped into is parenthesised: `5 |=| (double >> inc)`.

```meow
meow inc(x int) int { x + 1 }
meow double(x int) int { x * 2 }

nyan incThenDouble = inc >> double
nya(incThenDouble(3))                  # 8
nya((inc << double)(3))                # 7
nya(lick([1, 2, 3], inc >> double))    # [4, 6, 8]
```

The checker holds a composition to these rules:

- each operand is a function of one argument, or a value whose type is not
  known (which is checked when it runs: a value that is not a function is a
  defect);
- when both types are known, what the first gives must be what the second takes
  (`cannot compose with >>: show gives string, but inc takes int`), and the
  composition has the type `paw(A) C`;
- the composition has effects if either operand does (`pounce`). Building it in
  a pure function is fine, since nothing runs; calling it there is refused as a
  call of any function with effects is;
- the function that runs first may not be one that may fail: `parse >> inc`
  with `parse` returning `int | furball` is an error, because `inc` would be
  handed a result. Handle the failure in a function of your own. The one that
  runs second may fail, and then so may the composition, and a call of it gives
  a result to be handled.

### Record Update Expression

```ebnf
UpdateExpr = "{" Expr "|" FieldInit { "," FieldInit } [ "," ] "}" .
FieldInit  = identifier ":" Expr .
```

`{ u | age: 21 }` is a copy of the kitty `u` with the named fields replaced.
`u` itself is unchanged. The fields not named keep their values, and the
replacements are evaluated in the order written, before the copy is made.

```meow
kitty User { name: string, age: int }

nyan u  = User("tama", 20)
nyan u2 = { u | age: 21 }
nyan u3 = { u | age: u.age + 1, name: "mike" }
nya(u.age, u2.age, u3.age)   # 20 21 21
```

`{` in an expression starts a basket, or an update. It is a basket when the next
token is `}` or a string followed by `:`; otherwise an expression is read, and a
`|` after it makes the braces an update.

The value is a kitty. Naming a field the kitty does not have
(`User has no field nick`), naming a field twice (`field age is updated twice`)
and giving a value of the wrong type (`Field age of User expects int but got
string`) are errors, and so is an update with no field. The update has the type
of the value updated. A value of a sum kitty cannot be updated: which variant it
is is only known once it is taken apart, so it is refused with a message that
says to use `peek` and build the variant wanted. Where the type of the value is
not known, the fields are checked when the update runs: a field the value does
not have is a defect.

An update in a `peek` arm is written in parentheses, `=> ({ u | age: 2 })`,
because a `{` after `=>` opens a block (see [Match Expression](#match-expression)).

### Catch Expression

```ebnf
CatchExpr = Expr "~>" Expr
          | Expr "~>" identifier Block .
```

`~>` has the lowest precedence of any operator, so it takes everything on its left. It has two forms.

`x ~> value` is `x`, unless `x` fails; then it is `value`. The value is a value like any other: when it is a function, the function itself is the result and it is **not** called.

`x ~> err { ... }` runs the block when `x` fails. `err` is bound to the `Furball` inside it, and the value of the block (its last expression) is the value of the whole expression. The block does not run when `x` succeeds.

```meow
risky() ~> 0                         # default value
risky() ~> err { handle(err) }       # handler block: err is the error
risky() ~> handler                   # handler itself, as a value: not called
```

`peek` and `sniff` write their subject in parentheses, so a handler block inside them is always the handler form. (Whisker, which has no parentheses there, reads `x catch name {` in an `if` or `match` header as a default value followed by the body.)

The `beg` and `vow` clauses of a function are headers in the same way: `beg n > 0 ~> ok {` reads `ok` as the default value, and the brace opens the function's body. Inside parentheses, brackets or braces the handler form is available again.

A handler block ends the expression. Only another `~>` may follow it; anything else after the closing brace (`+ 100`, a call, `.name`, an index, `|=| g()`) is a parse error that asks for parentheses. In the default form `x ~> 1 + 100` the `+` belongs to the default value, and the handler form keeps to the same rule that `~>` is the lowest precedence operator. Write `(x ~> err { 1 }) + 100` to go on with the result.

`bring` is a compile error inside a handler block for now: the block is not the code around it. Make its last expression the value instead.

The older handler `x ~> paw(err) { ... }`, which called the function, is a compile error that points at `x ~> err { ... }`; `meow fmt` rewrites it. A handler that is a variable, `x ~> handler`, used to be called and is not now, so `meow lint` flags it: write `x ~> err { handler(err) }`.

### Try Expression

```ebnf
TryExpr = PostfixExpr "?" .
```

`x?` is `x` when `x` succeeds. When `x` fails, the enclosing function stops there and returns that failure to its caller, which now holds it as a result. Nothing else passes a failure on: a function that calls one that can fail and wants to fail with it writes `?`.

```meow
meow halve(a int, b int) int | furball {
  divide(a, b)? / 2 # divide fails: halve fails with the same failure
}
```

`?` is a postfix form like a call, a subscript and a member, so it binds tighter than any operator. It is a compile error where the enclosing function cannot return a failure: a function whose declared type does not say `| furball`, and a `?` on something that cannot fail. A function with no declared return type may use it and then counts as one that can fail. Inside a lambda it returns from the lambda. At the top level of a program, and in a `test_` or `example_` function, a failure that `?` meets ends the program with exit status 1 (the test fails), and the failure is reported as an error nothing handled.

`?` may not stand where its operand may not run: on the right of `&&` or `||`, in the default of a `~>`, or in the guard or the body of a `peek` arm. The statements `?` leaves behind would run whether or not the operand was reached, so the compiler refuses it; handle the result in a binding first.

### Match Expression

```ebnf
MatchExpr = "peek" "(" Expr ")" "{" { MatchArm } "}" .
MatchArm  = Pattern [ "sniff" Expr ] "=>" ( Expr | Block ) [ "," ] .
Pattern   = CtorPattern | LitPattern | RangePattern | WildcardPattern .
CtorPattern     = Constructor "(" [ SubPattern { "," SubPattern } ] ")" .
SubPattern      = BindPattern | Pattern .
BindPattern     = identifier .    (* lower-case; binds the field *)
LitPattern      = PrimaryExpr .   (* literal, name, "-" number, "(" Expr ")", plus member / call / subscript suffixes *)
RangePattern    = PrimaryExpr ".." PrimaryExpr .
WildcardPattern = "_" .
```

Evaluates the subject and tests it against each pattern in order. Returns the
body of the first arm whose pattern matches and whose guard, if it has one,
holds.
Every `peek` must cover what it is given (see [Exhaustiveness](#exhaustiveness)),
so some arm is always taken; there is no run-time "no arm matched".

An arm's body is an expression, or a block. A block runs its statements in a
scope of its own, and is worth its last expression, as the body of a `sniff` that
is a value is:

```meow
peek(found) {
  caught(x) => {
    nyan y = x + 1
    y * 2
  },
  missed => 0
}
```

A `{` after `=>` opens a block, unless what follows it is a basket literal: `{}`,
or a string and a colon, `{ "a": 1 }`. Those two shapes are baskets, so a
basket in an arm stays possible; a basket whose first key is not a string
literal is written in a block (`{ nyan d = { k: 1 }  d }`) or bound first. A
block arm may not use `bring` or `?`, for the same reasons the branches of a
`sniff` that is a value may not. A [record update](#record-update-expression) in
an arm is written in parentheses, `=> ({ u | age: 2 })`.

When a `peek` is the last expression of a function body (or of a branch of a
`sniff` that is), each arm is in tail position: a call an arm ends in to the
function itself is a tail call, run as a loop (see the self tail call rule under [Call Expression](#call-expression)),
so a function can count through any number of turns with a `peek`:

```meow
meow count(n int, acc int) int {
  peek(n) {
    0 => acc,
    _ => count(n - 1, acc + 1)
  }
}
```

A pattern is a *primary* expression: a literal, a name, a `-` followed by a
number, a parenthesised expression, or one of these followed by a member
access, call or subscript. It is not an arbitrary binary expression — write
`(k * 2) => ...` rather than `k * 2 => ...`. A name in a pattern is not a
binding: it is compared by value against the subject. The two bounds of a range
pattern (`lo..hi`, inclusive) are evaluated when the `peek` runs, so they may be
negative numbers or variables; a bound or subject that is not a number never
matches. `_` as a whole pattern is the wildcard and matches anything.

```meow
peek(n) {
  0 => "zero",
  1..10 => "low",
  _ => "other"
}
```

#### Constructor Patterns

A capitalised name followed by parentheses is a constructor pattern. It matches
a value built by that constructor — a variant of a [sum kitty](#sum-kitty), a
kitty, or a collar — and matches each field, in declaration order, against the
pattern written in its position. Inside the parentheses a lower-case name
*binds* the field instead of naming a value to compare it with: taking the value
apart is what the parentheses are for. `_` ignores a field, a literal compares
it, and a constructor pattern nests.

```meow
kitty Option { Some(value), None }

peek(found) {
  Some(0) => "zero",
  Some(Some(x)) => "nested " + voice(x),
  Some(x) => "got " + voice(x),
  None => "nothing"
}
```

#### List Patterns

A pattern in brackets takes a litter apart by its length and its elements:

| Pattern | Matches |
|---------|---------|
| `[]` | the empty litter |
| `[p1, p2]` | a litter of exactly two elements, each matching its pattern |
| `[p1, ..rest]` | a litter of at least one element; `rest` is bound to the litter of the others |
| `[a, b, ..rest]` | a litter of at least two, and so on for any number of fixed elements |
| `[p1, .._]` | the same, when the rest is not wanted |

An element pattern is any pattern: a literal, `_`, a name (which binds the element, as
in a constructor pattern), a constructor, a range, or another list pattern. The rest
goes last, and there is at most one; `[..rest, x]` and `[a, ..b, ..c]` are compile
errors (`Hiss! the rest of a list pattern must come last: nothing can follow .., nya~`
and `Hiss! a list pattern can have only one rest, nya~`). On a `litter[T]` the elements
are bound as `T` and the rest as `litter[T]`; on a value of no known type the elements
are of no known type and the length is tested when the program runs. A list pattern
on a value known not to be a litter is an error. The rest shares the litter it was
taken from, so taking it costs the same however long the litter is, and a self tail
call in the arm of such a `peek` is still a loop:

```meow
meow total(xs litter[int], acc int) int {
  peek(xs) {
    [] => acc,
    [x, ..rest] => total(rest, acc + x)
  }
}
```

A name bound by a pattern is visible in that arm's guard and body and nowhere
else, and may be bound only once in one pattern. The case of the name is what
separates `Some(x)`, which takes a value apart, from `limit(x)`, which calls a
function and compares the subject with its result as before. A constructor
written alone, as `None` is above, is a literal pattern: it compares the subject
with that value.

#### Guards

`sniff` after a pattern adds a guard: a `bool` condition tested once the pattern
has matched, with its bindings in scope. When the guard does not hold, matching
continues with the next arm.

```meow
peek(reading) {
  caught(t) sniff (t > 30) => "hot",
  caught(t) => "fine",
  missed => "no reading"
}
```

#### Exhaustiveness

Every `peek` must cover every value its subject can have. One that leaves a value
out is a compile error that names it:

| Subject | Covered by |
|---------|------------|
| a sum kitty | an arm for every variant (and every value of each field) |
| `bool` | `yarn` and `hairball` together |
| a litter | list patterns that between them take every length (`[]` with `[_, .._]`, or `[]`, `[x]` and `[x, y, .._]`), or a `_` arm |
| anything else: an `int`, `float`, `string`, basket, kitty or collar, or a value whose type is not known | a `_` arm |

```meow
peek(found) { caught(x) => x }            # Hiss! peek does not cover missed
peek(found) { caught(x) sniff (x > 0) => x, missed => 0 }
                                        # Hiss! peek does not cover caught(_)
peek(n) { 0 => "zero", 1 => "one" }     # Hiss! peek does not cover every int; add a _ arm
peek(flag) { yarn => 1 }                # Hiss! peek does not cover hairball
peek(xs) { [] => 0, [x] => x }          # Hiss! peek does not cover [_, _, .._]; add an arm for it or a _ arm
```

An arm with a guard covers nothing for certain, since its guard may fail, and a
literal or a range covers only the values it names — except that `yarn` and
`hairball` together cover a `bool`. An arm of `_` covers everything. Every
variant an arm names must belong to the same sum kitty, and a kitty or collar
constructor in a `peek` over a sum is an error, since it can never match. A
kitty or a collar taken apart is covered once its fields are (`Box(_)`). A litter
is covered once every length is: the error names a shape that is missing, such as
`[_]`, or `[_, _, .._]` for every litter of two or more. An arm of a list pattern
that an earlier arm already covers is reported by `meow lint` as `unreachable-arm`
too.

An arm written after the arms that already cover everything can never be
reached; `meow lint` reports it as `unreachable-arm`. An arm that has to
answer "no value" for the values it does not want says so with `missed`, and the
arms that do have one give `caught(value)`: every arm of a `peek` has the same type.

## Statements

### Variable Declaration

```ebnf
VarStmt = "nyan" identifier [ TypeExpr ] "=" Expr newline
        | identifier "=" Expr newline .
```

Declares a variable and binds it to a value. The `nyan` keyword may be left
out when the name has no type annotation, so `x = 42` declares `x` just as
`nyan x = 42` does.

```meow
nyan x int = 42
nyan name = "Nyantyu"
count = 3
```

A binding cannot be rebound. Writing `x = ...` for a name already bound in the
same scope or an enclosing one is a compile error, not a reassignment.

A binding written at the top level of the program belongs to the whole program,
so a function can read it even when the function is written above it. Its value
exists only once its line has run, though, and a function called before then
reaches a binding with nothing in it yet:

```meow
meow greet() string { label }
nyan label = "tama"
nya(greet()) # => tama

meow early() string { later }
nya(early()) # => Hiss! later is used before it is bound
nyan later = "too late"
```

That is a defect: the program ends with exit status 3 and nothing catches it. A name that is
bound nowhere at all is refused before the program runs, as an undefined
variable.

### Function Declaration

```ebnf
FuncStmt = [ "pounce" ] "meow" identifier "(" [ ParamList ] ")" [ ResultType ] Block .
Block    = "{" { Stmt } "}" .
```

Declares a named function. A function that declares no result type has the result type `unit` and returns `()`. A function that can fail writes `| furball` after its return type (see [Result Types](#result-types)).

A block has a value: its last expression. A function that declares a result type returns the last expression of its body when that is an expression, however many statements come before it, so `bring` may be left out. The last statement may be a `sniff` with a `scratch`, or a `peek`, whose branches give the value. A path that ends in `bring` returns what that gives, and a path that ends in an expression returns it, so the two may be mixed. A body that ends in anything else (a `nyan`, a `meow`) has no value to return, and is refused with `does not return on all paths`. A function that declares no result type returns nothing, whatever its body ends with, and one declared `unit` has no value to give either.

```meow
meow greet(name string) string {
  "Hello, " + name + "!"
}

pounce meow shout(name string) string {
  nya("shouting at", name)
  upper(name) + "!"
}
```

A function named rather than called is the function itself, and can be kept,
piped into, or mapped over a list like any other value. Its arity is known, so
naming one is what a call with too few arguments already is, with none of them
supplied:

```meow
meow double(n int) int { n * 2 }

nyan twice = double
nya(twice(21)) # => 42
nya(3 |=| double) # => 6
nya(lick([1, 2, 3], double)) # => [2, 4, 6]
```

A builtin named rather than called is the builtin itself, in the same way. The
number of arguments it takes travels with it, so one called through the name
that holds it is a defect when handed the wrong number:

```meow
nyan f = upper
nya(f("hi"))                    # => HI
nya("meow" |=| upper)           # => MEOW
nya(lick(["a", "b"], upper))    # => [A, B]

nyan g = lower
nya(g() ~> "wrong count")       # => wrong count
```

A builtin *called* with the wrong number of arguments is refused where it is
written, rather than run. The count is part of what the name means, so it is
settled while the program is checked and the failure carries the position of
the call:

```meow
nya(lower())                    # => Hiss! lower requires 1 argument(s), got 0
nya(3.14159 |=| round)          # => Hiss! round requires 2 argument(s), got 1
```

A pipe hands the value on its left to whatever stands on its right, so that
value is one of the arguments counted.

A binding takes the name over for as long as it is in scope, whatever it holds
and whether the name is read, called, or piped into. Which declaration a name
reaches is settled where it is written, so a local holding a function of its
own shape is that function, and is checked as one:

```meow
meow double(n int) int { n * 2 }

meow rename() string {
  nyan double = paw(a, b) { bring a + "/" + b }
  double("x", "y") # => x/y, and takes two arguments
}
```

This covers a builtin and a `kitty` or `collar` constructor as well as another
declaration. A name bound over one of those reaches the binding, and the
builtin or the constructor is out of reach for as long as the binding is in
scope:

```meow
nyan upper = paw(s) { bring "shadowed:" + s }
nya(upper("hi"))                # => shadowed:hi
nya("hi" |=| upper)             # => shadowed:hi

kitty Point { x: int }
nyan Point = paw(n) { bring "not the constructor" }
nya(Point(2))                   # => not the constructor
```

A parameter is a binding too, so it takes the name for
the body it names. Taking a builtin's name this way is legal and quiet, so
`meow lint` warns about it where the binding is written.

Only the cat words are beyond reach: `nya`, `hiss`, `lick`, `picky` and `curl`
are keywords, so nothing can be bound under them.

#### Nested Functions

A `meow` may be declared inside another. It is visible only within the block it
was written in — a `sniff` body has its own scope, as it does for
ordinary bindings — it may read the enclosing scope, and it shadows a top-level
function of the same name.

A nested function may call itself, and may call a sibling written after it, since
those calls happen once both declarations have run. Calling one *before* its
declaration has run is a failure, and reports that the function is undefined.

```meow
meow outer(x int) int {
  meow inner(y int) int { x + y }
  inner(10)
}
```

#### Pure Functions and Effects (pounce)

A function is pure by default: it computes its result from its arguments and does nothing else. A pure function (or method, or lambda) may only call other pure functions and builtins that have no side effects. A function that has side effects says so with `pounce`:

```meow
meow add(a int, b int) int {
  # pure
  a + b
}

pounce meow show(label string, n int) {
  # has side effects
  nya(label, n)
}
```

What counts as an effect:

- the builtins `nya` (print), `scram` (exit), `prowl`, `seed`, and the assertions `judge`, `expect`, `refuse` and `betray`; every other builtin is pure, `hiss` included, since a failure is a value;
- every member of a Go package imported with `nab go`;
- every member of Meow's own packages that reach the world: `file`, `http`, `clock`, `random` and `env`, and the testing package. `json` is pure;
- a call of a function, method or lambda whose type says it has effects.

Where effects are allowed:

- a function marked `pounce` may call anything;
- the top level of a program is an effect context, like `main`: it may call whatever it likes;
- a test function (a name that starts with `test_`, `prop_`, `fuzz_` or `catwalk_`) is an effect context without being marked, because the test runner calls it;
- a contract clause (`beg`, `vow`) is always pure: it may call any function that has no effects, and nothing that has them.

Calling a function with effects from a pure body is a compile error:

```
Hiss! function noisy is pure, so it cannot call nya, which has side effects; declare it as pounce meow to let it have side effects, nya~
```

A lambda is not marked: its effect is inferred from its body. A `paw` that prints is a function with effects, and the error shows up where it flows into something pure. `pounce paw(x int) { ... }` marks one explicitly.

The marker is part of a function's type. A function type is written `paw(int) int` for a pure function and `pounce paw(int) int` for one with effects. A pure function fits a `pounce` type, because nothing is lost by calling it where effects are allowed, but a function with effects does not fit a pure type:

```meow
pounce meow run(f pounce paw(int) int, x int) {
  nya(f(x))
}

meow inc(x int) int { x + 1 }
run(inc, 1) # a pure function where an effect one is wanted: fine

meow twice(f paw(int) int, x int) int { f(f(x)) }
# twice(paw(x int) { nya(x) bring x }, 1)
#   Hiss! expected paw(int) int but got pounce paw(int) (the function has side effects, ...)
```

Naming a function with effects is not calling it, so a pure function may take one as a value and hand it on; it may not call it.

The builtins that call the function they are given (`lick`, `picky`, `curl` and `knead`) take that function's effect. With a pure function the call is pure. With a function that has side effects the call has side effects itself, so it is allowed in an effect context and an error in a pure body: `function f is pure, so it cannot call lick with a function that has side effects`. `prowl` is for effects and takes either.

```meow
nyan names = ["tama", "mike"]
nya(lick(names, upper))                          # pure callback, pure call
prowl(names, paw(n) { nya(n) })                   # effect callback
nya(lick(names, paw(n) { nya(n) bring n }))      # allowed at the top level: lick has effects here
```

Calling a value whose type is not known (the gradual `any`) is not checked: nothing can be said about it, and refusing it would make every program that mixes typed and untyped code unwritable. It is the one place a pure function can reach an effect.

A failure is a value, not an effect: `hiss` is pure, and a pure function may be declared to fail (`meow parse(s string) int | furball`). Defects (division by zero, overflow, a broken contract) are not effects either.

The word `trill`, which used to mark a function as pure, is reserved and refused: see [Keywords](#keywords).

Both rules are about the declaration a name reaches, not the name itself. A
binding takes a name over for as long as it is in scope, so a pure body may hold
one of its own where a function with effects happens to share the name:

```meow
pounce meow helper(x int) int {
  nya("side effect")
  x + 1
}

meow adds(n int) int {
  nyan helper = paw(x) { bring x + 1 }
  helper(n) # the local, and so allowed
}
```

#### Contracts (beg and vow)

A named function or a method may state what it needs and what it promises, between its signature and its body:

```ebnf
FuncStmt = [ "pounce" ] "meow" identifier "(" [ ParamList ] ")" [ TypeExpr ]
           { Contract } Block .
Contract = ( "beg" | "vow" ) Expr .
```

`beg <expr>` is a precondition (`requires`) and `vow <expr>` a postcondition (`ensures`). Inside a `vow` clause, `prey` is the value the function returns. There may be any number of each, in any order; the parser keeps them in the order they were written, separately for `beg` and for `vow`. A clause may sit on a line of its own, or all of them on the line of the signature: the two forms are the same program. The body's `{` may be on a line of its own.

```meow
meow abs(x int) int
  beg x > -9223372036854775807
  vow prey >= 0
{
  sniff (x < 0) { bring -x }
  bring x
}
```

Every clause is checked each time the function runs, under `meow run`, `meow build` and `meow test` alike. The `beg` clauses are checked on the way in, in order, and the first that does not hold ends the call before the body runs; the `vow` clauses are checked, in order, on the value the function is about to return, whichever `bring` it comes from. A recursive call is checked like any other call, so a function with a contract is not turned into a loop for its tail calls.

A clause that does not hold is a *defect*, not an error. A contract is the program's own promise about itself: a `beg` that does not hold means a function was called wrongly, a `vow` that does not hold means it answered wrongly, and a correct program never meets either. So nothing in the language handles one. `~>` does not catch it, and there is no form that turns it into a value. The program stops, writes a report to standard error and ends with exit status 3. (1 stays the status of an error nothing handled at the top of the program. 2 is never used: the Go runtime ends a program with 2 for a panic of its own, which a report could not be told from.) There is no transition period; a program that used to catch a violation now ends at it, and the report says where.

`meow lint` flags a `~>` around a call to a function that has a contract, since its handler can never see a violation. It leaves alone a handler that has more to catch than the contract: one around a function that is also declared to fail (`| furball`), or around an expression that holds another call that may fail. The linter has no types, so a failure it cannot see by name, a division by zero or an index out of range, does not count.

The report has five fields:

| Field | Type | Meaning | Example |
|-------|------|---------|---------|
| `kind` | string | `"beg"` or `"vow"` | `beg` |
| `function` | string | the function whose contract it is | `clamp` |
| `clause` | string | the clause that did not hold, written back in one fixed spelling, with `prey` for the returned value | `lo <= hi` |
| `values` | basket | each name the clause mentions that has a value to show, and that value: the parameters, and for a `vow` also `prey` | `lo = 5`, `hi = 2` |
| `position` | string | who is answerable, as `file:line:column` | `main.nyan:20:7` |

The `values` are the names the clause mentions, not every argument the function was called with: the parameters it names, `prey` for a `vow` when it names that, and `self` in a method. A `beg` that mentions only `lo` and `hi` reports those two and not `x`. A global the clause reads is not listed, since the function has no value of its own to show for it, and neither is a name that is no parameter. A `vow` that names `prey` and a global reports only `prey`:

```meow
nyan limit = 10
meow below(x int, y int) int
  vow prey < limit
{
  bring x
}
nya(betray(paw() { below(50, 7) }).values)    # => {prey: 50}
```

The position says whose mistake it is. A `beg` is the caller's to keep, so its position is the call that broke it, where the called function's name is written. A `vow` is the function's own promise, so its position is the function, where its `meow` begins. A `beg` is reported at the call for a call of a named function written with any number of arguments, none included, and for a call written as a pipe, `x |=| f(y)` or `x |=| f`, where the call is the name after the pipe. The calls that are not of that kind have no call to point at, and report the statement they were made from: a call through a function value (a function held in a variable, or passed to `lick`), a method call, and a partially applied function, which is completed by a call through a function value. `meow run`, `meow build` and the playground report the same position for each.

```text
main.nyan:20:7: Yowl! clamp's beg was ignored: lo <= hi, nya~
  lo = 5
  hi = 2
```

```text
math.nyan:3:1: Yowl! abs broke its vow: prey >= 0, nya~
  prey = -3
```

The wording points the same way: a `beg` was ignored (the caller's), a `vow` was broken (the function's). `Yowl!` is a different cry from `Hiss!`: a hiss is an error, which a program may handle, and a yowl is a defect, which ends it. The clause and the names are written in Meow's own words, `beg`, `vow` and `prey`, even though the checker and the compiler hold them under neutral names. A value is shown on one line. A string is quoted wherever it is, inside a litter, a basket or a kitty as well, and a newline, an escape or any other character that cannot be seen is written out (`\n`, `\x1b`), so nothing a value holds can break the report into lines of its own:

```text
main.nyan:8:5: Yowl! first_note's beg was ignored: len(tags) == 0, nya~
  tags = ["line one\nline two", "plain"]
```

A value longer than 80 characters is cut there, a string that was cut is closed with its quote, and `…` ends it. Only as much of a long value is written out as the line needs. The `values` field holds the whole value, as it is.

A clause that is itself an error (a function it called failed) is a defect: a contract clause is a condition, and an error is not one.

#### Contracts or errors

A contract states what is true of a correct program. What depends on the world outside it is not that, so it is not a contract: a number a user typed, the contents of a file, the answer of a server. A correct program meets all of those going wrong, and each one has to be a value the program can handle. Check it where it comes in, with `hiss`, and let the contract guard what lies behind that check:

```meow
# The contract: a caller that gets this wrong has a bug.
meow clamp(x int, lo int, hi int) int
  beg lo <= hi
{
  sniff (x < lo) { bring lo }
  sniff (x > hi) { bring hi }
  bring x
}

# The door: the range comes from outside, so it is checked as an error.
meow clamp_input(x int, lo int, hi int) int | furball {
  sniff (lo > hi) { hiss("lo is above hi") } scratch {
    clamp(x, lo, hi)
  }
}

nya(clamp_input(15, 0, 10)) # => 10
nya(clamp_input(1, 5, 2) ~> "the range is wrong") # => the range is wrong
```

The rule of thumb is to ask where the value came from. A value the program computed itself, from values it has already checked, is the program's to get right: write a contract. A value that came in from a user, a file or the network is not the program's to get right: write a `hiss`. A program is usually both, with the entrance doing the checking and the functions behind it keeping their promises:

```meow
# Inside: the program's own promises. A caller that breaks one has a bug.
meow percent(part int, whole int) int
  beg whole > 0
  beg part >= 0
  vow prey >= 0
{
  bring part * 100 / whole
}

# The entrance: both numbers arrive as text from outside, so every way they
# can be wrong is an error the caller can handle.
meow percent_of_text(part string, whole string) int | furball {
  nyan p = to_int(part)?
  nyan w = to_int(whole)?
  sniff (w <= 0) { hiss("whole must be above zero") } scratch {
    sniff (p < 0) { hiss("part must not be negative") } scratch {
      percent(p, w)
    }
  }
}

nya(percent_of_text("3", "4")) # => 75
nya(percent_of_text("three", "4") ~> -1) # => -1
nya(percent_of_text("3", "0") ~> err { err }) # => Hiss! whole must be above zero
nya(percent(3, 0)) # a bug in the caller: ends the program
```

The last line is not an error to handle. It calls `percent` the way its `beg` says no caller will, so it ends the program with status 3:

```text
main.nyan:23:5: Yowl! percent's beg was ignored: whole > 0, nya~
  whole = 0
```

#### Looking at a violation (betray)

A test of a contract has to see the violation happen, and this is the one place a defect is looked at. `betray(fn)` calls `fn()` and passes when the call breaks a contract, answering with the report as a value whose five fields can be read; it fails when `fn` runs to the end, and when it fails with an ordinary error, since an error is not what was asked for.

```meow
meow test_clamp_rejects_inverted_range() {
  nyan v = betray(paw() { clamp(1, 5, 2) })
  expect(v.kind, "beg")
  expect(v.clause, "lo <= hi")
}
```

A `betray` that fails is an ordinary assertion failure, like a failed `judge` or `expect`: it fails the test it is in, as a failed assertion does. Leave it unwrapped. Its message says the error it met once: `Hiss! betray expected the function to break a contract, but it failed with an error: no luck, nya~`.

`betray` is a builtin like `judge` and works wherever a program is written, not only in a test file, but a program that wants to carry on after a broken contract has no other way to say so: a test is where it belongs.

Under `meow test`, a test that ends at a broken contract fails, and is reported with the report of the violation, and the tests after it run. The run ends with status 1 as it does for any failed test; 3 is the status of a program that stopped at a defect. `-fuzz` fails a case that breaks a contract with the same report and the input that did it, and `-mutate` kills a mutant that makes a test fail in this way.

A clause is checked by the checker before the program runs: it must be a `bool`; it is a pure place (it may call any function that has no side effects, and nothing that has them), so a function marked `pounce` may carry a contract but its clauses are always pure; it may name the parameters and the top-level bindings, and not a local of the body; and `prey` is the declared return type, available only in `vow`. A function with no return type has no `prey`, and a parameter called `result` clashes with it in a function that has a `vow`.

Two tools use the contracts:

- `meow test` tries the contract of each pure function in the source file under test (`foo.nyan` for `foo_test.nyan`) that has a `vow` and whose parameters are all annotated with a type that can be generated (`int`, `float`, `bool`, `string`, `litter`); a function with no parameters has nothing to generate and is not tried. It runs the function on 100 generated inputs (`-prop-count`, `-seed`), throwing away, without counting them, those that break the function's own `beg` (an input it refuses is no counter-example), and reports `PASS: contract of f (100 cases)` or `FAIL: contract of f` with the smallest input found and the seed. When 90% or more of the inputs tried fail a `beg`, the contract was not really tried, and the function is reported as `SKIP` instead.
- `meow verify` proves a contract for every input rather than the ones that were tried. See [Verify](#verify-meow-verify).

A `beg` or `vow` with no expression after it is a syntax error at the keyword, a contract on a `paw` lambda is a syntax error (a contract belongs to a name), and `prey` outside a `vow` clause is a syntax error. `meow fmt` writes each clause on its own line, indented two spaces, and the opening brace on a line of its own.

#### Verify (meow verify)

`meow verify <files...>` hands each pure function that has a contract to the [z3](https://github.com/Z3Prover/z3) solver (it must be on the `PATH`) and asks whether some input satisfies every `beg` and still breaks a `vow`. Integers are 64-bit vectors that wrap around on overflow, where the program stops with a defect, so a proof speaks of the inputs for which nothing overflows; no overflow side condition is generated yet. A division adds the question whether its divisor can be zero. A call of another pure function is not expanded: its `beg` is proved at the call and its `vow` is assumed of the value it returns, so each function is proved once, against its own contract. A function whose proof relies on the contract of a callee that is not itself proved (skipped, disproved, undecided, or part of a cycle of functions each relying on the other) is reported as `unknown`, not `proved`; so is a counterexample that depends on what a callee promises rather than on what it does, since the input found may make the callee do something it never does. A division in a clause is checked like one in the body, and a `peek` pattern with a number the matched type cannot hold is out of scope. Each function is reported as:

| Report | Meaning | Exit status |
|--------|---------|-------------|
| `proved: f` | no input breaks the contract | 0 |
| `counterexample: f (x = -9223372036854775808)` | this input does | 1 |
| `unknown: f (reason)` | z3 did not decide in time (`-timeout`, default 10s per function) | 1 |
| `skipped: f (reason)` | outside what is translated: recursion, a float, a string, a litter or a basket | 0 |

A file with no pure function that has a contract says so and exits 0. Without `z3` on the `PATH` the command says how to install it and exits 1.

### Return Statement

```ebnf
ReturnStmt = "bring" [ Expr ] newline .
```

Returns a value from the enclosing function.

> **Deprecated.** `bring` is deprecated and will be removed in a later release. A body is an expression, and a function gives its last expression, so write the value last; for an early exit, give each path its value with `sniff`/`scratch` or `peek`. `meow lint` warns on every `bring` (`no-return`), and `meow fmt` rewrites the ones that can go mechanically: a `bring` that ends a body, one in each branch of a trailing `sniff`/`scratch` or `peek`, and an early exit `sniff (c) { bring a }` followed by the rest of the body.

In a function declared `| furball` or `furball`, returning an error value (the `err` a `~>` handler was given, or one held in a variable) fails the function with that error. Such a function cannot return an error as an ordinary value; to hand one on as a value, return a `litter` or a `basket` that holds it.

### Conditional Statement

A `sniff` that starts a statement is run for what it does; its branches' last expressions are values only when the `sniff` is the last statement of a function body that declares a result type, or is written where a value is wanted (see [If Expression](#if-expression)).

```ebnf
IfStmt = "sniff" "(" Expr ")" Block [ "scratch" ( IfStmt | Block ) ] .
```

Evaluates the condition, which is a `bool`, and executes the body if it is `yarn`. Optional `scratch` provides else/else-if branches.
When the checker can tell what type the condition has, it must be `bool`
(`sniff (5)` is rejected with `Condition must be bool`); a condition whose type
is not known until the program runs is checked then, and is a defect if it is
not a `bool` (see [Truthiness](#truthiness)).

```meow
sniff (x > 0) {
  nya("positive")
} scratch sniff (x == 0) {
  nya("zero")
} scratch {
  nya("negative")
}
```

### Nab Statement

```ebnf
NabStmt = "nab" [ "go" ] string_lit [ "tag" identifier ] newline .
```

Imports a standard library package. Available packages: `"clock"`, `"env"`,
`"file"`, `"http"`, `"json"`, `"random"`, `"testing"`.

```meow
nab "http"
```

#### Importing a Go package

With `go`, the string is a Go import path rather than one of Meow's own
packages, and any Go package can be named. Nothing has to be written for it
first: the call is made through the bridge, which reads what Meow has a shape
for and holds what it has not.

```meow
nab go "strings"
nab go "net/url" tag u

nya(strings.to_upper("nyan"))          # => NYAN

nyan parsed = u.parse("https://example.com/a/b")
nya(parsed["host"])                    # => example.com
```

Go has a nil and Meow does not: what Go gives back as nothing (a function with no result, a nil pointer, interface, slice or map) arrives as the unit value `()`, and so does a JSON `null`. A result from Go is dynamic, so a program that expects a value there asks `== ()` or settles the type first.

The package is called by the last element of its path — `url` for `"net/url"` —
except that a major-version element belongs to the module rather than the
package, so `"github.com/x/y/v2"` is `y`. Go has such a suffix only from `v2`
up, so `"k8s.io/api/core/v1"` really is called `v1`.

When that leaves a name a program cannot write — `"github.com/aws/aws-sdk-go-v2"`
is not a name, and a package called `nyan` could never be said, since `nyan`
begins a binding wherever it appears — `tag` names it instead:

```meow
nab go "github.com/aws/aws-sdk-go-v2/config" tag cfg
```

Go names are spelled the way Meow writes names: `strings.to_upper` is
`strings.ToUpper`, and `sts.new_from_config` is `sts.NewFromConfig`. A keyword
is a name after a dot like any other — nothing but a member can follow one — so
Go's `String()` is written `.string()`. A name holding an initialism cannot be
spelled this way — `to_valid_utf8` reaches for
`ToValidUtf8`, which is not what Go calls it — so such a name is written as Go
writes it, `strings.ToValidUTF8`. Getting it wrong is a build error naming the
spelling that exists, not a surprise at runtime.

What comes back is read if Meow has a shape for it and held if not. A record
becomes a basket, under the names a Meow program writes, and a field is read
with a dot as well as by key — `p.host` and `p["host"]` are the same, and so is
Go's own spelling, `resp.StatusCode` for `resp.status_code`; a `time.Time` becomes
its text; a trailing `error` becomes a furball. A client, a connection, a
handle — anything with methods and nothing to read — is held whole, and the
next call is made on it:

```meow
nab go "regexp"

nyan re = regexp.must_compile("[0-9]+")
nya(re.find_string("abc 123 def"))     # => 123
```

What is read also remembers what it was read out of, so reading a value is not
what stops it being one. It is still called on, and still handed to the next
call as itself:

```meow
nab go "net/url" tag u
nab go "time"

nyan p = u.parse("https://example.com/a/b?x=1")
nya(p.host)                            # => example.com
nya(p.hostname())                      # => example.com

nyan d = time.ParseDuration("90m")
nya(d)                                 # => 5400000000000
nya(d.minutes())                       # => 90
```

Some records are a basket by their shape and a handle by their use —
`aws.Config` has fields worth reading and interface fields that no basket could
be built back into — and this is what lets them be both. Being handed on as
itself rather than as what it read as is also what keeps what the reading does
not say: a `time.Time` goes to the next call down to the nanosecond, not down to
the second its text gives.

A method is found by the spelling Go gives it, or by one differing only in its
capitals when that names exactly one method — `request_uri` reaches
`RequestURI`. A method that wants a pointer can be called on a record held by
value, as Go allows on a variable: it is called on a copy, and the value the
program holds is left as it was.

Only what was read remembers. A basket a program wrote itself remembers nothing
and is built into the record as before, and a value that is all there — a plain
string, a plain number — remembers nothing either, since there is nothing more
of it to reach.

What was read is a reading, taken when it was taken. A Meow value cannot be
changed once made, and the Go value behind it can be — by a call that is handed
it, or by a method called on it — so after such a call the two say different
things: the Go value has moved on and the basket still holds what was read. The
basket is not wrong when that happens; it is what was there to read at the time,
which is the only thing an unchanging value can be.

Some things are held where they would otherwise be read wrongly:

- A whole number past what an `Int` can say — a `uint64` above 9223372036854775807,
  as `hash/fnv` and `strconv.ParseUint` give — is held, and shows as
  `<uint64 18446744073709551615>`. It goes back into a call asking for a
  `uint64` exactly as it came (a smaller Go integer is read as an `Int`, and an `Int`
  given to a narrower or unsigned parameter is range-checked: one that does not fit is a defect), and nothing else can be done with it, which is
  better than a number that has quietly turned negative.
- A record with no field to read and methods to call — a `decimal.Decimal`, a
  `netip.Addr` — is held, and shows as what it says of itself. Read, it would
  have been an empty basket, equal to every other.
- A record met a second time while it is being read is held rather than read
  again, and nothing is read more than 64 levels down. Go values point back at
  themselves — a node and its parent, a syntax tree — and reading them without
  an end would be the end of the program. What is held is still the Go value, so
  it can be called on and handed on.
- A pointer to a plain number or text is read as that number or text, and
  remembers the pointer. Handed back to a call it is the pointer, so it sees
  what is there now; `.deref()` reads it again. `flag.String` is used by
  keeping what it gave, calling `Parse`, then `name.deref()`.

A method with nothing of its own to say gives back a fresh reading of what it
was called on, so the doing has somewhere to show. Go writes a great many such
methods — `Set`, `Add`, `Reset` — and what they do is to the thing they are
called on:

```meow
nab go "net/url" tag u

nyan q = u.ParseQuery("x=1&y=2")
nya(q.set("z", "9"))                   # => {x: [1], y: [2], z: [9]}
nya(q)                                 # => {x: [1], y: [2]}
```

The change arrives as a new value beside the old one, which is how a language
whose values do not change says that something happened. A handle is not read,
so there is nothing to read again: the same handle comes back, and one call can
follow another.

A method with nothing to say is one with no answer, which is not the same as one
whose answer is nothing: a search that found nothing still answers `()`, and
a method that failed answers with the furball. A trailing `error` is the failure
rather than an answer, so a method returning only an `error` has nothing to say
when it does not fail.

The version is the toolchain's choice unless the program makes it, which it
does with `@`:

```meow
nab go "github.com/aws/aws-sdk-go-v2/aws/arn@v1.32.0"
```

A function taking an empty interface — `fmt.Sprintf`, `json.Marshal` — gets the
plain Go value behind the Meow one: what was read out of Go arrives as the Go
value it was (a `*url.URL` as itself, so `json.Marshal` writes Go's field names
and `x509` is given a real key), and what a program wrote itself arrives as a
plain one, a litter as a slice and a basket as a map. A litter made by
`to_bytes`, or read from a Go `[]byte`, arrives as a `[]byte`. An interface with methods is another matter: only something held from Go
can satisfy one.

```meow
nab go "fmt"
nab go "encoding/json" tag j

nya(fmt.sprintf("%s has %d", "nyan", 4))
nya(voice(j.marshal({"name": "nyan"})))   # => {"name":"nyan"}
```

A package named and never called is still imported, for what its `init` does,
as Go's `import _` does — a SQL driver or an image format is named for nothing
else:

```meow
nab go "image/png"        # registers the format; nothing here calls it
```

A function that takes a context is given one that lasts thirty seconds from the
call, and that does not end when the call returns, so what comes back holding it
— `exec.CommandContext`, a request — can be used after. Field names that end in
a plural after capitals keep it with the word: `URIs` is `uris`, `RootCAs` is
`root_cas`.

Generics, channels, and functions taking functions are not reached this way. A
Go package is also out of reach in the playground, which has no Go toolchain —
as every `nab` already is.

### Kitty Statement

```ebnf
KittyStmt  = "kitty" identifier [ TypeParams ] "{" { KittyField } "}" .
KittyField = identifier ":" TypeExpr [ "," ] newline .
```

Defines a struct type with named, typed fields. A constructor function with the same name is automatically created.

```meow
kitty Point {
  x: int
  y: int
}

nyan p = Point(3, 7)
nya(p.x)   # => 3
```

#### Sum Kitty

```ebnf
SumKittyStmt = "kitty" identifier "{" { newline } Variant { [ "," ] { newline } Variant } [ "," ] { newline } "}" .
Variant      = identifier [ "(" { newline } [ VariantField { { newline } "," { newline } VariantField } [ { newline } "," ] ] { newline } ")" ] .
VariantField = identifier [ ":" TypeExpr ] .
```

A kitty whose body lists variants rather than fields is a sum type: each of its
values is exactly one of the variants. A body is read as variants when it opens
with a name that is not followed by `:`. Each variant is a constructor of its
own, named by the variant and taking its fields in order; a variant with no
fields is a value rather than a function. The sum kitty's own name is a type —
it can annotate a parameter or a return value — but not a constructor. A
variant's field may leave its type out, as a `paw` parameter may.

```meow
kitty Shape {
  Circle(radius: float),
  Rect(w: float, h: float),
  Dot
}

meow area(s Shape) float {
  peek(s) {
    Circle(r) => 3.0 * r * r,
    Rect(w, h) => w * h,
    Dot => 0.0
  }
}

nya(area(Rect(2.0, 3.0))) # => 6
nya(Circle(1.5)) # => Circle(1.5)
nya(lick([1, 2], Some)) # => [Some(1), Some(2)], with Option as above
```

A variant prints the way it is written and compares by value. Two variants of
the same sum kitty are always comparable, and different variants are unequal.
A variant's name shares the namespace of types, so it cannot be the name of
another type or variant.

[Constructor patterns](#constructor-patterns) are the way to reach what a
variant carries. A field may also be read with `.` when every variant of the
sum has it, and called like a method when it holds a function; reading one that
some variant lacks is a compile error. A method
groomed onto a sum kitty belongs to every variant, and a variant cannot be
groomed on its own.

### Breed Statement

```ebnf
BreedStmt = "breed" identifier [ TypeParams ] "=" TypeExpr newline .
```

Declares a type alias. See [Type Alias (breed)](#type-alias-breed) above. An alias
may take type parameters: `breed Pred[T] = paw(T) bool`.

### Collar Statement

```ebnf
CollarStmt = "collar" identifier "=" TypeExpr newline .
```

Declares a newtype wrapper. See [Newtype (collar)](#newtype-collar) above.

### Pose Statement

```ebnf
PoseStmt   = "pose" identifier "{" { PoseMethod } "}" .
PoseMethod = "meow" identifier "(" [ ParamList ] ")" [ TypeExpr ] newline .
```

Defines an interface — a named set of method signatures. Types structurally satisfy a pose if they have all required methods with matching signatures.

```meow
pose Showable {
    meow show() string
}
```

A `pose` is a compile-time construct used for structural type checking. It does not generate runtime code.

A pose name is a type, and may annotate a parameter, a return type or a binding.
A `kitty` or `collar` is accepted where a pose is expected when its `groom`
blocks give it every method the pose declares, with the same parameter and
return types; otherwise the program is rejected (`Cat does not satisfy Showable:
missing method show`). A method called on a value typed as a pose is looked up
in the pose.

```meow
meow display(s Showable) string {
  s.show()
}
nya(display(Cat("tama", 2)))
```

### Groom Statement

```ebnf
GroomStmt = "groom" identifier [ "[" identifier { "," identifier } "]" ] "{" { FuncStmt } "}" .
```

Adds methods to an existing `kitty` or `collar` type. Each method is a `meow` function that receives the instance as `self` implicitly.

```meow
kitty Cat { name: string, age: int }

groom Cat {
  meow show() string {
    self.name + " (age " + voice(self.age) + ")"
  }
  meow is_kitten() bool {
    self.age < 1
  }
}

nyan c = Cat("Nyantyu", 3)
nya(c.show()) # => Nyantyu (age 3)
```

A groomed method read rather than called is that method bound to the instance,
and has the method's own type — see [Member Expression](#member-expression):

```meow
nyan tell = c.show
nya(tell())         # => Nyantyu (age 3)
```

A method of a generic kitty names the type's parameters after the type,
`groom Box[T] { ... }`, and sees them in its signatures and body. A method cannot
declare type parameters of its own (`meow get[U]()` is an error); write a
`meow` when one is needed.

The `self` keyword refers to the instance the method is called on. For `kitty` types, `self.field` accesses fields. For `collar` types, `self.value` accesses the wrapped value.

### Generics

A `meow`, a `kitty` (struct or sum) and a `breed` may take *type parameters*, in
brackets after the name. A type parameter stands for one type, chosen at each use.

```ebnf
TypeParams = "[" TypeParam { "," TypeParam } "]" .
TypeParam  = identifier [ Constraint ] .
Constraint = "comparable" | "ordered" .
```

```meow
kitty Option[T] {
  Some(value: T)
  None
}

kitty Pair[A, B] { first: A, second: B }
breed Pred[T] = paw(T) bool

meow id[T](x T) T { x }

meow map_option[A, B](o Option[A], f paw(A) B) Option[B] {
  peek(o) {
    Some(x) => Some(f(x)),
    None => None
  }
}

meow max_of[T ordered](a T, b T) T {
  sniff (a > b) { a } scratch { b }
}

nya(map_option(Some(20), paw(x) { x + 1 }))   # => Some(21)
```

**Inference.** The type arguments of a call cannot be written: `f[int](x)` would
be an index. They are inferred, at each call, from the arguments, first to last:
each parameter's type is matched against the type of the argument given for it,
and the first argument to fix a type parameter decides it. A `paw` written as an
argument takes the types of its unannotated parameters from what is known by
then, so in `map_option(o, paw(x) { x + 1 })` the `x` is whatever `o` holds. A
constructor of a generic type infers its type arguments from its fields: `caught(1)`
is a `hunt[int]`, `Pair(1, "a")` a `Pair[int, string]`. A parameter nothing
determines (`missed` alone, an argument of unknown type) is left unknown, and an
unknown type fits anything, so `missed` is a `hunt[int]` wherever one is wanted.
Inference never fails, it falls back to unknown; a call whose arguments
disagree, `f(1, "a")` for `meow f[T](a T, b T)`, is an error at the argument that
disagrees.

**Opaque type parameters.** Inside a generic `meow` a type parameter is a type
nothing is known about. A value of type `T` can be passed, returned, stored in a
kitty and handed on, and that is all: it has no operators. `==` and `!=` need the
constraint `comparable`; `<`, `>`, `<=` and `>=` need `ordered`, which is
`comparable` too. `int` and `float` are `ordered`; a function is not
`comparable`. A call is refused when the type inferred for a constrained
parameter does not satisfy it.

```meow
meow same[T](a T, b T) bool { a == b }
# Hiss! cannot use == on T: a type parameter allows no operators unless it is
# constrained; write [T comparable]
```

`comparable` and `ordered` mean this only after a type parameter's name.

**Types.** Type arguments nest and combine with every other type form. A
`litter[int]` fits a `litter` and the other way round; it does not fit a
`litter[string]`, nor a `hunt[int]` a `hunt[string]`. A `peek` on an
`hunt[int]` binds the variant's fields at `int`, and must still cover every
variant. A generic `breed` is a template: `Pred[int]` is `paw(int) bool`.

**Erasure.** Type parameters exist only while the program is checked. A generic
`meow` is generated once and takes and gives values of no known type, so it
behaves as it would if no types were written; typed code that calls one has the
arguments and the result converted at the call. `meow export lean` and `meow
verify` skip a generic function, and say so.

`lick`, `picky`, `curl`, `knead`, `tail`, `append`, `reverse` and `sort` give
results the checker types from their arguments: `lick(xs, f)` is a `litter[B]`
for an `f` from `A` to `B`, `curl` gives its accumulator's type, `head` and
`stalk` a `hunt[A]`, and `settle` the `A` of a `hunt[A]`.

### Prelude

Two types are predeclared, which a program uses without declaring them. They are
the sum kitties a program could declare itself, and the checker, the code
generator and the interpreter know them as they know any other:

```meow
kitty Option[T] {
  Some(value: T)
  None
}

kitty Result[T, E] {
  Ok(value: T)
  Err(error: E)
}
```

`hunt[T]` is a value that may be missing, in place of a nil: `head(xs)` and
`stalk(xs, f)` give one, and `settle(opt, default)` takes the value out of it
(see [Built-in Functions](#built-in-functions)). `landing[T, E]` holds a value or
an error of type `E`. Both are matched, constructed and inferred as any
[generic sum kitty](#generics): `caught(1)` is a `hunt[int]`, `landed(1)` a
`landing[int, _]` and `tumbled("no")` a `landing[_, string]`, with the unknown part
filling in from where they are used, and a `peek` must cover every variant.

```meow
meow first_even(xs litter[int]) hunt[int] {
  stalk(xs, paw(x) { x % 2 == 0 })
}

nya(peek(first_even([1, 3, 4])) { caught(n) => n, missed => -1 }) # => 4
nya(settle(head([]), 0)) # => 0
nya(head([7, 8])) # => caught(7)
```

**One result type.** `landing[T, furball]` is the type `T | furball`, and is the
one case where `landing` is not an ordinary sum: its values are not variants, so
failures keep the representation they had. `landed(v)` returned from a function that
may fail is `v`, `tumbled(e)` is the failure of `e`, and `landed(p)` and `tumbled(p)` as
patterns match a value that is not a failure and a failure (see [Result
Types](#result-types)). For any other `E` (`landing[int, string]`,
`landing[Config, ParseError]`), the type is an ordinary sum: `landed(v)` and `tumbled(e)`
are values built with the constructors, and `peek` takes them apart. `?` does
not work on such a value, and the checker says so, naming `peek`: to pass an
`tumbled` on, write the arm that does it.

```meow
meow parse_age(s string) landing[int, string] {
  sniff (s == "") { tumbled("empty") } scratch {
    landed(len(s))
  }
}

meow describe(r landing[int, string]) string {
  peek(r) {
    landed(n) => "age " + voice(n),
    tumbled(why) => "no age: " + why
  }
}
```

**Taking a name over.** The predeclared names are not reserved. A program that
declares a type of the same name, or a variant of the same name, uses its own and
not the predeclared one: `kitty Option { Some(value), None }` is the program's
`Option` and `Some` is its variant, and the same for `Result`. Each of the two
is taken over whole: a program that declares a type with a variant `None` has
taken `Option` over, so `Some` is no longer predeclared either, and one that
declares a type with a variant `Ok` has taken `Result` over. `head` and `find`
still answer with values built from the variants named `Some` and `None`, which
a program's own `Option` of those names takes apart, though the program's
declaration is what the checker holds them to.

**What is not covered.** `landed(v)` and `tumbled(e)` are the failure form only in the
`bring` of a function declared to fail and as patterns over a result; a function
with no declared return type is never given the failure form by them. A
`landing[T, furball]` is a result, so it is not an operand and has to be handled
with `?`, `~>` or `peek` before it is used as a `T`.

### Self Expression

```ebnf
SelfExpr = "self" .
```

Refers to the current instance within a `groom` block. Only valid inside method bodies defined by `groom`.

### Expression Statement

```ebnf
ExprStmt = Expr newline .
```

Any expression can appear as a statement. Its value is discarded. A call that may fail is the exception: its result is not thrown away, so the compiler asks for it to be handled with `?` or `~>`.

```meow
meow check(x int) int | furball {
  sniff (x < 0) { hiss("negative") } scratch {
    x
  }
}

pounce meow run_checks(x int) int | furball {
  check(x)? # a failure ends run_checks here
  nya("checked")
  x
}

nya(run_checks(1) ~> 0) # prints checked, then 1
nya(run_checks(-1) ~> 0) # => 0
```

## Built-in Functions

### I/O

| Function | Signature | Description |
|----------|-----------|-------------|
| `nya` | `nya(args...)` | Print values (space-separated) with trailing newline |
| `scram` | `scram([status])` | End the program with `status` (0–255, default 0); a status outside that range is a defect |

### Error Handling

| Function | Signature | Description |
|----------|-----------|-------------|
| `hiss` | `hiss(args...)` → furball | Make an error: a message (`"Hiss! ..."`), or one value of a type of your own (see [Error Model](#error-model)). It is a value; `bring hiss(...)` is how a function fails |

### Type Conversion

| Function | Signature | Description |
|----------|-----------|-------------|
| `to_int` | `to_int(v)` → int | Convert float, bool, int, or string to int. A string must hold a whole number, and what it holds is a result: `to_int("42") ~> 0`. A float with no integer to give (NaN, infinite, too large) is a defect |
| `fluff` | `fluff(v)` → float | Convert int, float or string to float. A string must be a plain decimal number (not `nan`, an infinity, hexadecimal or `1_0`), and what it holds is a result |
| `voice` | `voice(v)` → string | Convert any value to its string representation |
| `to_bytes` | `to_bytes(s)` → list | UTF-8 bytes of a string as a list of ints (0 to 255) |
| `to_runes` | `to_runes(s)` → list | List of the one-character strings in a string |

### Collections

| Function | Signature | Description |
|----------|-----------|-------------|
| `len` | `len(v)` → int | Length of a string, list, or basket |
| `head` | `head(list)` → hunt | The first element as `caught(first)`, or `missed` when the list is empty |
| `stalk` | `stalk(list, fn)` → hunt | `caught` of the first element `fn` answers `yarn` for, or `missed`; `fn` answers a `bool`, and may not be one that can fail |
| `snag` | `snag(basket, key)` → hunt | The value under `key` as `caught(value)`, or `missed` when the key is not there |
| `settle` | `settle(option, default)` → value | The value in `caught(value)`, or `default` for `missed` |
| `tail` | `tail(list)` → list | All elements except the first (`[]` when there are none) |
| `append` | `append(list, value)` → list | New list with value appended |
| `sort` | `sort(list)` → list | Elements in ascending order; a defect when they are not all one comparable kind |
| `reverse` | `reverse(list)` → list | Elements in the opposite order |
| `pace` | `pace(start, end)` → list | The integers from `start` up to, but not including, `end` |
| `scent` | `scent(basket)` → list | The keys of a basket, sorted |

### Functional Operations

| Function | Signature | Description |
|----------|-----------|-------------|
| `lick` | `lick(list, fn)` → list | Map: apply `fn` to each element. A `fn` that may fail gives a litter of results |
| `picky` | `picky(list, fn)` → list | Filter: keep elements where `fn` returns `yarn`; `fn` answers a `bool`, and may not be one that can fail |
| `curl` | `curl(list, init, fn)` → value | Reduce: fold list with accumulator |
| `prowl` | `prowl(list, fn)` → nothing useful | Call `fn` on each element for its effect |
| `knead` | `knead(list, fn)` → list | Map, then join: `fn` gives a list for each element and the lists are concatenated |

### Strings

| Function | Signature | Description |
|----------|-----------|-------------|
| `upper` | `upper(s)` → string | Upper-case letters |
| `lower` | `lower(s)` → string | Lower-case letters |
| `trim` | `trim(s)` → string | Remove leading and trailing whitespace |
| `replace` | `replace(s, old, new)` → string | Replace every `old` with `new` |
| `pad` | `pad(s, width)` → string | Pad with spaces to `width` characters: on the right if positive, on the left if negative |
| `whiff` | `whiff(s, sub)` → bool | Report whether `s` contains `sub` |
| `track` | `track(s, sub)` → int | Character offset of the first `sub` in `s`, or `-1` |
| `shred` | `shred(s, sep)` → list | Split `s` on `sep` into a list of strings |
| `tangle` | `tangle(list, sep)` → string | Join a list of strings with `sep` |
| `nibble` | `nibble(s, start, end)` → string | Substring between two character positions |

### Math

| Function | Signature | Description |
|----------|-----------|-------------|
| `round` | `round(x, places)` → int or float | Round (an int comes back unchanged) to `places` decimal places (0 to 15), half away from zero |

### Testing

| Function | Signature | Description |
|----------|-----------|-------------|
| `judge` | `judge(condition [, message])` → () | Assert that a condition (a `bool`) holds; a failed assertion fails the test, or ends a program with status 1 |
| `expect` | `expect(actual, expected [, message])` → () | Assert that two values are equal |
| `refuse` | `refuse(condition [, message])` → () | Assert that a condition is falsy |
| `betray` | `betray(fn)` → report | Assert that calling `fn()` breaks a contract; the report of the broken `beg` or `vow` is the value (see [Contracts](#contracts-beg-and-vow)) |
| `seed` | `seed(values...)` → () | Add one fixed input to a `fuzz_` or `prop_` function's examples; does nothing elsewhere |

#### Property tests (`prop_`)

In a `*_test.nyan` file, a function named `prop_*` is a property: `meow test` runs it on generated inputs and reports the first input that makes it fail.

- Every parameter must have a type annotation, and there must be at least one parameter. A parameter's type must be one the test runner can generate: `int`, `float`, `bool`, `string` or `litter` (a list of ints). The generated ints include the smallest and the largest `int`, so a property that adds or multiplies them meets the overflow defect.
- The property passes for an input when its body returns without an unhandled `Furball` (a failed `judge`/`expect`/`refuse`, or any other error that propagates). An error that `~>` handles does not fail it. A defect is a failure too.
- Each property is run on 100 inputs, or `-prop-count <n>` (n is 1 or more). Edge values (0, -1, 1, the smallest and largest int; the empty string; the empty list) come first, so a short run always meets them. A generated string or list has 0 to 20 elements.
- Inputs come from a seed. `-seed <n>` fixes it, so two runs with the same seed see the same inputs; without it a fresh seed is drawn, and a failure always prints the seed that reproduces it.
- A failing input is shrunk: each argument, on its own, is made smaller (integers toward 0, strings and lists shorter) while the property still fails the same way, for at most 1,000 attempts. The report shows the shrunk input, the original one and the seed.
- `seed(values...)` written as a statement directly in the body adds an example. Examples run first and are not counted in the 100.

```meow
meow prop_order_is_symmetric(a int, b int) {
  seed(3, 4)
  judge((a < b) == (b > a))
}
```

## Error Model

A program meets two kinds of failure, and the language treats them differently.

An *error* is something the outside world does to a program: a missing file, text that is not a number, a server that does not answer. A correct program meets errors, so an error is a value the program can handle (a `Furball`), and a function that can fail says so in its signature. A *defect* is a mistake in the program itself: a function called in a way it said it would not accept, an operation that cannot be done, or an answer that breaks the function's own promise. A correct program does not make one, so nothing in the language handles it: the program stops with a report that says whose mistake it was. `Hiss!` opens the report of an error, which a program may handle; `Yowl!` opens the report of a contract defect, which ends the program.

The rest of this section follows an error from where it is made to where it is handled, and ends with the defects, which are not errors.

### Making errors

`hiss("message")` makes an error with the message `"Hiss! message"`. It makes it: it is a value, and `bring hiss("message")` is how a function fails. Calling `hiss` alone as a statement does not fail the function, so it is a compile error (the result is thrown away). Several arguments are joined with spaces; `hiss` adds no `", nya~"`, so the message appears exactly as the program wrote it.

`tumbled(e)` returned from a function declared `landing[T, furball]` or `T | furball` makes the same error as `hiss(e)`, and `landed(v)` returns `v`; see [Result Types](#result-types).

`hiss(V)` with exactly one argument whose value is of a type the program defined (a variant of a sum kitty, a kitty, or a collar) makes a *structured error*: a `Furball` that carries `V`. Its message is `V` written out with its type's name and its fields, a string in quotes: `BadDigit("x")` for a variant, `P{line: 3, col: 7}` for a kitty, `Code(404)` for a collar. Any other call, whether it has two or more arguments or only strings, numbers and the like, makes an error with a message alone.

A type that says how it reads as an error, by a method `mew() string`, is shown by what that returns. A value of such a type may be returned directly, without `hiss`: `bring Empty` fails the function when `Empty` is a variant of a type with `mew()`. A type without `mew()` is shown as it is written, and has to go through `hiss(V)`, so that a mistyped return does not turn into a failure by accident.

```meow
kitty ParseError {
  Empty,
  BadDigit(c: string)
}

groom ParseError {
  meow mew() string {
    "could not parse"
  }
}

meow parse(s string) int | furball {
  sniff (s == "") { Empty } scratch {
    sniff (s == "x") { hiss(BadDigit("x")) } scratch {
      to_int(s)?
    }
  }
}

nya(parse("") ~> err { voice(err) }) # => Hiss! could not parse
nya(parse("x") ~> err {
  peek(err) { BadDigit(c) => "bad " + c, _ => "other" }
}) # => bad x
```

What comes from outside the program is a result as well: `to_int("42")` and `fluff` of text, `file.snoop` and `file.stalk`, every call of `http`, and a Go function that returns an `error`. A conversion of something known to be a number, `to_int(3.7)`, cannot fail and is not a result.

### Declaring errors

A function that can fail says so with `| furball` (see [Result Types](#result-types)). The checker holds a function that declares a return type to it: if its body makes an error with `hiss` or a `mew()` value, or passes one on with `?`, the function must itself be declared `| furball` (or `furball` alone), and it is a compile error otherwise. A function with no return type, a lambda and the top level are not held to a declaration, but `?` works in them all. A failure an operation causes, such as a division by zero or an index out of range, is not an error: it is a defect.

### Error values

An error is a `Furball`, a value that carries the message string and, for a structured error, the value it was made with. It travels like any other value: it can be returned, put in a litter, bound to a name, passed on. It fails nothing until it is handled or passed on. A `peek` on an error, in a `~>` handler, tries its constructor patterns against the value the error carries: `BadDigit(c)` matches `hiss(BadDigit("x"))` and binds `c` to `"x"`. An error with a message alone matches no constructor, so a `peek` that names constructors needs a `_` arm.

An error is not a condition and not an operand: a `sniff` on one, `!` or `&&` or `||` on one, arithmetic, an index, a builtin handed one, or a call of one is a defect, because the program used something it had not handled. Handle it first with `?` or `~>`.

### Handling errors

Two forms deal with an error, `?` to pass it on and `~>` to turn it into a value:

- `expr?` passes it on: the enclosing function returns it to its caller (see [Try Expression](#try-expression)).
- `expr ~> fallback` evaluates `expr`; if it is an error, the result is `fallback` instead, as it stands (a function is not called).
- `expr ~> err { ... }` evaluates `expr`; if it is an error, runs the block with the `Furball` bound to `err`, and the block's value is the result. The block may end with another failure, which is then the result. See [Catch Expression](#catch-expression) for the grammar.

`~>` and `?` are the only two forms that turn a result into a value or pass it on, and `peek` with `landed(v)` and `tumbled(e)` is the third way to look at one: it takes the result apart and runs the arm that fits, with the value or the error bound. There is still no test of whether a value is a failure apart from handling it where it is used.

```meow
meow divide(a int, b int) int | furball {
  sniff (b == 0) { hiss("division by zero") } scratch {
    a / b
  }
}

nya(divide(10, 0) ~> 0) # => 0
nya(divide(10, 0) ~> err { "no: " + voice(err) })
# => no: Hiss! division by zero
meow twice(a int, b int) int | furball {
  divide(a, b)? * 2
}
nya(twice(8, 2) ~> 0) # => 8
nya(twice(8, 0) ~> -1) # => -1
```

### Reporting errors

An error that nothing handles and that reaches the top of the program ends it, and is written to standard error prefixed with the position of the statement that was running, in the same `file:line:column` form the compiler's own errors use:

```text
probe.nyan:12:3: Hiss! Cannot read "3 " as an Int, nya~
```

The prefix is on the report only. A `Furball` handled with `~>` carries the message alone, so a program that prints or matches one sees it as it was made. A structured error reports the value it carries, or what its `mew()` says.

### Defects

A *defect* is a mistake in the program itself, which a correct program does not make. It is not a `Furball`: `~>` does not see it, so it cannot be turned into a default or into a value, and it ends the program with exit status 3 and a report. There is no form that catches a defect and carries on; the test runner and the playground are the places that stop at one without ending the process. The defects are:

- a broken `beg` or `vow` (see [Contracts](#contracts-beg-and-vow)), reported with `Yowl!` and a report that says whose mistake it was;
- an operation that cannot be done: a division by zero, an integer overflow (a result that does not fit in an `int`), an index out of range (or a key of the wrong kind), recursion that is too deep, a number that has no integer to give;
- a builtin used wrongly: `len(42)`, a `sort` of mixed kinds, `replace` with an empty `old`, a call into a Go package made with the wrong kind of value or a method it does not have;
- an error used as something it is not: a condition, an operand, an index, an argument to a builtin, a function to call;
- a name read before it is bound.

A failed `judge`, `expect` or `refuse` is not a defect: it fails the test it is in, and ends a program with status 1.

What an error is and what a defect is decides how a condition is written: a condition that depends on outside input is checked and made an error with `hiss`, and a contract guards what lies behind that check. See [Contracts or errors](#contracts-or-errors).

A program's exit status says how it ended:

| Status | Meaning |
|--------|---------|
| 0 | ran to the end, or `scram(0)` |
| 1 | an error nothing handled (a `?` at the top of the program, a failed `judge`), a build that failed, or a test run with a failure |
| 3 | a defect: a contract was broken, an operation could not be done, a builtin was misused |
| any other 0 to 255 | what the program gave to `scram` |
| 2 | never used by meow: the Go runtime ends a program with 2 for a panic of its own, for example one in a goroutine of a package taken in with `nab go` |

## Program Structure

A Meow program is a single `.nyan` file containing a sequence of top-level statements. The generated Go code follows this structure:

```go
package main

import meow "github.com/135yshr/meow/runtime/meowrt"
import meow_file "github.com/135yshr/meow/runtime/file"    // from nab "file"
import meow_http "github.com/135yshr/meow/runtime/http"    // from nab "http"
import meow_testing "github.com/135yshr/meow/runtime/testing" // from nab "testing"

// user-defined functions

func main() {
    // top-level statements
}
```

## Truthiness

There is none. A condition is a `bool`: the condition of `sniff`, the guard of
a `peek` arm, and the operands of `!`, `&&` and `||`. Where the checker can tell
that one is not, the program is rejected, so write the comparison out
(`n != 0`, `len(s) > 0`). Where the type is not known until the program runs
(an unannotated lambda parameter, say), the value is checked when it is used,
and one that is not a `bool` is a defect: `Hiss! condition must be bool, got Int`.
`&&` and `||` always give a `bool`.

The assertions `judge` and `refuse` are the one place a value stands for a
condition without being a `bool`: `judge` passes for any value except `hairball`,
`()`, zero, the empty string, an empty litter or basket, and a furball, and
`refuse` passes for exactly those.
