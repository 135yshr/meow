# Whisker Language Specification

This document defines the syntax and semantics of the Whisker programming
language.

Whisker is a plain-spoken dialect of Meow. It shares Meow's compiler, runtime
and semantics, and reads like Go: a handful of reserved words, `fn` for every
function, `type` for every type declaration. A Whisker program and a Meow
program that mean the same thing compile to the same Go code. Source files use
the `.wsk` extension and are encoded in UTF-8. The `whisker` command, which
builds and runs them, is added by #183.

Where this document says nothing about a construct's behavior, Whisker behaves
as Meow does; the [Meow specification](../spec.md) is the reference for the
shared semantics. The table in [Correspondence with Meow](#correspondence-with-meow)
maps each Meow keyword to its Whisker form.

Error messages keep Meow's voice: `Hiss! Division by zero, nya~`.

## Notation

This specification uses Extended Backus-Naur Form (EBNF):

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

Source code is UTF-8 encoded text in `.wsk` files. Newlines terminate
statements; semicolons are not used. A line that begins with `|>` continues the
expression on the line above (see [Pipe Expression](#pipe-expression)).

## Lexical Elements

### Comments

```ebnf
LineComment  = "//" { any_char } newline .
BlockComment = "/*" { any_char } "*/" .
```

A line comment starts with `//` and runs to the end of the line. A block
comment starts with `/*`, ends with the first `*/`, and may span lines. Block
comments do not nest. Comments are treated as whitespace.

`#` is not a comment in Whisker.

### Reserved Words

Exactly these 11 words are reserved. None of them can be used as a name:

```ebnf
keyword = "let" | "fn"    | "return"   | "if"    | "else"   | "for"
        | "break" | "continue" | "match" | "type" | "import" .
```

`let x = 1` binds `x`; `let for = 1` is a syntax error.

### Contextual Keywords

These words have a meaning in one position only, and are ordinary names
everywhere else:

| Word | Where it means something | Meaning |
|------|--------------------------|---------|
| `struct` | after `type Name` | a struct (or sum) type |
| `interface` | after `type Name` | an interface type |
| `pure` | before `fn` at the start of a declaration | a pure function |
| `requires`, `ensures` | after a function's or method's signature, before its body | a precondition, a postcondition |
| `result` | inside an `ensures` clause | the value the function returns |
| `in` | after the loop variables of `for` | the subject of a loop |
| `go` | directly after `import` | the path names a Go package |

`let in = 1`, `let struct = 2`, `let pure = 3` and `let requires = 4` are valid bindings.

### Predeclared Identifiers

These names are bound before the program starts. They are not reserved: a
program may bind any of them again, and the new binding hides the predeclared
one for the rest of its scope.

| Kind | Names |
|------|-------|
| Constants | `true` `false` `nil` |
| Functions | `print` `fail` `map` `filter` `reduce` and the other [built-in functions](#built-in-functions) |
| Types | `int` `int8` `int16` `int32` `int64` `uint` `uint8` `uint16` `uint32` `uint64` `float` `float32` `float64` `byte` `rune` `bool` `string` `error` `list` `dict` |

```whisker
let print = 1      // valid: print is now an int in this scope
let true = 0       // valid, though unwise
```

Meow's keywords are ordinary names in Whisker: `let nyan = 1` is valid, and
`nya("x")` calls whatever the program bound to `nya` (an undefined-name error
if nothing was).

### Identifiers

```ebnf
identifier = letter { letter | digit } .
letter     = "a" ... "z" | "A" ... "Z" | "_" .
digit      = "0" ... "9" .
```

Identifiers name bindings, functions, types, fields and methods. By
convention, values and functions use `snake_case` and types use `PascalCase`.

### Integer Literals

```ebnf
int_lit = digit { digit } .
```

An integer literal is a sequence of decimal digits. Its value is exact; the
type it takes is decided by where it is used (see [Integers](#integers)). A
literal may be as large as `18446744073709551615`, the largest `uint64`.

### Float Literals

```ebnf
float_lit = digit { digit } "." digit { digit } .
```

### String Literals

```ebnf
string_lit = '"' { char | escape } '"' .
escape     = "\" ( '"' | "\" | "n" | "t" | "r" ) .
```

### Operators and Delimiters

```text
Operators:
  +    -    *    /    %
  =    ==   !=   <    >    <=   >=
  &&   ||   !
  |>   .    ..   =>

Delimiters:
  (    )    {    }    [    ]    ,    :
```

Operator precedence, from loosest to tightest:

| Precedence | Operators |
|------------|-----------|
| 1 | `\|\|` |
| 2 | `&&` |
| 3 | `==` `!=` |
| 4 | `<` `>` `<=` `>=` |
| 5 | `\|>` |
| 6 | `+` `-` |
| 7 | `*` `/` `%` |
| 8 | unary `!` `-` |
| 9 | call `()`, index `[]`, member `.` |

## Types

Whisker has Meow's gradual type system. Values carry their type at run time;
an annotation lets the checker refuse a wrong program before it runs and lets
the compiler generate native Go code. Annotations are optional on bindings and
lambda parameters, and required on the parameters and the result of a named
function that returns a value.

### Primitive Types

| Type | Description |
|------|-------------|
| `int` | 64-bit signed integer; the default integer type |
| `int8` `int16` `int32` `int64` | signed integers of that many bits |
| `uint` | 64-bit unsigned integer |
| `uint8` `uint16` `uint32` `uint64` | unsigned integers of that many bits |
| `byte` | alias for `uint8` |
| `rune` | alias for `int32` |
| `float` | alias for `float64` |
| `float32` `float64` | IEEE 754 floating point of that many bits |
| `bool` | `true` or `false` |
| `string` | UTF-8 text |

An alias and the type it names are the same type: a `byte` is a `uint8`.

### Other Types

| Type | Description | Meow |
|------|-------------|------|
| `error` | an error value (a Furball) carrying a message | `furball` |
| `list` | ordered collection: `[1, 2, 3]` | `litter` |
| `dict` | string-keyed dictionary: `{"key": value}` | `basket` |
| `fn(T1, T2) R` | a function type | `paw(T1, T2) R` |
| `nil` | the absence of a value | `catnap` |

```ebnf
TypeExpr     = identifier | FuncTypeExpr .
FuncTypeExpr = "fn" "(" [ TypeExpr { "," TypeExpr } ] ")" [ TypeExpr ] .
```

A type name is an identifier: a predeclared type, or one the program declared
with `type`.

## Integers

### Default type

An integer literal whose type nothing decides is an `int`:

```whisker
let n = 42          // int
let b uint8 = 42    // uint8: the annotation decides
```

A literal used with a value of a known integer type takes that type, as an
untyped constant does in Go:

```whisker
let x uint8 = 200
let y = x + 1       // the 1 is a uint8; y is a uint8
```

### Mixing types is an error

Arithmetic and comparison need both operands to have the same integer type.
Mixing two different integer types — signed with unsigned, or two sizes — is a
compile error. Convert one of them explicitly.

```whisker
let a int = 1
let b uint = 2
a + b               // Hiss! mismatched types int and uint, nya~
a + int(b)          // 3
```

`int` and `float` mix as they do in Meow. The sized types (`int8` ... `uint64`,
`float32`) mix with nothing but themselves.

### Out-of-range literals are an error

A literal that does not fit the type it takes is a compile error:

```whisker
let b uint8 = 300   // Hiss! 300 overflows uint8, nya~
let u uint = -1     // Hiss! -1 overflows uint, nya~
```

### Overflow wraps around

Arithmetic that leaves the range of its type at run time wraps around, as it
does in Go:

```whisker
let x uint8 = 255
print(x + 1)        // 0

let y int8 = 127
print(y + 1)        // -128
```

### Conversions

A type's name called with one argument converts the argument to that type:
`int(v)`, `float(v)`, `string(v)`, `uint8(v)`, `int64(v)`, `float32(v)`. This
is the only way to convert; Whisker has no `to_int`, `to_float` or
`to_string`.

`string(v)` gives any value as it prints, except a non-empty list of
bytes from `to_bytes`, which it turns back into the text. A numeric type takes a number or a
string, and `int` also takes a bool, as 1 or 0. The names are function values
too, and `map(xs, int)` takes the same inputs as `int(x)`. A string is read as a number of that type. Text that is not one, or
one outside the type's range, is a Furball:

```whisker
print(string(42) + "!")   // 42!
print(int("42") + 1)      // 43
print(float(" 3.5 "))     // 3.5
print(recover(uint8("300"), 0)) // 0
```

Between numbers, converting an integer to a smaller integer type keeps the
low bits; converting between signed and unsigned of the same size reinterprets
the bits. Converting a float to an integer truncates toward zero.

```whisker
let big = 300
print(uint8(big))   // 44
let n = 200
print(int8(n))      // -56
print(int(3.9))     // 3
```

Converting an integer literal that does not fit the target type is a compile
error, as it is in Go: `uint8(300)` written with the literal itself is refused;
`uint8(big)` with a value known only at run time wraps.

### Division by zero

Integer division or remainder by zero does not stop the program. It is a
Furball, which `recover` catches like any other:

```whisker
let z uint = 0
print(recover(1 / z, 0))  // 0
print(1 / z)              // Hiss! Division by zero, nya~
```

### Values without an annotation

A sized integer keeps its type wherever it goes, including through bindings,
parameters and lists that carry no annotation. `print` shows its value in
full:

```whisker
let max uint64 = 18446744073709551615
let copy = max
print(copy)         // 18446744073709551615
```

## Expressions

### Literals and Names

`true`, `false` and `nil` are the predeclared constants. A name evaluates to
the value it is bound to.

Values print as they do in Meow, since the runtime is shared: `print(nil)`
prints `catnap`, and an error prints its `Hiss! … nya~` message.

### Unary and Binary Expressions

```ebnf
UnaryExpr  = ( "!" | "-" ) Expr .
BinaryExpr = Expr binary_op Expr .
binary_op  = "+" | "-" | "*" | "/" | "%" | "==" | "!=" | "<" | ">" | "<=" | ">="
           | "&&" | "||" .
```

`+` also joins strings.

### Call Expression

```ebnf
CallExpr = Expr "(" [ Expr { "," Expr } ] ")" .
```

Calling a named function with fewer arguments than it takes is a partial
application: `add(5)` is a function waiting for the rest.

### Lambda Expression

```ebnf
LambdaExpr = "fn" "(" [ ParamList ] ")" Block .
```

A lambda is `fn` without a name, and declares no result type: its result type
is inferred, as Meow's `paw`'s is. A body that is one expression yields that
expression. A longer body yields what `return` hands back, or, when it ends
with an expression statement, that expression's value.

```whisker
let double = fn(x) { x * 2 }
let add = fn(a int, b int) { return a + b }
let twice = fn(x) {
  let y = x * 2
  y                  // the result
}
```

### Index and Member Expressions

```ebnf
IndexExpr  = Expr "[" Expr "]" .
MemberExpr = Expr "." identifier .
```

### Pipe Expression

```ebnf
PipeExpr = Expr "|>" Expr .
```

Passes the left value as the first argument of the right side:

```whisker
x |> f(y)       // f(x, y)
x |> f          // f(x)
```

A line that begins with `|>` continues the expression on the line directly
above it:

```whisker
[1, 2, 3, 4]
  |> filter(fn(x) { x % 2 == 0 })
  |> map(fn(x) { x * x })
  |> print
```

### Recover

```ebnf
RecoverExpr = "recover" "(" Expr "," Expr ")"
            | Expr "|>" "recover" "(" Expr ")" .
```

`recover(x, fallback)` is `x`, unless `x` fails; then it is `fallback`. A
function as the fallback receives the error. `x |> recover(fallback)` is the
same, written at the end of a pipe.

```whisker
recover(risky(), 0)
recover(risky(), fn(err error) { handle(err) })
risky() |> parse() |> recover(0)
```

`recover` looks like a call but is not one: `x` is watched while it is worked
out, so a failure anywhere inside it is caught, including one raised in a typed
function. A program that declares a function or type named `recover`
anywhere, or binds the name in scope, calls its own instead. Meow writes this `x ~> fallback`; Whisker has no `~>`.

### Match Expression

```ebnf
MatchExpr = "match" Expr "{" { MatchArm } "}" .
MatchArm  = Pattern [ "if" Expr ] "=>" Expr [ "," ] .
Pattern   = CtorPattern | LitPattern | RangePattern | "_" .
CtorPattern  = Constructor "(" [ SubPattern { "," SubPattern } ] ")" .
RangePattern = PrimaryExpr ".." PrimaryExpr .
LitPattern   = PrimaryExpr .
```

Patterns, guards and exhaustiveness are Meow's (`peek`). A name in a pattern
is compared with the subject rather than bound to it; only a lower-case name in
a field of a constructor pattern binds. A guard is written with `if`:

```whisker
match n {
  0 => "zero",
  _ if n < 0 => "negative",
  1..9 => "small",
  _ => "large"
}
```

## Statements

### Binding

```ebnf
LetStmt = "let" identifier [ TypeExpr ] "=" Expr newline
        | identifier "=" Expr newline .
```

`let` binds a name. As in Meow, a binding cannot be rebound, and `x = 1`
without `let` declares `x` just as `let x = 1` does.

### Function Declaration

```ebnf
FuncStmt  = [ "pure" ] "fn" identifier "(" [ ParamList ] ")" [ TypeExpr ]
            { Contract } Block .
Contract  = ( "requires" | "ensures" ) Expr .
ParamList = Param { "," Param } .
Param     = identifier [ TypeExpr ] .
Block     = "{" { Stmt } "}" .
```

Grouped parameters share the type that follows them: in `fn add(a, b int)`,
both are `int`.

A `pure fn` may call only other pure functions and side-effect-free builtins;
calling `print` from one is a compile error.

Between the signature and the body, any number of contract clauses may be
written: `requires <expr>` is a precondition, `ensures <expr>` a postcondition,
and inside an `ensures` clause `result` is the returned value. The clauses keep
the order they were written in, may share the signature's line or sit on lines
of their own, and are allowed on named functions and methods, not on a lambda.
`whisker fmt` writes each clause on its own line, indented two spaces, with the
opening brace on a line of its own.

```whisker
pure fn abs(x int) int
  requires x > -9223372036854775807
  ensures result >= 0
{
  if x < 0 { return -x }
  return x
}
```

Every clause is checked each time the function runs: the `requires` clauses on
the way in, in order, and the `ensures` clauses on the value about to be
returned, whichever `return` it comes from. A violation is an error carrying
`Hiss! abs: requires x > 0 was violated, nya~` or `Hiss! abs: ensures result >=
0 was violated (result = -3), nya~`, which `recover` catches. A clause must be a
`bool`, may call only pure functions and side-effect-free builtins, and sees the
parameters and the top-level bindings but not the locals of the body. `result`
exists only in `ensures`, in a function that returns a value, and a parameter
called `result` clashes with it.

`whisker test` tries the contract of each `pure fn` in the file under test that
has an `ensures` and whose parameters are all annotated with a type that can be
generated, on 100 inputs, discarding those that do not satisfy a `requires`.
`whisker verify` asks z3 whether any input satisfies every `requires` and still
breaks an `ensures`, and reports `proved`, `counterexample`, `unknown` or
`skipped` for each function; it is described in `meow verify` in the Meow
specification.

A function that declares a result type and whose body is exactly one
expression statement returns that expression, as a lambda does: `return` may
be left out. What counts is one expression, not one line, so a pipe that spans
lines qualifies. A body of more than one statement still needs `return`, and a
function without a result type returns nothing, whatever its body ends with.
The same holds for methods.

```whisker
fn greet(name string) string {
  return "Hello, " + name + "!"
}

pure fn square(x int) int { x * x }   // the same as { return x * x }

fn total(xs list) int {
  xs
    |> filter(fn(x) { x > 0 })
    |> reduce(0, fn(a, x) { a + x })
}
```

### Return Statement

```ebnf
ReturnStmt = "return" [ Expr ] newline .
```

### If Statement

```ebnf
IfStmt = "if" Expr Block [ "else" ( IfStmt | Block ) ] .
```

The condition is written without parentheses and must be a `bool`.

```whisker
if n % 15 == 0 {
  print("FizzBuzz")
} else if n % 3 == 0 {
  print("Fizz")
} else {
  print(n)
}
```

### For Statement

```ebnf
ForStmt   = "for" [ Expr ] Block
          | "for" identifier [ "," identifier ] "in" RangeExpr Block .
RangeExpr = Expr [ ".." Expr ] .
BreakStmt    = "break" .
ContinueStmt = "continue" .
```

| Form | Meaning |
|------|---------|
| `for cond { … }` | repeat while `cond` holds |
| `for { … }` | repeat until `break` |
| `for x in xs { … }` | each element of a list, or each key of a dict |
| `for i, x in xs { … }` | index and element (key and value for a dict) |
| `for i in a..b { … }` | `a` to `b`, inclusive |
| `for i in n { … }` | `0` to `n - 1` |

`break` leaves the nearest loop; `continue` starts its next turn.

```whisker
for x in [1, 2] { print(x) }
for i in 1..3 { print(i) }
```

### Import Statement

```ebnf
ImportStmt = "import" [ "go" ] [ identifier ] string_lit newline .
```

`import "file"` brings in a standard library package under its own name.
`import go "github.com/x/y"` brings in a Go package. A name before the path
renames the package: `import f "file"`, `import go yml "gopkg.in/yaml.v3"`.

### Type Declarations

```ebnf
TypeDecl      = "type" identifier ( AliasDecl | NewTypeDecl | StructDecl | InterfaceDecl ) .
AliasDecl     = "=" TypeExpr newline .
NewTypeDecl   = TypeExpr newline .
StructDecl    = "struct" "{" ( { Field [ "," ] newline } | { Variant [ "," ] newline } ) "}" .
Field         = identifier TypeExpr .
Variant       = identifier [ "(" [ VariantField { "," VariantField } ] ")" ] .
VariantField  = identifier [ TypeExpr ] .
InterfaceDecl = "interface" "{" { MethodSig } "}" .
MethodSig     = identifier "(" [ ParamList ] ")" [ TypeExpr ] newline .
```

| Form | Meaning | Meow |
|------|---------|------|
| `type A = int` | `A` is another name for `int` | `breed` |
| `type A int` | `A` is a new type, distinct from `int` | `collar` |
| `type P struct { x int }` | a struct | `kitty` |
| `type S interface { area() float }` | an interface | `pose` |

A new type is not interchangeable with the type it is made from: passing an
`Age` where an `int` is wanted is a compile error. `Age(3)` makes one, and
`.value` reads the value inside. An alias is the same type as what it names.

A struct makes a constructor of the same name that takes the fields in order:

```whisker
type Point struct {
  x int
  y int
}

let p = Point(3, 7)
print(p.x)          // 3
```

A struct body whose first entry is a name without a type lists variants, and
the type is a sum type: each value is exactly one of the variants. A variant
takes its fields in parentheses.

```whisker
type Shape struct {
  Circle(radius float)
  Rect(w float, h float)
  Dot
}
```

A type satisfies an interface when it has every method the interface names,
with the same parameter and result types.

### Methods

```ebnf
MethodDecl = "fn" "(" identifier identifier ")" identifier "(" [ ParamList ] ")" [ TypeExpr ] Block .
```

A method names its receiver before the method name. In the body, the receiver
name is the value the method was called on.

```whisker
type User struct { name string, age int }

fn (u User) show() string {
  return u.name + " (age " + string(u.age) + ")"
}

type Age int
fn (a Age) next() Age { Age(a.value + 1) }
```

Methods may be declared for a struct, a sum type or a new type.

### Expression Statement

Any expression can stand as a statement. Its value is discarded; a failure it
holds is not, and ends the program unless caught.

## Built-in Functions

Built-ins are [predeclared identifiers](#predeclared-identifiers) and can be
rebound.

| Whisker | Meow | Purpose |
|---------|------|---------|
| `print(args...)` | `nya` | print values |
| `fail(args...)` | `hiss` | raise an error |
| `try(fn)` | `gag` | call `fn`, turning a failure into an error value |
| `is_error(v)` | `is_furball` | whether `v` is an error |
| `exit([status])` | `scram` | end the program |
| `map(list, fn)` | `lick` | transform each element |
| `filter(list, fn)` | `picky` | keep the elements `fn` accepts |
| `reduce(list, init, fn)` | `curl` | fold a list into one value |
| `contains(s, sub)` | `whiff` | whether `s` contains `sub` |
| `index_of(s, sub)` | `track` | character offset of `sub` in `s`, or `-1` |
| `split(s, sep)` | `shred` | split `s` around `sep` |
| `join(list, sep)` | `tangle` | join strings with `sep` |
| `slice(s, start, end)` | `nibble` | substring by character position |
| `assert(cond [, msg])` | `judge` | test assertion |
| `assert_eq(got, want [, msg])` | `expect` | test assertion |
| `assert_not(cond [, msg])` | `refuse` | test assertion |
| `int(v)` `float(v)` `string(v)` | `to_int` `to_float` `to_string` | conversion by the type's name |
| `len` `head` `tail` `append` `to_bytes` `to_runes` `upper` `lower` `trim` `replace` `pad` `sort` `reverse` `round` `seed` | same | as in Meow |

Members of imported packages (`file.snoop`, `http.pounce`, ...) keep their
Meow names.

### Property tests

In a `*_test.wsk` file, a function named `prop_*` is a property. `whisker test`
runs it on generated inputs and reports the first that makes it fail.

- Every parameter needs a type annotation, and there must be at least one. The
  types that can be generated are `int`, `float`, `bool`, `string` and `list`
  (of ints).
- An input passes when the body returns with no unhandled error. An error that
  `recover` catches is not a failure; a panic is.
- It runs on 100 inputs, or `-prop-count <n>` (1 or more). Edge values come
  first. A generated string or list has 0 to 20 elements.
- `-seed <n>` fixes the inputs; a failure always prints the seed.
- A failing input is shrunk, each argument on its own, in at most 1,000
  attempts. The report shows the shrunk input, the original and the seed.
- `seed(values...)` as a statement of the body adds an example that runs first
  and is not counted. It is worked out before the generated inputs and before
  the body, so its values may not use a parameter or a name the body binds at
  its top level; a top-level name of the file may be used.

## Correspondence with Meow

Every one of Meow's 37 keywords, and what it is in Whisker. **Reserved** means
a Whisker reserved word; **contextual**, a contextual keyword; **predeclared**,
a predeclared identifier; **syntax**, a form written without a word of its
own; **removed**, no counterpart.

| Meow | Whisker | Kind |
|------|---------|------|
| `nyan` | `let` | reserved |
| `meow` | `fn` | reserved |
| `bring` | `return` | reserved |
| `sniff` | `if` | reserved |
| `scratch` | `else` | reserved |
| `purr` | `for` | reserved |
| `bolt` | `break` | reserved |
| `slink` | `continue` | reserved |
| `peek` | `match` | reserved |
| `nab` | `import` | reserved |
| `paw` | `fn(…) { … }` | syntax |
| `nya` | `print` | predeclared |
| `lick` | `map` | predeclared |
| `picky` | `filter` | predeclared |
| `curl` | `reduce` | predeclared |
| `hiss` | `fail` | predeclared |
| `catnap` | `nil` | predeclared |
| `yarn` | `true` | predeclared |
| `hairball` | `false` | predeclared |
| `int` | `int` | predeclared |
| `float` | `float` | predeclared |
| `string` | `string` | predeclared |
| `bool` | `bool` | predeclared |
| `furball` | `error` | predeclared |
| `litter` | `list` | predeclared |
| `basket` | `dict` | predeclared |
| `kitty` | `type X struct { … }` | contextual (`struct`) |
| `pose` | `type X interface { … }` | contextual (`interface`) |
| `trill` | `pure fn` | contextual (`pure`) |
| `beg` | `requires` | contextual (`requires`) |
| `vow` | `ensures` | contextual (`ensures`) |
| `prey` | `result` | contextual (`result`) |
| `breed` | `type X = T` | syntax |
| `collar` | `type X T` | syntax |
| `groom` | `fn (x X) m() { … }` | syntax |
| `self` | the receiver's name | removed |
| `flaunt` | — | removed |

Meow's operators `|=|` (pipe) and its comments `#` and `-~ … ~-` are written
`|>`, `//` and `/* … */` in Whisker. Every other operator is the same.
