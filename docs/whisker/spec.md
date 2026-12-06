# Whisker Language Specification

This document defines the syntax and semantics of the Whisker programming
language.

Whisker is a small, gradually typed language that reads like Go: a handful of
reserved words, `fn` for every function, `type` for every type declaration,
and no semicolons. Source files use the `.wsk` extension and are encoded in
UTF-8. The `whisker` command transpiles a program to Go and builds it into a
native binary with the Go toolchain; `whisker run` builds and runs it in one
step.

A call that can fail gives a value that holds either its result or the failure,
and the program handles it where it is used with `?` or `catch` (see [Error
Model](#error-model)). A failure that nothing handles ends the program with a
message such as `error: Cannot read "x" as an Int`.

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
expression on the line above (see [Pipe Expression](#pipe-expression)). The
compiler reads one `.wsk` file at a time.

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

Eleven words are reserved, and none of them can be used as a name. Eight are keywords:

```ebnf
keyword = "let" | "fn"    | "return"   | "if"    | "else"   | "match"
        | "type" | "import" .
```

`for`, `break` and `continue` are reserved too, but only so that the compiler can refuse them: a loop is a compile error that names `map`, `filter`, `fold`, `each` and recursion instead.

`x := 1` binds `x`; `match := 1` is a syntax error. `let` is reserved but begins
nothing: it was once how a binding was written, and it is kept only so that
`let x = 1` can be refused with a pointer to `x := 1`. It cannot be a name
either, so `let := 1` and `fn let()` are errors too.

### Contextual Keywords

These words have a meaning in one position only, and are ordinary names
everywhere else:

| Word | Where it means something | Meaning |
|------|--------------------------|---------|
| `struct` | after `type Name` | a struct (or sum) type |
| `interface` | after `type Name` | an interface type |
| `effect` | before `fn` (and in a function type, interface method or lambda) | a function with side effects |
| `catch` | after an operand | catches a failure of what is before it, see [Catch](#catch) |
| `requires`, `ensures` | after a function's or method's signature, before its body | a precondition, a postcondition |
| `result` | inside an `ensures` clause | the value the function returns |
| `go` | directly after `import` | the path names a Go package |
| `comparable`, `ordered` | after a type parameter's name, in `[T ...]` | a [constraint](#generics) on the type parameter |

`struct := 2`, `effect := 3`, `requires := 4` and `catch := 5` are valid bindings.

### Predeclared Identifiers

These names are bound before the program starts. They are not reserved: a
program may bind any of them again, and the new binding hides the predeclared
one for the rest of its scope.

| Kind | Names |
|------|-------|
| Constants | `true` `false` |
| Functions | `print` `err` `map` `filter` `fold` and the other [built-in functions](#built-in-functions) |
| Types | `Int` `Float` `Bool` `String` `Error` `list` `dict` `Option` `Result` |
| Constructors | `Some` `None` `Ok` `Err` (the variants of `Option` and `Result`, see [Prelude](#prelude)) |

```whisker
print := 1      // valid: print is now an int in this scope
true := 0       // valid, though unwise
```

### Identifiers

```ebnf
identifier = letter { letter | digit } .
letter     = "a" ... "z" | "A" ... "Z" | "_" .
digit      = "0" ... "9" .
```

Identifiers name bindings, functions, types, fields and methods. By
convention, values and functions use `camelCase` (no underscore) and types use `PascalCase`.

### Integer Literals

```ebnf
int_lit = digit { digit } .
```

An integer literal is a sequence of decimal digits. Its value is exact; the
type is always `Int` (see [Integers](#integers)). A literal larger than
`9223372036854775807`, the largest `Int`, is a compile error.

### Float Literals

```ebnf
float_lit = digit { digit } "." digit { digit } .
```

A float literal has a decimal point with digits on both sides, and is a 64-bit
IEEE 754 number.

### String Literals

```ebnf
string_lit = '"' { char | escape } '"' .
escape     = "\" ( '"' | "\" | "n" | "t" | "r" ) .
```

### Operators and Delimiters

```text
Operators:
  +    -    *    /    %
  :=   =    ==   !=   <    >    <=   >=
  &&   ||   !
  |>   >>   <<   .    ..   =>   ?

Delimiters:
  (    )    {    }    [    ]    ,    :    |
```

`|` is written in two places: between a function's result type and the error
type it may fail with (see [Result Types](#result-types)), and after the value
of a [record update](#record-update), `{ u | age: 21 }`. In an expression a `|`
can only be the second.

`:=` binds a name (see [Binding](#binding)). `=` is written in a type
declaration (`type Pred = fn(Int) Bool`) and nowhere else; it is kept free for
a future assignment.

Operator precedence, from loosest to tightest:

| Precedence | Operators |
|------------|-----------|
| 1 | `catch` |
| 2 | `\|\|` |
| 3 | `&&` |
| 4 | `==` `!=` |
| 5 | `<` `>` `<=` `>=` |
| 6 | `>>` `<<` |
| 7 | `\|>` |
| 8 | `+` `-` |
| 9 | `*` `/` `%` |
| 10 | unary `!` `-` |
| 11 | call `()`, index `[]`, member `.` |

All binary operators associate to the left. `>>` and `<<` are one level looser
than the pipe, so `f >> g |> h` is `f >> (g |> h)`.

## Types

Whisker is gradually typed. Every value carries its type at run time, so a
program whose bindings and lambda parameters carry no annotations still runs,
and a wrong operation is an error when it happens. An annotation states a type ahead of time: the checker
then refuses a program that contradicts it before it runs, and the compiler
generates native Go code for the annotated parts instead of code that handles
any value. Where an annotation is left out, the type is inferred when it can
be, and is otherwise unknown until the program runs.

Annotations are optional on bindings and lambda parameters, and required on
the parameters of a named function and on its result when it returns a value.

### Primitive Types

| Type | Description |
|------|-------------|
| `Int` | 64-bit signed integer; the only integer type |
| `Float` | IEEE 754 binary64; the only floating-point type |
| `Bool` | `true` or `false` |
| `String` | UTF-8 text |
| `Unit` | the type of what has no value |

There are no other numeric types. `int8`, `int16`, `int32`, `int64`, `uint`,
`uint8`, `uint16`, `uint32`, `uint64`, `byte`, `rune`, `float32` and `float64`
are not names of anything: writing one is a compile error that says to write
`Int` (or `Float`).

### Other Types

| Type | Description |
|------|-------------|
| `Error` | an error value carrying a message (see [Error Model](#error-model)) |
| `list` | ordered collection: `[1, 2, 3]` |
| `dict` | string-keyed dictionary: `{"key": value}` |
| `fn(T1, T2) R` | a function type |
| `Unit` | the type of what has no value, with the one value `()` |

A list written out with one kind of element in it is a list of that kind, and
one written with several holds anything: `[1, 2, 3]` holds ints, `[1, "a"]`
holds whatever it holds. Nothing is refused for being mixed; what changes is
only how much is known about an element before the program runs.

The program declares further types with `type`: aliases, new types, structs,
sum types and interfaces (see [Type Declarations](#type-declarations)).

### Type Expressions

```ebnf
TypeExpr     = identifier [ TypeArgs ] | FuncTypeExpr .
TypeArgs     = "[" TypeExpr { "," TypeExpr } "]" .
FuncTypeExpr = "fn" "(" [ TypeExpr { "," TypeExpr } ] ")" [ ResultType ] .
ResultType   = TypeExpr [ "|" ErrorType ] .
ErrorType    = "error" | identifier .
```

A type name is an identifier: a predeclared type, or one the program declared
with `type`. A generic type is written with its type arguments in brackets:
`List[Int]`, `Dict[String]`, `Option[Int]`, and they nest, `List[Option[Int]]`.
`list` and `dict` take one argument, the type of what they hold (a `dict` is
keyed by strings). Written bare, `list` and `dict` hold values of no known type;
a user-declared generic type written bare has arguments of no known type
either. See [Generics](#generics).

A function type is written the way a function's head is: `fn`, the parameter
types in parentheses, and the result type. It can stand anywhere a type can, so
a higher-order function can say what it takes and what it gives:

```whisker
type Pred = fn(Int) Bool

fn twice(f fn(Int) Int, x Int) Int { f(f(x)) }
fn adder(n Int) fn(Int) Int { fn(x Int) { x + n } }

print(twice(adder(3), 1))       // 7
```

The result type may be left out (`fn(String)`), and is then unknown, as a
lambda's is. A function type is satisfied by any function of the same number of
parameters whose known types agree with it; a type left unknown on either side
agrees with anything, so `fn(x) { x + 1 }` is a fine `fn(Int) Int`. A value
whose type is known and is not a function cannot be called.

### Result Types

A call of a function that can fail is a value of a *result type*: either what the function returns, or a failure. A function says that it can fail in its result type. `Int | Error` is an `Int` when the function succeeds and an error (a failure) when it does not:

```whisker
fn divide(a Int, b Int) Int | Error {
  if b == 0 { err("division by zero") } else {
    a / b
  }
}
```

The right of `|` is `Error` and nothing else. The *kind* of a failure is not part of the type: a failure that carries a value of a type the program defined (see [Error Model](#error-model)) is still an `Error`, and a receiver that wants to tell kinds apart does so with `match` on the value it carries. `Int | ParseError` is a compile error that points at `Int | Error`, as is a second `|`.

`Error` written alone as the result, `fn validate(x Int) Error`, is a function that returns no value when it succeeds and may fail: the `Int | Error` with the left side left out. It returns `()`, or nothing, on success, and what it gives is a statement to handle, not a value.

A result is a value like any other. It can sit in a variable, in a list or a dict, or be passed as an argument, and nothing happens until it is handled where it is used:

```whisker
r := divide(10, 0)                  // r holds the failure; nothing has failed yet
rs := [divide(6, 3), divide(1, 0)]
print(len(rs))                      // 2
print(rs[0] catch -1, rs[1] catch -1)   // 2 -1
```

To use it as the `Int` it may hold, handle it where it is used: `x?` passes the failure on to the caller, and `x catch fallback` or `x catch err { ... }` turns it into a value (see [Try](#try) and [Catch](#catch)). Using a result as an `Int` without either is a compile error: `divide(10, 2) + 1` says that `divide` may fail and names the two ways to handle it. A function of no declared type is not checked: a failure that reaches an operation there is a defect (see [Defects](#defects)).

`map(xs, parse)` with a function that may fail is a list of results, one for each element, and each is handled where it is used. `filter` wants a function that gives a `Bool`: a predicate that may fail is a compile error, and `fold` is the same.

A result type can be written in a function type too, where it says the same of the functions that satisfy it:

```whisker
f fn(String) Int | Error := parse
```

Whether a function may stand where a function type is expected depends on what each says about failing. A function that can fail is accepted only where the type says it may, whether it is an argument, a binding, a returned value, a struct field or the method of an interface. A parameter written `fn(String) Int` does not take `parse`, because its caller would not know to handle a failure; declare it `fn(String) Int | Error`. A function that cannot fail is accepted anywhere, including where `| Error` is written. A function with no declared result type, and a lambda that declares none, say nothing about failing and are accepted anywhere, as the gradual typing of the rest of the language has it. A function type written with no result at all, `fn(String)`, says the function cannot fail, so it does not take `parse` either; write `fn(String) Error` for a function that may fail and returns no value. A function value of unknown type is accepted anywhere.

The `| Error` at the end of a function type binds to that type's own result. `fn mk() fn(String) Int | Error` is a function `mk` that returns a function of type `fn(String) Int | Error`, one that may fail; `mk` itself cannot. There are no parentheses in a type, so a function that may fail and returns a function is written with a name for the function type, made with a `type` alias:

```whisker
type Parser = fn(String) Int

fn mk(ok Bool) Parser | Error {
  if !ok { err("no parser") } else {
    fn(s) { 2 }
  }
}
```

A function declared with `Error` alone returns no value on success, so a call of it is a statement that has to be handled (`validate(x)?` or `validate(x) catch ...`); it is a compile error to bind it, pass it, compute with it, put it in a list or dict literal, use it as a condition, or `return` it from a function that returns a value (`validate returns no value on success`). Leaving the result of any call that may fail unhandled, as a statement of its own, is a compile error too.

What a declaration obliges the checker to enforce is described under [Error Model](#error-model).

**`Result[T, Error]` is `Int | Error`.** The predeclared `Result[T, E]` (see [Prelude](#prelude)) with `Error` as its error type is the type `T | Error` written another way: `fn divide(a Int, b Int) Result[Int, Error]` declares the same function as `Int | Error`, and `Result[Int, Error]` may stand where a result is a parameter's, a binding's or a field's type, which `Int | Error` may not (a `|` belongs to the result type of a function). A value of that type is *not* a variant: it is the value on success, or a failure, exactly as before. `Ok(v)` and `Err(e)` are how it is built and taken apart:

- `return Ok(v)` from a function that may fail returns `v`, and `return Err(e)` fails with `e`, as `return err(e)` does (an `e` that is already an error is failed with again, and any other value is treated as `err` treats it). The same holds for a branch of an `if` or an arm of a `match` that ends the function. The checker holds `v` to the type the function returns, and refuses `Err` of a value `err` could not make an error from, such as an `Int`.
- `match r { Ok(v) => ..., Err(e) => ... }` over such a value takes the arm of `Ok` when `r` is not a failure, with `v` bound to `r` itself, and the arm of `Err` when it is, with `e` bound to the error. `Ok` and `Err` together cover it, so the `match` is exhaustive without a `_` arm; a guard, or one of them alone, is not enough. The subject of such a `match` is a result and is not refused as one, as it would be anywhere else.
- `?` and `catch` work on it as on any `T | Error`.

```whisker
fn parse(s String) Result[Int, Error] {
  if s == "" { Err("empty") } else {
    Ok(len(s))
  }
}

fn show(r Result[Int, Error]) String {
  match r {
    Ok(n) => "length " + toString(n),
    Err(e) => "failed: " + toString(e),
  }
}

print(show(parse("abc"))) // length 3
print(show(parse(""))) // failed: error: empty
```

`Ok(v)` and `Err(e)` are the failure form only in those two places, the `return` of a function declared to fail and the patterns of a `match` over a result. Anywhere else, in a binding or an argument or a function that is not declared to fail, they are the variants of an ordinary `Result` (see [Prelude](#prelude)), and are not a `T | Error`.

## Integers

### One integer type

Every integer is an `Int`: a 64-bit signed number, from
`-9223372036854775808` to `9223372036854775807`. There are no sized or
unsigned integer types, and no byte or rune type.

```whisker
n := 42          // int
c Count := n     // an alias of int is int
```

An integer literal larger than `9223372036854775807` is a compile error:

```whisker
x := 9223372036854775808   // error: 9223372036854775808 overflows int
```

(The smallest `Int` is written `-9223372036854775807 - 1`.) `Int` and `Float`
do not mix: `1 + 2.5` is refused with `Cannot add Int and Float`, and
`1 < 2.5` with `Cannot compare Int and Float`. Write `toFloat(1) + 2.5`. When the
types are known only at run time, the same operation is an error then (`Cannot
add Int and Float`).

### Overflow is a defect

Arithmetic does not wrap around. An operation on `Int`s whose result does not
fit in an `Int` is a defect (see [Defects](#defects)), like division by zero:
no `catch` takes it, and it ends the program with exit status 3. The
operations are `+`, `-`, `*`, unary `-` of the smallest `Int`, and `/` and `%`
of the smallest `Int` by `-1`. Typed and untyped code, compiled and
interpreted, all say the same:

```whisker
max := 9223372036854775807
print(max + 1)      // ends here: error: Integer overflow, status 3
```

### Conversions

The core has exactly five conversions, and no others:

| Function | Type |
|---|---|
| `parseInt(s)` | `String -> Result[Int, Error]` |
| `parseFloat(s)` | `String -> Result[Float, Error]` |
| `toString(v)` | any value to a `String`, as it prints |
| `toFloat(n)` | `Int -> Float` |
| `truncate(x)` | `Float -> Int`, toward zero |

`int(v)`, `float(v)`, `string(v)` and `int(true)` are compile errors that name
the function to write instead. A finer conversion (bytes, runes, a width) goes
through a Go package in effect code.

A string is read as a number, ignoring space around it. Text that is not one,
or one outside the range of the type, is a failed `Result`, to handle with `?`,
`catch` or `match`. `toFloat` and `truncate` cannot fail. The names are function
values too, and `map(xs, toString)` takes the same inputs as `toString(x)`.

```whisker
print(toString(42) + "!")                  // 42!
print(unwrapOr(parseInt("42"), 0) + 1)     // 43
print(unwrapOr(parseFloat(" 3.5 "), 0.0))  // 3.5
print(unwrapOr(parseInt("9223372036854775808"), 0)) // 0
```

`truncate` drops the fraction, toward zero. A float that is NaN, infinite or
outside the range of `Int` is not converted: that is a defect.

```whisker
print(truncate(3.9))    // 3
print(truncate(-3.9))   // -3
```

### Division by zero

Integer division or remainder by zero is a defect (see [Defects](#defects)),
not an error: no `catch` takes it, and it ends the program with exit status 3.
Check the divisor where it comes in:

```whisker
z := 0
print(1 / z)              // ends here: error: Division by zero, status 3
```

## Expressions

### Literals and Names

```ebnf
ListLit  = "[" [ Expr { "," Expr } [ "," ] ] "]" .
DictLit  = "{" [ DictEntry { "," DictEntry } [ "," ] ] "}" .
DictEntry = string_lit ":" Expr .
UpdateExpr = "{" Expr "|" FieldInit { "," FieldInit } [ "," ] "}" .
FieldInit = identifier ":" Expr .
```

`{` in an expression starts a dict, or a [record update](#record-update). It is
a dict when the next token is `}` or a string followed by `:`; otherwise an
expression is read, and a `|` after it makes the braces an update.

`true` and `false` are the predeclared constants. A name evaluates to
the value it is bound to. A dict's keys are string literals.

`()` is the unit value: what a call with nothing to say answers with (`print`, `each`, a function with no result type, a block that ends in a binding, an `if` without an `else`). It is the only value of the type `Unit`. There is no `nil`: writing it is a compile error that points at `None` (an `Option`, for a missing value) and `()`.

`print(())` prints `()`, and an error prints its message, such as
`error: division by zero`. A struct prints as `Point{x: 1, y: 2}`, a new type
as `UserId{value: 42}`, and a variant of a sum type the way it is written,
`Circle(1.5)`.

### Unary and Binary Expressions

```ebnf
UnaryExpr  = ( "!" | "-" ) Expr .
BinaryExpr = Expr binary_op Expr .
binary_op  = "+" | "-" | "*" | "/" | "%" | "==" | "!=" | "<" | ">" | "<=" | ">="
           | "&&" | "||" .
```

- `-` negates a number. `!` negates a `Bool`; any other operand is an error
  (there is no [truthiness](#truthiness)).
- Arithmetic (`+`, `-`, `*`, `/`, `%`) needs operands of the same type (see
  [Integers](#integers)). `+` also joins strings.
- Ordering (`<`, `>`, `<=`, `>=`) works on numbers of the same type.
- Equality (`==`, `!=`) needs operands of the same type: `1 == "one"` is an
  error. There is one exception: any two values of [new types](#type-declarations) may be compared:
  two of the same type compare their underlying values, and two of different
  types are never equal. Two different struct types are not excepted.
- `&&` and `||` take `Bool` operands and give a `Bool`, and evaluate the right
  side only when the left does not decide the answer. An operand that is not a
  `Bool` is an error, or, where its type is known only at run time, a defect
  (see [Truthiness](#truthiness)).

```whisker
m := {"a": "A"}
print(get(m, "missing"))                       // None

type Temperature Int
type Humidity Int
print(Temperature(72) == Temperature(72))      // true
print(Temperature(72) == Humidity(72))         // false
```

### Call Expression

```ebnf
CallExpr = Expr "(" [ Expr { "," Expr } ] ")" .
```

A call applies a function, a lambda, a method, a built-in, or a type's
constructor, to its arguments.

**Arity.** Calling a function with fewer arguments than it takes is a partial
application: `add(5)` is a function waiting for the rest. Calling it with more
is an error. A built-in called with the wrong number of arguments is refused
before the program runs, with the position of the call:

```whisker
fn add(a Int, b Int) Int { a + b }
add5 := add(5)
print(add5(3))                  // 8

print(lower())                  // error: lower requires 1 argument(s), got 0
print(3.14159 |> round)         // error: round requires 2 argument(s), got 1
```

A pipe's left side is one of the arguments counted.

**Functions are values.** A function named rather than called is the function
itself, and can be bound, piped into, or passed along like any other value. A
built-in named rather than called is the built-in itself; the number of
arguments it takes travels with it, so one called through a binding with the
wrong number answers with an error:

```whisker
fn double(n Int) Int { n * 2 }
twice := double
print(twice(21))                // 42
print(map([1, 2, 3], double))   // [2, 4, 6]

f := upper
print(f("hi"))                  // HI
g := lower
print(g() catch "wrong count")  // wrong count
```

**Names.** Which declaration a name reaches is settled where it is written. A
binding takes the name over for as long as it is in scope, whatever it holds,
and this covers a built-in and a type's constructor as well as a function:

```whisker
upper := fn(s) { "shadowed:" + s }
print(upper("hi"))              // shadowed:hi
```

A parameter is a binding too. `whisker lint` warns where a
binding hides a built-in.

**Errors as arguments.** Calling a function value — a lambda, or a function
held in a binding — with an error among its arguments does not run it: the call
answers with that error. A named function whose parameter is typed `Error`
receives it.

**Recursion.** A compiled program recurses as deep as Go's stack allows; the
playground, which runs programs without a Go toolchain, bounds the depth, and a
call nested deeper than its limit is an error. A *self tail call* takes no
depth at all: when a top-level function's `return` calls that same function
with every argument, the function starts over with the new arguments instead
of nesting a call, and runs in constant space however deep it goes:

```whisker
fn count(n Int, acc Int) Int {
  if n == 0 { acc } else {
    count(n - 1, acc + 1) // a tail call
  }
}
print(count(10000000, 0)) // 10000000
```

The arguments are worked out before the next turn begins. Only a call of the
function to itself counts: a call inside a lambda or a nested function, one
written as a pipe, and a method calling itself are ordinary calls, and so is
any call in a function with a contract.

### Lambda Expression

```ebnf
LambdaExpr = "fn" "(" [ ParamList ] ")" Block .
```

A lambda is `fn` without a name, and declares no result type: its result type
is inferred. A body that is one expression yields that expression. A longer
body yields what `return` hands back, or, when it ends with an expression
statement, that expression's value (when that is an `if` with an `else`, the
value of the branch taken); a body that does neither yields `()`.
`return` in a lambda returns from the lambda, not from the function around it.

```whisker
double := fn(x) { x * 2 }
add := fn(a Int, b Int) { return a + b }
twice := fn(x) {
  y := x * 2
  y                  // the result
}
```

A lambda may read the bindings in scope where it is written.

### Index and Member Expressions

```ebnf
IndexExpr  = Expr "[" Expr "]" .
MemberExpr = Expr "." identifier .
```

An index reaches a list element by zero-based position, or the value stored
under a key of a dict. A position outside the list is an error; a key that is
not in the dict is a defect too; `get(dict, key)` asks for an `Option` instead: `Some(value)`, or `None`.

A member reaches a field of a struct, the value inside a new type (`.value`),
a method, or a member of an imported Go package. A member read rather than called
is a value of its own: a field is what it holds, and a method is that method
bound to what it was reached through, a function like any other:

```whisker
type User struct { name String }
fn (u User) hi() String { "hi " + u.name }

u := User("mike")
say := u.hi
print(say())                    // hi mike
```

When the value a member is reached through is an error, the member is that
error too, and so is a call of it: an error passes along a chain untouched
until something handles it.

#### Chains

A call, an index and a member are postfix forms, and each can follow any
operand: a name, a literal, a parenthesized expression, or another postfix
form. They chain in any order and read left to right:

```whisker
type Point struct { x Int, y Int }
fn (p Point) show() String { toString(p.x) + "," + toString(p.y) }
fn adder(n Int) fn(Int) Int { fn(x Int) { x + n } }
points := [Point(1, 2)]
handlers := [fn(x) { x * 2 }]

print(adder(1)(2))              // 3: a call of what a call returned
print(handlers[0](3))           // 6: a call through an index
print(points[0].show())         // 1,2: a method of an indexed element
print(fn(x) { x * 2 }(5))       // 10: a lambda called where it is written
print((5 |> Point(6)).x)        // 5: a member of a parenthesized expression
```

A postfix form binds tighter than any operator: `a - b.c` subtracts `b.c`, and
`-f(1)` negates the call. A postfix form continues the expression only on the
line it is written on: a line that opens with `(` or `[` starts an expression
of its own.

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

The continuation reaches exactly one token past the newline, so a blank line or
a comment between two stages ends the statement. A `|>` that opens a statement
is an error.

### Composition Expression

```ebnf
ComposeExpr = Expr ( ">>" | "<<" ) Expr .
```

`f >> g` is the function `fn(x) { g(f(x)) }`: f runs first, then g on what f
gave. `f << g` is `fn(x) { f(g(x)) }`, the same two the other way round. Both
operands are evaluated once, where the composition is written, and give a
function of one argument. They associate to the left, and bind one level looser
than `|>`, so a pipe in either operand needs no parentheses and a composition
that is piped into does: `5 |> (double >> inc)`.

```whisker
fn inc(x Int) Int { x + 1 }
fn double(x Int) Int { x * 2 }
fn show(x Int) String { toString(x) }

incThenDouble := inc >> double
print(incThenDouble(3))                     // 8
print((inc << double)(3))                   // 7
print(map([1, 2, 3], inc >> double >> show)) // [4, 6, 8]
```

The checker holds a composition to these rules:

- each operand is a function of one argument, or a value whose type is not
  known (which is checked when it runs: a value that is not a function is a
  defect);
- when both types are known, what the first gives must be what the second takes
  (`cannot compose with >>: show gives String, but inc takes Int`), and the
  composition has the type `fn(A) C`;
- the composition has effects if either operand does (see
  [Pure Functions and Effects](#pure-functions-and-effects)). Building it in a
  pure function is fine, since nothing runs; calling it there is refused as a
  call of any function with effects is;
- the function that runs first may not be one that may fail: `parse >> inc` with
  `parse` returning `Int | Error` is an error, because `inc` would be handed a
  result. Handle the failure in a function of your own (`fn(s string) {
  parse(s)? }`, or `parse(s) catch 0`). The one that runs second may fail, and
  then so may the composition, and a call of it gives a result to be handled.

### Record Update

```ebnf
UpdateExpr = "{" Expr "|" FieldInit { "," FieldInit } [ "," ] "}" .
FieldInit  = identifier ":" Expr .
```

`{ u | age: 21 }` is a copy of the struct `u` with the named fields replaced.
`u` itself is unchanged. The fields not named keep their values, and the
replacements are evaluated in the order written, before the copy is made.

```whisker
type User struct { name String, age Int }

u  := User("tama", 20)
u2 := { u | age: 21 }
u3 := { u | age: u.age + 1, name: "mike" }
print(u.age, u2.age, u3.age)   // 20 21 21
```

The value is a struct. Naming a field the struct does not have
(`User has no field nick`), naming a field twice (`field age is updated twice`)
and giving a value of the wrong type (`Field age of User expects int but got
string`) are errors, and so is an update with no field. The update has the type
of the value updated. A sum type's value cannot be updated: which variant it is
is only known once it is taken apart, so it is refused with a message that says
to use `match` and build the variant wanted. Where the type of the value is not
known, the fields are checked when the update runs: a field the value does not
have is a defect.

An update in a `match` arm is written in parentheses, `=> ({ u | age: 2 })`,
because a `{` after `=>` opens a block (see [Match Expression](#match-expression)).

### Catch

```ebnf
CatchExpr = Expr "catch" Expr
          | Expr "catch" identifier Block .
```

`x catch fallback` is `x`, unless `x` fails; then it is `fallback`. The
fallback is a value like any other: when it is a function, the function itself
is the result and it is not called.

`x catch err { ... }` runs the block when `x` fails. `err` is bound to the
error inside it, and the value of the block (its last expression) is the value
of the whole expression. The block does not run when `x` succeeds.

`catch` has the lowest precedence of any operator, so it takes everything on
its left. It is the only thing that turns a failure into a value: a function
that calls one that can fail and wants to fail with it writes `?` instead (see
[Try](#try)).

```whisker
fn risky() Int | Error {
  err("no luck")
}
fn describe(err Error) String { "described" }
fn double(n Int) Int { n * 2 }

print(risky() catch 0) // 0
print(risky() catch err { -1 }) // -1
print((risky() catch 3) |> double()) // 6
print(risky() catch describe) // <fn describe>, not called
```

The expression on the left of `catch` has to be one that can fail: `catch` on an
expression that cannot is a compile error (`f(1) cannot fail (it is int), so
there is nothing to catch; remove the catch`).

`catch` is a contextual keyword: it means something only after an operand, and
is an ordinary name everywhere else, so `catch := 1` is a valid binding.

In the header of an `if` or a `match`, the brace after `x catch name`
opens the body: it is read as the default-value form, the way Go does not read
a composite literal there. Put the handler form in parentheses to use it in a
header:

```whisker
if ok() catch fallback {            // fallback is the default; { opens the body
  print("yes")
}
if (ok() catch err { false }) {     // a handler
  print("yes")
}
```

A `requires` or `ensures` clause is a header in the same way: `requires n > 0
catch ok {` reads `ok` as the default value and the brace opens the function's
body. Inside parentheses, brackets or braces, and in the arms of a `match`, the
handler form is available again.

A handler block ends the expression. Only another `catch` may follow it;
anything else after the closing brace, such as `+ 100`, a call, `.name`, an
index or `|> g()`, is an error that asks for parentheses. In the default form
`x catch 1 + 100` the `+` belongs to the default value, and the handler form
keeps to the same rule that `catch` is the lowest precedence operator. Write
`(x catch err { 1 }) + 100` to go on with the result.

Inside the block of a handler, `return` is a compile
error for now, since the block is not the code around it; make the last
expression the value instead.

`recover(x, fallback)` and `x |> recover(fallback)`, which `catch` replaces,
are compile errors that name `catch`; `whisker fmt` rewrites them, except a
`recover` whose fallback is a name or member that may be a function (the old
call invoked it, `catch` would return it), which is left as written: write
`x catch err { handler(err) }` by hand. `~>`, the
spelling meow uses, is refused in Whisker the same way. A function literal
after `catch`, `x catch fn(err) { ... }`, is refused as well and points at
`x catch err { ... }`: it would be a function value that nothing calls.

### Try

```ebnf
TryExpr = PostfixExpr "?" .
```

`x?` is `x` when `x` succeeds. When `x` fails, the enclosing function stops there and returns that failure to its caller, which now holds it as a result. Nothing else passes a failure on: a function that calls one that can fail and wants to fail with it writes `?`.

```whisker
fn halve(a Int, b Int) Int | Error {
  divide(a, b)? / 2 // divide fails: halve fails with the same failure
}
```

`?` is a postfix form like a call, an index and a member, so it binds tighter than any operator. It is a compile error where the enclosing function cannot return a failure: a function whose declared type does not say `| Error`, and a `?` on something that cannot fail (`f(1) cannot fail, so there is nothing to pass on; remove the ?`). A function with no declared result type may use it and then counts as one that can fail. Inside a lambda it returns from the lambda. At the top level of a program, and in a `test` or `example` function, a failure that `?` meets ends the program with exit status 1 (the test fails), and the failure is reported as an error nothing handled.

`?` may not stand where its operand may not run: on the right of `&&` or `||`, in the fallback of a `catch`, or in an arm of a `match`. The statements `?` leaves behind would run whether or not the operand was reached, so the compiler refuses it; handle the result in a binding first. `(x catch err { ... })?` needs its parentheses.

### Match Expression

```ebnf
MatchExpr = "match" Expr "{" { MatchArm } "}" .
MatchArm  = Pattern [ "if" Expr ] "=>" ( Expr | Block ) [ "," ] .
Pattern   = CtorPattern | ListPattern | LitPattern | RangePattern | "_" .
CtorPattern  = Constructor "(" [ SubPattern { "," SubPattern } ] ")" .
SubPattern   = identifier | Pattern .   (* a lower-case identifier binds the field *)
ListPattern  = "[" [ SubPattern { "," SubPattern } [ "," ] ] [ ".." ( identifier | "_" ) ] "]" .
RangePattern = PrimaryExpr ".." PrimaryExpr .
LitPattern   = PrimaryExpr .
```

`match` works out its subject and tests it against each pattern in order. Its
value is the body of the first arm whose pattern matches and whose guard, if it
has one, holds. Every `match` must cover what it is given (see
[Exhaustiveness](#exhaustiveness)), so some arm is always taken: there is no
value for "no arm matched".

An arm's body is an expression, or a block. A block runs its statements in a
scope of its own, and is worth its last expression, as the branch of an `if`
that is a value is:

```whisker
match found {
  Some(x) => {
    y := x + 1
    y * 2
  },
  None => 0
}
```

A `{` after `=>` opens a block, unless what follows it is a dict literal: `{}`,
or a string and a colon, `{ "a": 1 }`. Those two shapes are dicts, so a dict in
an arm stays possible; a [record update](#record-update) in an arm is written in
parentheses, `=> ({ u | age: 2 })`; a dict whose first key is not a string literal is written
in a block (`{ d := { k: 1 }; d }`) or bound first. A block arm may not use
`return` or `?`, for the same reasons the branches of an `if` that is a value
may not.

When a `match` is the last expression of a function body (or of a branch of an
`if` that is), each arm is in tail position: a call an arm ends in to the
function itself is a tail call, run as a loop, so a function can count through
any number of turns with a `match`:

```whisker
fn count(n Int, acc Int) Int {
  match n {
    0 => acc,
    _ => count(n - 1, acc + 1)
  }
}
```

A literal pattern is a *primary* expression: a literal, a name, a `-` followed
by a number, a parenthesized expression, or one of these followed by a member,
call or index. It is not an arbitrary binary expression: write `(k * 2) => ...`,
not `k * 2 => ...`. A name in a literal pattern is compared with the subject,
not bound to it. A range pattern `lo..hi` is inclusive, and its bounds are
worked out when the `match` runs, so they may be negative or names; a bound or
subject that is not a number never matches. `_` matches anything.

```whisker
size := fn(n) {
  match n {
    0 => "zero",
    1..10 => "low",
    _ => "other"
  }
}
print(size(0), size(5), size(11))   // zero low other
```

#### Constructor Patterns

A capitalized name followed by parentheses is a constructor pattern. It
matches a value built by that constructor — a variant of a [sum
type](#sum-types), a struct, or a new type — and matches each field, in
declaration order, against the pattern in its position. Inside the parentheses
a lower-case name *binds* the field: taking the value apart is what the
parentheses are for. `_` ignores a field, a literal compares it, and
constructor patterns nest.

```whisker
type Option struct {
  Some(value)
  None
}

describe := fn(found) {
  match found {
    Some(0) => "zero",
    Some(Some(x)) => "nested " + toString(x),
    Some(x) => "got " + toString(x),
    None => "nothing"
  }
}
print(describe(Some(Some(2))))   // nested 2
print(describe(None))            // nothing
```

#### List Patterns

A pattern in brackets takes a list apart by its length and its elements:

| Pattern | Matches |
|---------|---------|
| `[]` | the empty list |
| `[p1, p2]` | a list of exactly two elements, each matching its pattern |
| `[p1, ..rest]` | a list of at least one element; `rest` is bound to the list of the others |
| `[a, b, ..rest]` | a list of at least two, and so on for any number of fixed elements |
| `[p1, .._]` | the same, when the rest is not wanted |

An element pattern is any pattern: a literal, `_`, a name (which binds the element, as
in a constructor pattern), a constructor, a range, or another list pattern. The rest
goes last, and there is at most one; `[..rest, x]` and `[a, ..b, ..c]` are compile
errors (`error: the rest of a list pattern must come last: nothing can follow ..`
and `error: a list pattern can have only one rest`). On a `List[T]` the elements
are bound as `T` and the rest as `List[T]`; on a value of no known type the elements
are of no known type and the length is tested when the program runs. A list pattern
on a value known not to be a list is an error. The rest shares the list it was
taken from, so taking it costs the same however long the list is, and a self tail
call in the arm of such a `match` is still a loop:

```whisker
fn total(xs List[Int], acc Int) Int {
  match xs {
    [] => acc,
    [x, ..rest] => total(rest, acc + x)
  }
}
```


A name bound by a pattern is visible in that arm's guard and body only, and may
be bound once per pattern. The case of the name is what separates `Some(x)`,
which takes a value apart, from `limit(x)`, which calls a function and compares
the subject with its result. A constructor written alone, as `None` is above,
is a literal pattern.

#### Guards

`if` after a pattern adds a guard: a `Bool` condition tested once the pattern
has matched, with its bindings in scope. When the guard does not hold, matching
continues with the next arm.

```whisker
type Option struct {
  Some(value)
  None
}

reading := fn(r) {
  match r {
    Some(t) if t > 30 => "hot",
    Some(t) => "fine",
    None => "no reading"
  }
}
print(reading(Some(35)))   // hot
```

#### Exhaustiveness

Every `match` must cover every value its subject can have. One that leaves a
value out is a compile error that names it:

| Subject | Covered by |
|---------|------------|
| a sum type | an arm for every variant (and every value of each field) |
| `Bool` | `true` and `false` together |
| a list | list patterns that between them take every length (`[]` with `[_, .._]`, or `[]`, `[x]` and `[x, y, .._]`), or a `_` arm |
| anything else: an `Int`, `Float`, `String`, dict, struct or new type, or a value whose type is not known | a `_` arm |

```whisker
type Option struct {
  Some(value)
  None
}

a := fn(found) { match found { Some(x) => x } }
// error: match does not cover None; add an arm for it or a _ arm
b := fn(found) { match found { Some(x) if x > 0 => x, None => 0 } }
// error: match does not cover Some(_); add an arm for it or a _ arm
c := fn(n Int) { match n { 0 => "zero", 1 => "one" } }
// error: match does not cover every int; add a _ arm
d := fn(flag Bool) { match flag { true => 1 } }
// error: match does not cover false; add an arm for it or a _ arm
e := fn(xs List[Int]) { match xs { [] => 0, [x] => x } }
// error: match does not cover [_, _, .._]; add an arm for it or a _ arm
```

An arm with a guard covers nothing for certain, since its guard may fail, and a
literal or a range covers only the values it names; `true` and `false` together
cover a `Bool`. An arm of `_` covers everything. A struct or a new type taken
apart is covered once its fields are (`Box(_)`). A list is covered once every
length is; the error names a shape that is missing, such as `[_]`, or
`[_, _, .._]` for every list of two or more. `whisker lint` reports a list arm
that an earlier one already covers as `unreachable-arm`.

An arm written after the arms that already cover everything is never reached;
`whisker lint` reports it as `unreachable-arm`. An arm that has to answer "no
value" for the values it does not want says so with `None`, and the arms that do have one give `Some(value)`.

## Statements

### Binding

```ebnf
BindStmt = identifier [ TypeExpr ] ":=" Expr newline .
```

`x := 1` binds `x` to a value, and `x Int := 1` binds it with a type, in the
order a parameter `x Int` has. A bound name cannot be rebound: there is no
assignment, and `=` after a name that is already bound is a compile error that
says to write `:=`.

```whisker
count := 0
size Int := 255
f fn(Int) Int := fn(x) { x * 2 }

fn shadow() Int {
  count := 5 // a new binding; the outer count is still 0
  count
}

total := 0
each([1, 2, 3], fn(i) {
  total = total + i // error: total is already bound; use total := ...
})
```

A binding in an inner scope is a new one, and hides a name from outside it
until the scope ends. Binding the same name twice in one scope is an error
(`x already declared in this scope`). `whisker lint` reports a `:=` that hides a
name bound by an outer block of the same function (`shadows-outer`); a name from
the top level is not reported.

`let x = 1`, `let x Int = 1`, and a bare `x = 1` for a name that is not bound
anywhere are not bindings: each is a compile error that says to write `:=`.
`whisker fmt` rewrites them.

A binding at the top level of the program belongs to the whole program, so a
function can read it even when the function is written above it. Its value
exists only once its line has run, though, and a function called before then
fails:

```whisker
fn greet() String { label }
label := "tama"
print(greet()) // tama

fn early() String { later }
print(early()) // error: later is used before it is bound
later := "too late"
```

That is a defect (see [Defects](#defects)), not an error: no `catch` takes it,
and it ends the program with exit status 3. A name bound nowhere at all is
refused before the program runs.

### Function Declaration

```ebnf
FuncStmt  = [ "effect" ] "fn" identifier [ TypeParams ] "(" [ ParamList ] ")" [ ResultType ]
            { Contract } Block .
Contract  = ( "requires" | "ensures" ) Expr .
ParamList = Param { "," Param } .
Param     = identifier [ TypeExpr ] .
Block     = "{" { Stmt } "}" .
```

Every parameter of a named function needs a type, and a function that returns
a value needs a result type. A function that can fail writes `| Error` after
the result type (see [Result Types](#result-types)). Grouped parameters share the type that follows
them: in `fn add(a, b Int)`, both are `Int`. A function without a result type
returns `()`: its result type is `Unit`.

A block has a value: its last expression. A function that declares a result
type returns the last expression of its body, however many statements come
before it, so `return` may be left out. What counts is one expression, not one
line, so a pipe that spans lines qualifies. The last statement may be an `if`
with an `else`, or a `match`, whose branches give the value. A path that ends
in `return` returns what that gives and a path that ends in an expression
returns it, so the two may be mixed. A body that ends in anything else (a
binding, a function) has no value to return, and is refused with `does not
return on all paths`. A function without a result type returns nothing,
whatever its body ends with, and one declared `Unit` has no value to give
either. The same holds for methods.

```whisker
effect fn shout(name String) String {
  print("shouting at", name)
  upper(name) + "!"      // the value of the body
}
```

```whisker
fn greet(name String) String {
  "Hello, " + name + "!"
}

fn square(x Int) Int { x * x } // the same as { return x * x }

fn total(xs List) Int {
  xs
    |> filter(fn(x) { x > 0 })
    |> fold(0, fn(a, x) { a + x })
}
```

#### Nested Functions

A function may be declared inside another. It is visible only within the block
it is written in (an `if` body has its own scope), it may read the
enclosing scope, and it hides a top-level function of the same name. A nested
function may call itself, and a sibling written after it; calling one before
its declaration has run is an error.

```whisker
fn outer(x Int) Int {
  fn inner(y Int) Int { x + y }
  inner(10)
}
print(outer(5)) // 15
```

#### Pure Functions and Effects

A function is pure by default: it computes its result from its arguments and
does nothing else. A pure function (or method, or lambda) may call only other
pure functions and builtins that have no side effects. A function that has
side effects says so with `effect`:

```whisker
fn add(a Int, b Int) Int { a + b }              // pure

effect fn show(label String, n Int) {           // has side effects
  print(label, n)
}
```

What counts as an effect:

- the builtins `print`, `exit`, `each`, `seed`, and the assertions `assert`,
  `assertEq`, `assertNot` and `assertViolates`; every other builtin is pure,
  `err` included, since a failure is a value;
- every member of a Go package imported with `import go`;
- every member of the standard packages that reach the world (`file`, `http`,
  `clock`, `random`, `env` and testing); `json` is pure;
- a call of a function, method or lambda whose type says it has effects.

Where effects are allowed:

- an `effect fn` may call anything;
- the top level of a program is an effect context, like Go's `main`;
- a test function (a name that starts with `test`, `prop`, `fuzz` or
  `example`) is an effect context without being marked, because the test
  runner calls it;
- a contract clause (`requires`, `ensures`) is always pure: it may call any
  function that has no effects, and nothing that has them.

Calling a function with effects from a pure body is a compile error:

```text
Hiss! function noisy is pure, so it cannot call print, which has side effects; declare it as effect fn to let it have side effects, nya~
```

A lambda is not marked: its effect is inferred from its body. A lambda that
prints has effects, and the error shows up where it flows into something pure.
`effect fn(x Int) { ... }` marks one explicitly.

The marker is part of a function's type: `fn(Int) Int` is a pure function type
and `effect fn(Int) Int` one with effects. A pure function fits an `effect fn`
type, because nothing is lost by calling it where effects are allowed; a
function with effects does not fit a pure type.

```whisker
effect fn run(f effect fn(Int) Int, x Int) { print(f(x)) }
fn inc(x Int) Int { x + 1 }
run(inc, 1)                    // a pure function where an effect one is wanted: fine

fn twice(f fn(Int) Int, x Int) Int { f(f(x)) }
// twice(fn(x int) { print(x) }, 1)
//   error: expected fn(int) int but got effect fn(int) (the function has side effects, ...)
```

Naming a function with effects is not calling it, so a pure function may take
one as a value and hand it on; it may not call it.

`map`, `filter`, `fold` and `flatMap` take the effect of the function they are
given. With a pure function the call is pure. With a function that has side
effects the call has side effects itself, so it is allowed in an effect context
and an error in a pure body (`function f is pure, so it cannot call map with a
function that has side effects`). `each` is for effects and takes either.

```whisker
names := ["tama", "mike"]
print(map(names, upper))                        // pure callback, pure call
each(names, fn(n) { print(n) })                 // effect callback
print(map(names, fn(n) { print(n)
  n }))                                          // allowed at the top level
```

Calling a value whose type is not known (the gradual `any`) is not checked:
nothing can be said about it, and refusing it would make every program that
mixes typed and untyped code unwritable. It is the one place a pure function
can reach an effect.

A failure is a value, not an effect: `err` is pure, and a pure function may be
declared to fail (`fn parse(s String) Int | Error`). A defect (division by
zero, overflow, a broken contract) is not an effect either.

The rule is about the declaration a name reaches, not the name: a pure body may
bind a name of its own that happens to be the name of a function with effects.

`pure fn` no longer exists. Writing it is a syntax error that says to remove
`pure`, and to mark side effects with `effect` instead.

#### Contracts

Between the signature and the body, any number of contract clauses may be
written: `requires <expr>` is a precondition, `ensures <expr>` a postcondition,
and inside an `ensures` clause `result` is the returned value. The clauses keep
the order they were written in, may share the signature's line or sit on lines
of their own, and are allowed on named functions and methods, not on a lambda.
`whisker fmt` writes each clause on its own line, indented two spaces, with the
opening brace on a line of its own.

```whisker
fn abs(x Int) Int
  requires x > -9223372036854775807
  ensures result >= 0
{
  if x < 0 { return -x }
  return x
}
```

Every clause is checked each time the function runs, under `whisker run`,
`whisker build` and `whisker test` alike: the `requires` clauses on the way in,
in order, and the `ensures` clauses on the value about to be returned,
whichever `return` it comes from.

A clause that does not hold is a *defect*, not an error. A contract is the
program's own promise about itself: a `requires` that does not hold means a
function was called wrongly, an `ensures` that does not hold means it answered
wrongly, and a correct program never meets either. So nothing in the language
handles one. `catch` does not catch it, and
there is no form that turns it into a value. The program stops, writes a report
to standard error and ends with exit status 3. (1 stays the status of an error
nothing handled. 2 is never used: the Go runtime ends a program with 2 for a
panic of its own, which a report could not be told from.) There is no
transition period; a program that used to catch a violation now ends at it, and
the report says where.

`whisker lint` flags a `catch` around a call to a function that has
a contract, since its handler can never see a violation. It leaves alone a
handler that has more to catch than the contract: one around a function that is
also declared to fail (`| Error`), or around an expression that holds another
call that may fail. The linter has no types, so a failure it cannot see by name,
a division by zero or an index out of range, does not count.

The report has five fields:

| Field | Type | Meaning | Example |
|-------|------|---------|---------|
| `kind` | string | `"requires"` or `"ensures"` | `requires` |
| `function` | string | the function whose contract it is | `clamp` |
| `clause` | string | the clause that did not hold, written back in one fixed spelling | `lo <= hi` |
| `values` | dict | each name the clause mentions that has a value to show, and that value: the parameters, and for an `ensures` also `result` | `lo = 5`, `hi = 2` |
| `position` | string | who is answerable, as `file:line:column` | `main.wsk:20:7` |

The `values` are the names the clause mentions, not every argument the function
was called with: the parameters it names, `result` for an `ensures` when it
names that, and `self` in a method. A `requires` that mentions only `lo` and
`hi` reports those two and not `x`. A global the clause reads is not listed,
since the function has no value of its own to show for it, and neither is a name
that is no parameter. An `ensures` that names `result` and a global reports only
`result`:

```whisker
limit := 10
fn below(x Int, y Int) Int
  ensures result < limit
{
  return x
}
print(assertViolates(fn() { below(50, 7) }).values)   // {result: 50}
```

The position says whose mistake it is. A `requires` is the caller's to keep, so
its position is the call that broke it, where the called function's name is
written. An `ensures` is the function's own promise, so its position is the
function, where its `fn` begins. A `requires` is reported at the call for a call of
a named function written with any number of arguments, none included, and for a
call written as a pipe, `x |> f(y)` or `x |> f`, where the call is the name after
the pipe. The calls that are not of that kind have no call to point at, and
report the statement they were made from: a call through a function value (a
function held in a variable, or passed to `map`), a method call, and a partially
applied function, which is completed by a call through a function value.
`whisker run`, `whisker build` and the playground report the same position for
each.

```text
main.wsk:20:7: contract violated: clamp requires lo <= hi
  lo = 5
  hi = 2
```

A value is shown on one line. A string is quoted wherever it is, inside a list,
a dict or a struct as well, and a newline, an escape or any other character that
cannot be seen is written out (`\n`, `\x1b`), so nothing a value holds can break
the report into lines of its own:

```text
main.wsk:8:7: contract violated: firstNote requires len(tags) == 0
  tags = ["line one\nline two", "plain"]
```

A value longer than 80 characters is cut there, a string that was cut is closed
with its quote, and `…` ends it. Only as much of a long value is written out as
the line needs. The `values` field holds the whole value, as it is.

A clause that is itself an error (a function it called failed and the clause
used `?`) is an ordinary error, passed on as it is.

##### Contracts or errors

A contract states what is true of a correct program. What depends on the world
outside it is not that, so it is not a contract: a number a user typed, the
contents of a file, the answer of a server. A correct program meets all of those
going wrong, and each one has to be a value the program can handle. Check it
where it comes in, with `err`, and let the contract guard what lies behind that
check:

```whisker
// The contract: a caller that gets this wrong has a bug.
fn clamp(x Int, lo Int, hi Int) Int
  requires lo <= hi
{
  if x < lo { return lo }
  if x > hi { return hi }
  return x
}

// The door: the range comes from outside, so it is checked as an error.
fn clampInput(x Int, lo Int, hi Int) Int | Error {
  if lo > hi { err("lo is above hi") } else {
    clamp(x, lo, hi)
  }
}

print(clampInput(15, 0, 10)) // 10
print(clampInput(1, 5, 2) catch "the range is wrong") // the range is wrong
```

The rule of thumb is to ask where the value came from. A value the program
computed itself, from values it has already checked, is the program's to get
right: write a contract. A value that came in from a user, a file or the
network is not the program's to get right: write an `err`. A program is
usually both, with the entrance doing the checking and the functions behind it
keeping their promises:

```whisker
// Inside: the program's own promises. A caller that breaks one has a bug.
fn percent(part Int, whole Int) Int
  requires whole > 0
  requires part >= 0
  ensures result >= 0
{
  return part * 100 / whole
}

// The entrance: both numbers arrive as text from outside, so every way they
// can be wrong is an error the caller can handle.
fn percentOfText(part String, whole String) Int | Error {
  p := parseInt(part)?
  w := parseInt(whole)?
  if w <= 0 { err("whole must be above zero") } else {
    if p < 0 { err("part must not be negative") } else {
      percent(p, w)
    }
  }
}

print(percentOfText("3", "4")) // 75
print(percentOfText("three", "4") catch -1) // -1
print(percentOfText("3", "0") catch err { err }) // error: whole must be above zero
print(percent(3, 0)) // a bug in the caller: ends the program
```

The last line is not an error to handle. It calls `percent` the way its
`requires` says no caller will, so it ends the program with status 3:

```text
main.wsk:23:7: contract violated: percent requires whole > 0
  whole = 0
```

##### Looking at a violation

A test of a contract has to see the violation happen, and this is the one place
a defect is looked at. `assertViolates(fn)` calls `fn()` and passes when the
call breaks a contract, answering with the report as a value whose five fields
can be read. It fails when `fn` runs to the end, and when it fails with an
ordinary error, since an error is not what was asked for.

```whisker
fn testClampRejectsInvertedRange() {
  v := assertViolates(fn() { clamp(1, 5, 2) })
  assertEq(v.kind, "requires")
  assertEq(v.clause, "lo <= hi")
}
```

An `assertViolates` that fails is an ordinary assertion failure, like a failed
`assert` or `assertEq`: it fails the test it is in, and nothing handles it.
Its message says the error it met once: `error: assertViolates expected the
function to break a contract, but it failed with an error: no luck`.

`assertViolates` is a built-in like `assert` and works wherever a program is
written, not only in a test file, but a program that wants to carry on after a
broken contract has no other way to say so: a test is where it belongs.

Under `whisker test`, a test that ends at a broken contract fails, and is
reported with the report of the violation, and the tests after it run. The run
ends with status 1 as it does for any failed test; 3 is the status of a program
that stopped at a defect. `-fuzz` fails a case that breaks a contract with the
same report and the input that did it, and `-mutate` kills a mutant that makes
a test fail in this way.

A clause must be a `Bool` and is a pure place: it may call any function that
has no side effects, and nothing that has them (an `effect fn` may carry a
contract, but its clauses are always pure), and sees the parameters and the top-level bindings but not the
locals of the body. `result` exists only in `ensures`, in a function that
returns a value, and a parameter called `result` clashes with it. A clause with
no expression, a contract on a lambda, and `result` outside an `ensures` are
syntax errors.

Three tools use contracts:

- `whisker test` tries the contract of each pure function in the file under test
  (`foo.wsk` for `foo_test.wsk`) that has an `ensures` and whose parameters are
  all annotated with a type that can be generated (`Int`, `Float`, `Bool`,
  `String`, `list`). It runs the function on 100 generated inputs (`-prop-count`,
  `-seed`), throwing away those that break the function's own `requires` (an
  input it refuses is no counter-example), and reports
  `PASS: contract of abs (100 cases)` or `FAIL: contract of abs` with the
  smallest input found and the seed. When 90% or more of the inputs fail a
  `requires`, the function is reported as `SKIP`.
- `whisker verify` proves a contract for every input; see [Verify](#verify).
- `whisker export lean <file>` writes each pure function as a Lean 4 definition
  and each `ensures` as a theorem, with its `requires` as hypotheses and `sorry`
  for its proof, to be proved in Lean.

#### Verify

`whisker verify <files...>` hands each pure function that has a contract to the
[z3](https://github.com/Z3Prover/z3) solver, which must be on the `PATH`, and
asks whether some input satisfies every `requires` and still breaks an
`ensures`. Integers are 64-bit vectors that wrap around on overflow, where the
program stops with a defect, so a proof speaks of the inputs for which nothing
overflows; no overflow side condition is generated yet. A division adds the question whether its
divisor can be zero. A call of another pure function is not expanded: its
`requires` is proved at the call and its `ensures` is assumed of the value it
returns, so each function is proved once, against its own contract. A function
whose proof relies on the contract of a callee that is not itself proved is
reported as `unknown`, and so is a counterexample that depends on what a
callee promises rather than on what it does.

| Report | Meaning | Exit status |
|--------|---------|-------------|
| `proved: f` | no input breaks the contract | 0 |
| `counterexample: f (x = -9223372036854775808)` | this input does; the clause it breaks follows | 1 |
| `unknown: f (reason)` | z3 did not decide in time (`-timeout`, default 10s per obligation) | 1 |
| `skipped: f (reason)` | outside what is translated: recursion, a float, a string, a list or a dict | 0 |

Without the `requires` clause, the `abs` above is disproved:

```text
counterexample: abs (x = -9223372036854775808)
  breaks: ensures result >= 0
```

since `-x` of the smallest `Int` is not an `Int` (the solver wraps it; the
program stops with a defect). A file with no pure function
that has a contract says so and exits 0. Without `z3` on the `PATH` the command
says how to install it and exits 1.

### Return Statement

```ebnf
ReturnStmt = "return" [ Expr ] newline .
```

Returns from the innermost function or lambda, with the value if one is given.

> **Deprecated.** `return` is deprecated and will be removed in a later release. A body is an expression, and a function gives its last expression, so write the value last; for an early exit, give each path its value with `if`/`else` or `match`. `whisker lint` warns on every `return` (`no-return`), and `whisker fmt` rewrites the ones that can go mechanically: a `return` that ends a body, one in each branch of a trailing `if`/`else` or `match`, and an early exit `if c { return a }` followed by the rest of the body.

In a function declared `| Error` or `Error`, `return err("...")` is how the
function fails. An error held in a binding is returned the same way, and the
caller holds it as a result, to handle with `?` or `catch`; `return f()?`
passes on a failure of `f` and returns its value otherwise (see [Try](#try)).

### If Expression

```ebnf
IfExpr = "if" Expr Block [ "else" ( IfExpr | Block ) ] .
```

`if` is an expression. Where a value is wanted (a binding, an argument, an
operand, a lambda body, a `match` arm, a returned value) it is the value of the
branch taken, and a branch is a block worth its last expression. Both branches
are then needed.

The condition is written without parentheses and must be a `Bool`: `if 5 { … }`
is refused with `Condition must be Bool, got Int`. A condition whose type is
known only at run time is checked then, and is a defect if it is not a `Bool`
(see [Truthiness](#truthiness)).

```whisker
size := if n > 10 { "big" } else { "small" }

fn classify(n Int) String {
  if n % 15 == 0 { "FizzBuzz" }
  else if n % 3 == 0 { "Fizz" }
  else if n % 5 == 0 { "Buzz" }
  else { toString(n) }
}
```

The type of the expression is the type the two branches share; branches of
different types are refused with `Branches of the if have inconsistent types`.
A branch that may fail and a branch that gives the value make a result
(`Int | Error`), as two `return`s of them would, and the result has to be
handled before it is used as the value.

An `if` with no `else` has no value. Its type is `Unit`, so its branch must give
nothing too: `x := if c { 1 }` is refused with `if without else has no value;
add an else branch`. An `if` that starts a statement is run for what it does,
and needs no `else`.

```whisker
n := 9
if n % 15 == 0 {
  print("FizzBuzz")
} else if n % 3 == 0 {
  print("Fizz")
} else {
  print(n)
}
// Fizz
```

In a branch used as a value, `return` is refused, since it would leave the
branch and not the function around it, and so is `?`, since the branch may not
run. Give each branch its value as its last expression, and handle a failure
before the `if`. An `if` at the end of a function body whose branches `return`
or end in expressions is not affected: each path returns.

A self call that is the last expression of a function body, or of a branch of
an `if` that ends the body, is a tail call and runs in constant stack.

### Import Statement

```ebnf
ImportStmt = "import" [ "go" ] [ identifier ] string_lit newline .
```

`import go "github.com/x/y"` brings in a Go package. A name before the path
renames the package: `import go yml "gopkg.in/yaml.v3"`. Whisker has no
packages of its own, so an `import` without `go` is an error, and the error says
what to write instead, as `import go "os"` for `import "file"`; the
[standard library reference](stdlib.md#imports-whisker-refuses) lists them.

#### Importing a Go package

With `go`, the string is a Go import path, and any Go package can be named.
Nothing has to be written for it first: the call is made through a bridge,
which reads what Whisker has a shape for and holds what it has not.

```whisker
import go "strings"
import go u "net/url"

print(strings.toUpper("whisker"))       // WHISKER

parsed := u.parse("https://example.com/a/b")
print(parsed.host)                       // example.com
```

**Names.** The package is called by the last element of its path — `url` for
`"net/url"` — except that a major-version element belongs to the module, so
`"github.com/x/y/v2"` is `y`. When that leaves a name a program cannot write,
such as one that is a reserved word or holds a `-`, a name before the path
gives it one. Go names are spelled the way Whisker writes names:
`strings.toUpper` is `strings.ToUpper`, and `sts.newFromConfig` is
`sts.NewFromConfig`; an initialism keeps its capitals, `strings.toValidUTF8`.
Go's own capitalised spelling is a compile error that names the lowercase one. A Go method `String()` is written
`.string()`.

**Results.** What comes back is read if Whisker has a shape for it and held if
not. A record becomes a dict, under the names a Whisker program writes, and a
field is read with a dot as well as by key: `p.host` and `p["host"]` are the
same, and so is Go's own spelling, `resp.StatusCode` for `resp.statusCode`.
Only a Go struct has fields read this way, and a method the name spells exactly
is the method even when a field has the same name in lower case; that field is
then read by key. A `time.Time` becomes its text; a trailing `Error` becomes a
Whisker error, which `catch` takes. A client, a connection, a handle — anything with methods and
nothing to read — is held whole, and the next call is made on it:

```whisker
import go "regexp"

re := regexp.mustCompile("[0-9]+")
print(re.findString("abc 123 def"))     // 123
```

What is read also remembers what it was read out of, so it can still be called
on and handed to the next call as itself:

```whisker
import go u "net/url"
import go "time"

p := u.parse("https://example.com/a/b?x=1")
print(p.host)                            // example.com
print(p.hostname())                      // example.com

d := time.parseDuration("90m")
print(d)                                 // 5400000000000
print(d.minutes())                       // 90
```

A method is found by the spelling Go gives it, or by one differing only in its
capitals when that names exactly one method. A method that wants a pointer can
be called on a record held by value: it is called on a copy. A dict the program
wrote itself remembers nothing, and is built into the Go record a call asks for.

What was read is a reading, taken when it was taken. A Whisker value cannot be
changed once made, and the Go value behind it can be, by a call or a method;
after such a call the two say different things. A method with nothing of its
own to return gives back a fresh reading of what it was called on, so the
change has somewhere to show:

```whisker
import go u "net/url"

q := u.parseQuery("x=1&y=2")
print(q.set("z", "9"))                   // {x: [1], y: [2], z: [9]}
print(q)                                 // {x: [1], y: [2]}
```

A method with nothing to say is not the same as one whose answer is nothing: a
search that found nothing answers `()`, and a method that failed answers with
an error.

Go has a nil and Whisker does not. What Go gives back as nothing (a function
with no result, a nil pointer, interface, slice or map) arrives as the unit
value `()`. The result of a Go call is dynamic, so a program that expects a
value there checks for `()` or settles the type with a conversion or a `match`.
JSON is read the same way: a `null` is `()`, and `()` is written as `null`.

A Go integer of any width that an `Int` can say is read as an `Int`, and an `Int`
given to a Go parameter of a narrower or unsigned integer type is checked against
its range: one that does not fit is a defect, not a wrapped number.

Some things are held where they would otherwise be read wrongly: a whole
number past what an `Int` can say, which shows as
`<uint64 18446744073709551615>` and goes back into a call exactly as it came; a
record with no field to read and methods to call, which shows as what it says
of itself; a record met again while it is being read, and anything more than 64
levels down. A pointer to a plain number or text is read as that value, and
`.deref()` reads it again.

**Arguments.** A function taking an empty interface — `fmt.sprintf`,
`json.marshal` — gets the plain Go value behind the Whisker one: what was read
out of Go arrives as the Go value it was, and what the program wrote itself
arrives as a plain one, a list as a slice and a dict as a map. A list of ints
read from a Go `[]byte`, arrives as a `[]byte`; any other list
of ints arrives as a slice of `int64`. An interface with methods can be
satisfied only by something held from Go. A function that takes a context is
given one that lasts thirty seconds from the call.

```whisker
import go "fmt"
import go j "encoding/json"

print(fmt.sprintf("%s has %d", "whisker", 4))     // whisker has 4
print(toString(j.marshal({"name": "whisker"})))     // {"name":"whisker"}
```

**Versions and side effects.** The version is the toolchain's choice unless the
path names one with `@`: `import go "github.com/aws/aws-sdk-go-v2/aws/arn@v1.32.0"`.
A package imported and never called is still imported, for what its `init`
does, as Go's `import _` is: `import go "image/png"` registers the format.

Generics, channels, and functions taking functions are not reached this way. A
Go package is also out of reach in the playground, which has no Go toolchain.

### Type Declarations

```ebnf
TypeDecl      = "type" identifier [ TypeParams ] ( AliasDecl | NewTypeDecl | StructDecl | InterfaceDecl ) .
AliasDecl     = "=" TypeExpr newline .
NewTypeDecl   = TypeExpr newline .
StructDecl    = "struct" "{" ( { Field [ "," ] newline } | { Variant [ "," ] newline } ) "}" .
Field         = identifier TypeExpr .
Variant       = identifier [ "(" [ VariantField { "," VariantField } ] ")" ] .
VariantField  = identifier [ TypeExpr ] .
InterfaceDecl = "interface" "{" { MethodSig } "}" .
MethodSig     = identifier "(" [ ParamList ] ")" [ TypeExpr ] newline .
```

| Form | Meaning |
|------|---------|
| `type A = Int` | `A` is another name for `Int` |
| `type A Int` | `A` is a new type, distinct from `Int` |
| `type P struct { x Int }` | a struct |
| `type S struct { Circle(r Float), Dot }` | a sum type |
| `type S interface { area() Float }` | an interface |
| `type Pair[A, B] struct { first A, second B }` | a generic struct (see [Generics](#generics)) |
| `type Pred[T] = fn(T) Bool` | a generic alias |

An alias is the same type as what it names, interchangeable with it everywhere,
and leaves no trace in the generated code:

```whisker
type Nickname = String
name Nickname := "Tama"
print(name + " chan")           // Tama chan
```

A new type is not interchangeable with the type it is made from: passing an
`Age` where an `Int` is wanted is a compile error. `Age(3)` makes one, and
`.value` reads the value inside. Two new types made from the same type are
still different types (see [equality](#unary-and-binary-expressions)).

```whisker
type UserId Int
id := UserId(42)
print(id.value)                 // 42
print(id)                       // UserId{value: 42}
```

A struct makes a constructor of the same name that takes the fields in order:

```whisker
type Point struct {
  x Int
  y Int
}

p := Point(3, 7)
print(p.x)          // 3
```

#### Sum Types

A struct body whose first entry is a name without a type lists variants, and
the type is a sum type: each value is exactly one of the variants. Each variant
is a constructor of its own, taking its fields in parentheses; a variant with
no fields is a value rather than a function. The sum type's own name is a type,
which can annotate a parameter or a result, but not a constructor. A variant's
field may leave its type out, as a lambda parameter may.

```whisker
type Shape struct {
  Circle(radius Float)
  Rect(w Float, h Float)
  Dot
}

fn area(s Shape) Float {
  match s {
    Circle(r) => 3.0 * r * r,
    Rect(w, h) => w * h,
    Dot => 0.0
  }
}

print(area(Rect(2.0, 3.0)))   // 6
print(Circle(1.5))            // Circle(1.5)
```

A variant prints the way it is written and compares by value; two variants of
the same sum type are always comparable, and different variants are unequal. A
variant's name shares the namespace of types. [Constructor
patterns](#constructor-patterns) reach what a variant carries; a field may also
be read with `.` when every variant has it. A method declared for a sum type
belongs to every variant.

#### Interfaces

An interface is a named set of method signatures. A struct, sum type or new
type satisfies it when its methods include every one the interface names, with
the same parameter and result types; nothing declares that it does. An
interface's name is a type, and may annotate a parameter, a result or a
binding. A value of a type that does not satisfy it is refused:

```whisker
type Showable interface {
  show() String
}

type Cat struct { name String, age Int }
fn (c Cat) show() String { c.name + " (age " + toString(c.age) + ")" }

fn display(s Showable) String { s.show() }
print(display(Cat("tama", 2)))   // tama (age 2)
```

Passing a type without a `show` method is refused with `Rock does not satisfy
Showable: missing method show`. An interface is checked before the program
runs, and generates no code of its own.

### Methods

```ebnf
MethodDecl = "fn" "(" identifier identifier [ "[" identifier { "," identifier } "]" ] ")" identifier
             "(" [ ParamList ] ")" [ TypeExpr ] Block .
```

A method names its receiver before the method name. In the body, the receiver
name is the value the method was called on.

```whisker
type User struct { name String, age Int }

fn (u User) show() String {
  u.name + " (age " + toString(u.age) + ")"
}

type Age Int
fn (a Age) next() Age { Age(a.value + 1) }
```

Methods may be declared for a struct, a sum type or a new type. A method read
rather than called is bound to its receiver (see [Index and Member
Expressions](#index-and-member-expressions)).

A method of a generic type names the type's parameters in its receiver,
`fn (o Option[T]) or(d T) T`, and sees them in its signature and body. A method
cannot declare type parameters of its own (`fn (o Option[T]) f[U]()` is an
error); write a function when one is needed.

### Generics

A function, a struct or sum type, and an alias may take *type parameters*, in
brackets after the name. A type parameter stands for one type, chosen at each
use.

```ebnf
TypeParams = "[" TypeParam { "," TypeParam } "]" .
TypeParam  = identifier [ Constraint ] .
Constraint = "comparable" | "ordered" .
```

```whisker
type Option[T] struct {
  Some(value T)
  None
}

type Pair[A, B] struct { first A, second B }
type Pred[T] = fn(T) Bool

fn id[T](x T) T { x }

fn mapOption[A, B](o Option[A], f fn(A) B) Option[B] {
  match o {
    Some(x) => Some(f(x)),
    None => None,
  }
}

fn maxOf[T ordered](a T, b T) T { if a > b { a } else { b } }

print(mapOption(Some(20), fn(x) { x + 1 }))   // Some(21)
```

**Inference.** There is no way to write the type arguments of a call: `f[Int](x)`
would be an index. They are inferred, at each call, from the arguments, from
the first to the last: each parameter's type is matched against the type of the
argument given for it, and the first argument to fix a type parameter decides
it. A lambda written as an argument takes the types of its unannotated
parameters from what is known by then, so `mapOption(o, fn(x) { x + 1 })` has
an `x` of whatever `o` holds. A constructor of a generic type infers its type
arguments from its fields: `Some(1)` is an `Option[Int]`, `Pair(1, "a")` a
`Pair[Int, String]`. A type parameter nothing determines (`None` alone, an
argument of unknown type) is left unknown, and the type is then as the
gradual rules make it: an unknown type fits anything, so `None` is an
`Option[Int]` wherever one is wanted. Inference never fails, it falls back to
unknown. A call whose arguments disagree, `f(1, "a")` for `fn f[T](a T, b T)`,
is an error at the argument that disagrees.

**Opaque type parameters.** Inside a generic function a type parameter is
exactly that: a type nothing is known about. A value of type `T` can be passed,
returned, stored in a struct, and handed to another function, and that is all.
It has no operators. `==` and `!=` need the constraint `comparable`, the
ordering operators need `ordered`, which is `comparable` as well; the numbers
`Int` and `Float` are `ordered`, and a function is not `comparable`. A call is
refused when the type inferred for a constrained parameter does not satisfy it:

```whisker
fn same[T](a T, b T) Bool { a == b }
// error: cannot use == on T: a type parameter allows no operators unless it
// is constrained; write [T comparable]
```

`comparable` and `ordered` mean this only after a type parameter's name; they
are ordinary names anywhere else.

**Types.** Type arguments nest and combine with every other type form:
`List[Option[T]]`, `fn(A) B`, `Dict[T]`. `List[Int]` fits `list` and the other
way round, as an unknown type fits anything; `List[Int]` does not fit
`List[String]`, nor `Option[Int]` an `Option[String]`. Matching on an
`Option[Int]` binds the variant's fields at `Int`, and the match must still
cover every variant. A generic alias is a template: `Pred[Int]` is `fn(Int) Bool`.
A type parameter stands for no effect: a function type with type parameters
keeps its `effect` marker as written.

**Erasure.** Type parameters exist only while the program is checked. A generic
function is generated once, and takes and gives values of no known type, so
every instantiation behaves as the same function would if no types were
written; where typed code calls one, the arguments and the result are converted
at the call. A generic function is not translated by `export lean` or checked
by `verify`; both say it is skipped, and why.

The list functions have generic signatures that the checker uses for their
results: `map(xs, f)` is a `List[B]` for an `f` from `A` to `B`, `filter` and
`tail`, `append`, `reverse` and `sort` give a `List[A]` back, `fold` gives what
its accumulator is, `head` and `find` give an `Option[A]`, and `unwrapOr` gives
the `A` of an `Option[A]`.

### Prelude

Two types are predeclared, which a program uses without importing or declaring them. They are written here as the sum types a program could declare itself, and the checker, the code generator and the interpreter know them as they know any other:

```whisker
type Option[T] struct {
  Some(value T)
  None
}

type Result[T, E] struct {
  Ok(value T)
  Err(Error E)
}
```

`Option[T]` is a value that may be missing, in place of a nil: `head(xs)` and `find(xs, f)` give one, and `unwrapOr(opt, default)` takes the value out of it (see [Built-in Functions](#built-in-functions)). `Result[T, E]` holds a value or an error of type `E`. Both are matched, constructed and inferred as any [generic sum type](#generics): `Some(1)` is an `Option[Int]`, `Ok(1)` a `Result[Int, _]` and `Err("no")` a `Result[_, String]`, with the unknown part filling in from where they are used, and a `match` must cover every variant.

```whisker
fn firstEven(xs List[Int]) Option[Int] {
  find(xs, fn(x) { x % 2 == 0 })
}

print(match firstEven([1, 3, 4]) { Some(n) => n, None => -1 })   // 4
print(unwrapOr(head([]), 0))                                      // 0
print(head([7, 8]))                                                // Some(7)
```

**One result type.** `Result[T, Error]` is the type `T | Error`, and is the one case where `Result` is not an ordinary sum: its values are not variants, so failures keep the representation they had. `Ok(v)` returned from a function that may fail is `v`, `Err(e)` is the failure of `e`, and `Ok(p)` and `Err(p)` as patterns match a value that is not a failure and a failure (see [Result Types](#result-types)). For any other `E` (`Result[Int, String]`, `Result[Config, ParseError]`), the type is an ordinary sum: `Ok(v)` and `Err(e)` are values built with the constructors, and `match` takes them apart. `?` does not work on such a value, and the checker says so, naming `match`: to pass an `Err` on, write the arm that does it.

```whisker
fn parseAge(s String) Result[Int, String] {
  if s == "" { Err("empty") } else {
    Ok(len(s))
  }
}

fn describe(r Result[Int, String]) String {
  match r {
    Ok(n) => "age " + toString(n),
    Err(why) => "no age: " + why,
  }
}
```

**Taking a name over.** The predeclared names are not reserved. A program that declares a type of the same name, or a variant of the same name, uses its own and not the predeclared one: `type Option struct { Some(value) None }` is the program's `Option` and `Some` is its variant, and the same for `Result`. Each of the two is taken over whole: a program that declares a type with a variant `None` has taken `Option` over, so `Some` is no longer predeclared either, and one that declares a type with a variant `Ok` has taken `Result` over. `head` and `find` still answer with values built from the variants named `Some` and `None`, which a program's own `Option` of those names takes apart, though the program's declaration is what the checker holds them to.

**What is not covered.** `Ok(v)` and `Err(e)` are the failure form only in the `return` of a function declared to fail and as patterns over a result; a function with no declared result type is never given the failure form by them. A `Result[T, Error]` is a result, so it is not an operand and has to be handled with `?`, `catch` or `match` before it is used as a `T`.

### Expression Statement

Any expression can stand as a statement. Its value is discarded. A call that
may fail is the exception: its result is not thrown away, so the compiler asks
for it to be handled with `?` or `catch`.

```whisker
fn check(x Int) Int | Error {
  if x < 0 { err("negative") } else {
    x
  }
}

effect fn runChecks(x Int) Int | Error {
  check(x)? // a failure ends runChecks here
  print("checked")
  x
}
```

## Built-in Functions

Built-ins are [predeclared identifiers](#predeclared-identifiers) and can be
rebound. The [standard library reference](stdlib.md) describes each one.

| Function | Purpose |
|----------|---------|
| `print(args...)` | print values |
| `err(args...)` | make an error: a message, or one value of a type of your own (see [Error Model](#error-model)). It is a value; `return err(...)` is how a function fails |
| `exit([status])` | end the program |
| `len(v)` | length of a string, list or dict |
| `head(list)` | the first element as an `Option`: `Some(first)`, or `None` for an empty list |
| `tail(list)` | everything after the first element |
| `find(list, fn)` | the first element `fn` accepts as an `Option`: `Some(element)`, or `None` |
| `get(dict, key)` | the value under `key` as an `Option`: `Some(value)`, or `None` when the key is not there |
| `unwrapOr(opt, default)` | the value in `Some(value)`, or `default` for `None` |
| `append(list, value)` | a new list with `value` at the end |
| `map(list, fn)` | transform each element |
| `filter(list, fn)` | keep the elements `fn` accepts |
| `fold(list, init, fn)` | fold a list into one value |
| `sort(list)`, `reverse(list)` | a sorted copy; a reversed copy |
| `upper(s)`, `lower(s)`, `trim(s)` | change case; strip whitespace |
| `replace(s, old, new)`, `pad(s, width)` | replace text; pad with spaces |
| `contains(s, sub)` | whether `s` contains `sub` |
| `indexOf(s, sub)` | character offset of `sub` in `s`, or `-1` |
| `split(s, sep)` | split `s` around `sep` |
| `join(list, sep)` | join strings with `sep` |
| `slice(s, start, end)` | substring by character position |
| `parseInt(s)` `parseFloat(s)` | text to a `Result[Int, Error]` or `Result[Float, Error]` |
| `toString(v)` | any value as it prints |
| `toFloat(n)` `truncate(x)` | `Int` to `Float`, `Float` to `Int` |
| `round(x, places)` | round to decimal places |
| `assert(cond [, msg])` | test assertion |
| `assertEq(got, want [, msg])` | test assertion |
| `assertNot(cond [, msg])` | test assertion |
| `seed(values...)` | an example input for a property or fuzz test |

The members of an imported Go package are named after the package:
`strings.toUpper`, `os.readFile`, `http.get`, ...

### Property tests

In a `*_test.wsk` file, a function named `propXxx` is a property. `whisker test`
runs it on generated inputs and reports the first that makes it fail.

- Every parameter needs a type annotation, and there must be at least one. The
  types that can be generated are `Int`, `Float`, `Bool`, `String` and `list`
  (of ints). The generated ints include the smallest and the largest `Int`, so a
  property that adds or multiplies them meets the overflow defect.
- An input passes when the body returns with no unhandled error. An error that
  `catch` takes is not a failure; an unhandled one, a defect and a panic are.
- It runs on 100 inputs, or `-prop-count <n>` (1 or more). Edge values come
  first. A generated string or list has 0 to 20 elements.
- `-seed <n>` fixes the inputs; a failure always prints the seed.
- A failing input is shrunk, each argument on its own, in at most 1,000
  attempts. The report shows the shrunk input, the original and the seed.
- `seed(values...)` as a statement of the body adds an example that runs first
  and is not counted. It is worked out before the generated inputs and before
  the body, so its values may not use a parameter or a name the body binds at
  its top level; a top-level name of the file may be used.

## Error Model

A program meets two kinds of failure, and the language treats them differently.

An *error* is something the outside world does to a program: a missing file, text that is not a number, a server that does not answer. A correct program meets errors, so an error is a value the program can handle, and a function that can fail says so in its signature. A *defect* is a mistake in the program itself: a function called in a way it said it would not accept, an operation that cannot be done, or an answer that breaks the function's own promise. A correct program does not make one, so nothing in the language handles it: the program stops with a report that says whose mistake it was. An error is reported as `error: ...`; a defect as `contract violated: ...` or by what it was.

The rest of this section follows an error from where it is made to where it is handled, and ends with the defects, which are not errors.

### Making errors

`err("message")` makes an error with the message `error: message`. It makes it: it is a value, and `return err("message")` is how a function fails. Calling `err` alone as a statement does not fail the function, so it is a compile error (the result is thrown away). Several arguments are joined with spaces.

`Err(e)` returned from a function declared `Result[T, Error]` or `T | Error` makes the same error as `err(e)`, and `Ok(v)` returns `v`; see [Result Types](#result-types). A result is taken apart with `match` and the patterns `Ok(v)` and `Err(e)`.

`err(V)` with exactly one argument whose value is of a type the program defined (a variant of a sum type, a struct, or a new type) makes a *structured error*: an error that carries `V`. Its message is `V` written out with its type's name and its fields, a string in quotes: `BadDigit("x")` for a variant, `P{line: 3, col: 7}` for a struct, `Code(404)` for a new type. Any other call, whether it has two or more arguments or only strings, numbers and the like, makes an error with a message alone.

A type that says how it reads as an error, by a method `message() String`, is shown by what that returns. A value of such a type may be returned directly, without `err`: `return Empty` fails the function when `Empty` is a variant of a type with `message()`. A type without `message()` is shown as it is written, and has to go through `err(V)`, so that a mistyped return does not turn into a failure by accident.

```whisker
type ParseError struct {
  Empty
  BadDigit(ch String)
}

fn (e ParseError) message() String {
  "could not parse"
}

fn parse(s String) Int | Error {
  if s == "" { Empty } else {
    if s == "x" { err(BadDigit("x")) } else {
      parseInt(s)?
    }
  }
}

print(parse("") catch e { toString(e) }) // error: could not parse
print(parse("x") catch e {
  match e {
    BadDigit(c) => "bad " + c
    _ => "other"
  }
}) // bad x
```

What comes from outside the program is a result as well: `parseInt("42")` and `parseFloat` of text, and a Go function that returns an `Error`, such as `os.readFile` or `http.get`. A conversion of something known to be a number, `truncate(3.7)`, cannot fail and is not a result.

### Declaring errors

A function that can fail says so with `| Error` (see [Result Types](#result-types)). The checker holds a function that declares a result type to it: if its body makes an error with `err` or a `message()` value, or passes one on with `?`, the function must itself be declared `| Error` (or `Error` alone), and it is a compile error otherwise. A function with no result type, a lambda and the top level are not held to a declaration, but `?` works in them all. A failure an operation causes, such as a division by zero or an index out of range, is not an error: it is a defect.

### Error values

An error is a value of type `Error` carrying its message and, for a structured error, the value it was made with. It travels like any other value: it can be returned, put in a list, bound to a name, passed on. It fails nothing until it is handled or passed on. A `match` on an error, in a `catch` handler, tries its constructor patterns against the value the error carries: `BadDigit(c)` matches `err(BadDigit("x"))` and binds `c` to `"x"`. An error with a message alone matches no constructor, so a `match` that names constructors needs a `_` arm. `e.message()` gives the text of an error, as it prints.

An error is not a condition and not an operand: an `if` on one, `!` or `&&` or `||` on one, arithmetic, an index, a builtin handed one, or a call of one is a defect, because the program used something it had not handled. Handle it first with `?` or `catch`.

### Handling errors

Two forms deal with an error, `?` to pass it on and `catch` to turn it into a value:

- `expr?` passes it on: the enclosing function returns it to its caller (see [Try](#try)).
- `expr catch fallback` evaluates `expr`; if it is an error, the result is `fallback` instead, as it stands (a function is not called).
- `expr catch e { ... }` evaluates `expr`; if it is an error, runs the block with the error bound to `e`, and the block's value is the result. The block may end with another failure, which is then the result. See [Catch](#catch) for the grammar.

`catch` and `?` are the only two forms that turn a result into a value or pass it on, and `match` with `Ok(v)` and `Err(e)` is the third way to look at one: it takes the result apart and runs the arm that fits, with the value or the error bound. There is still no test of whether a value is a failure apart from handling it where it is used.

```whisker
fn divide(a Int, b Int) Int | Error {
  if b == 0 { err("division by zero") } else {
    a / b
  }
}

print(divide(10, 0) catch 0) // 0
print(divide(10, 0) catch e { "no: " + toString(e) })
// no: error: division by zero
fn twice(a Int, b Int) Int | Error {
  divide(a, b)? * 2
}
print(twice(8, 2) catch 0) // 8
print(twice(8, 0) catch -1) // -1
```

### Reporting errors

An error that nothing handles and that reaches the top of the program ends it, and is written to standard error prefixed with the position of the statement that was running, in the same `file:line:column` form the compiler's own errors use:

```text
probe.wsk:12:3: error: Cannot read "x" as an Int
```

The prefix is on the report only. An error handled with `catch` carries its message alone, so a program that prints or matches one sees it as it was made. A structured error reports the value it carries, or what its `message()` says.

### Defects

A *defect* is a mistake in the program itself, which a correct program does not make. It is not an error: `catch` does not see it, so it cannot be turned into a default or into a value, and it ends the program with exit status 3 and a report. There is no form that catches a defect and carries on; the test runner and the playground are the places that stop at one without ending the process. The defects are:

- a broken `requires` or `ensures` (see [Contracts](#contracts)), reported with `contract violated:` and a report that says whose mistake it was;
- an operation that cannot be done: a division by zero, an integer overflow (a result that does not fit in an `Int`), an index out of range (or a key of the wrong kind), recursion that is too deep, a number that has no integer to give;
- a builtin used wrongly: `len(42)`, a `sort` of mixed kinds, `replace` with an empty `old`, a call into a Go package made with the wrong kind of value or a method it does not have;
- an error used as something it is not: a condition, an operand, an index, an argument to a builtin, a function to call;
- a name read before it is bound.

A failed `assert` or `assertEq` is not a defect: it fails the test it is in, and ends a program with status 1.

What an error is and what a defect is decides how a condition is written: a condition that depends on outside input is checked and made an error with `err`, and a contract guards what lies behind that check. See [Contracts or errors](#contracts-or-errors).

A program's exit status says how it ended:

| Status | Meaning |
|--------|---------|
| 0 | ran to the end, or `exit(0)` |
| 1 | an error nothing handled (a `?` at the top of the program, a failed `assert`), a build that failed, or a test run with a failure |
| 3 | a defect: a contract was broken, an operation could not be done, a builtin was misused |
| any other 0 to 255 | what the program gave to `exit` |
| 2 | never used by Whisker: the Go runtime ends a program with 2 for a panic of its own, for example one in a goroutine of a package taken in with `import go` |

## Truthiness

There is none. A condition is a `Bool`: the condition of `if`, the guard of a
`match` arm, and the operands of `!`, `&&` and `||`. Where the checker can tell
that one is not, the program is rejected, so write the comparison out
(`n != 0`, `len(s) > 0`). Where the type is not known until the program runs
(an unannotated lambda parameter, say), the value is checked when it is used,
and one that is not a `Bool` is a defect: `error: condition must be Bool, got Int`.
`&&` and `||` always give a `Bool`.

The assertions `assert` and `assertNot` are the one
place a value stands for a condition without being a `Bool`: they pass for any
value except `false`, `()`, zero, `""`, an empty list or dict, and an error
(and the reverse).

## Program Structure

A Whisker program is a single `.wsk` file holding a sequence of top-level
statements: imports, type declarations, functions, methods, bindings and
expression statements. There is no `main` function: the top-level statements
run in order, from the top of the file. Functions and types may be used above
the line that declares them; a top-level binding may be read by a function
above it, but has its value only once its line has run (see
[Binding](#binding)).

The `whisker` command transpiles the program to a Go `package main`: functions
and types become Go declarations, and the top-level statements become the body
of Go's `main`. `whisker transpile` shows that Go source, and `whisker build`
compiles it into a native binary.

A file named `foo_test.wsk` is a test file; `whisker test` reads `foo.wsk`
alongside it, and runs its `testXxx`, `exampleXxx`, `propXxx` and `fuzzXxx`
functions (see the [standard library reference](stdlib.md#test-files)).
