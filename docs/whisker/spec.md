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
and the program handles it where it is used with `?` or `match` (see [Error
Model](#error-model)). A failure that nothing handles ends the program with a
message such as `error: NotFound("/no/such/file")`.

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
expression on the line above (see [Pipe Expression](#pipe-expression)). Line
breaks inside parentheses are skipped: in a tuple, in grouping, in the arguments
of a call and on the left of a binding (`(\n  a,\n  b\n) := p`). The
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

Eleven words are reserved, and none of them can be used as a name. Seven are keywords:

```ebnf
keyword = "let" | "fn"    | "if"       | "else"   | "match"
        | "type" | "import" .
```

`for`, `break`, `continue` and `return` are reserved too, but only so that the compiler can refuse them: a loop is a compile error that names `map`, `filter`, `fold`, `each` and recursion instead, and `return` (removed; see [Returning a Value](#returning-a-value)) is one that says a function gives the value of its last expression and names `if`/`else`, `match` and `whisker fmt`.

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
| `interface` | after `type Name` | retired: an error that says what to write instead |
| `effect` | before `fn` (and in a function type or lambda) | a function with side effects |
| `requires`, `ensures` | after a function's signature, before its body | a precondition, a postcondition |
| `result` | inside an `ensures` clause | the value the function returns |
| `go` | directly after `import` | the path names a Go package |
| `comparable`, `ordered` | after a type parameter's name, in `[T ...]` | a [constraint](#generics) on the type parameter |

`struct := 2`, `effect := 3`, `requires := 4` and `go := 5` are valid bindings.

### Predeclared Identifiers

These names are bound before the program starts. They are not reserved: a
program may bind any of them again, and the new binding hides the predeclared
one for the rest of its scope.

| Kind | Names |
|------|-------|
| Constants | `true` `false` |
| Functions | `print` `map` `filter` `fold` and the other [built-in functions](#built-in-functions) |
| Types | `Int` `Float` `Bool` `String` `list` `dict` `Option` `Result` |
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

Identifiers name bindings, functions, types, fields. By
convention, values and functions use `camelCase` (no underscore) and types use `PascalCase`.

### Integer Literals

```ebnf
int_lit = digit { digit } .
```

An integer literal is a sequence of decimal digits. Its value is exact; the
type is always `Int` (see [Integers](#integers)). A literal larger than
`9223372036854775807`, the largest `Int`, is a compile error.

### Unsigned Integer Literals

```ebnf
uint_lit = digit { digit } "u" .
```

An integer literal followed by `u` is a `UInt` (see [Integers](#integers)):
`0u`, `1024u`, `18446744073709551615u`. A literal larger than
`18446744073709551615` is a compile error. There is no negative one: `-1u` is a
compile error, since an unsigned number has no negative. The suffix is written the same in meow.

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
| 1 | `\|\|` |
| 2 | `&&` |
| 3 | `==` `!=` |
| 4 | `<` `>` `<=` `>=` |
| 5 | `>>` `<<` |
| 6 | `\|>` |
| 7 | `+` `-` |
| 8 | `*` `/` `%` |
| 9 | unary `!` `-` |
| 10 | call `()`, index `[]`, member `.`, `?` (both forms, see [Try](#try)) |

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
| `Int` | 64-bit signed integer |
| `UInt` | 64-bit unsigned integer, 0 up to 18446744073709551615 |
| `Float` | IEEE 754 binary64; the only floating-point type |
| `Bool` | `true` or `false` |
| `String` | UTF-8 text |
| `Unit` | the type of what has no value |
| `Decoder[T]` | a value that reads a `Dynamic` as a `T` (see [Decoders](#decoders)) |
| `Dynamic` | the type of a value that is not known until the program runs, such as what Go hands back for an `any` (`json.unmarshal(text, _)`). It is checked gradually: a `Dynamic` goes where any type is wanted, and any value goes where a `Dynamic` is. It takes no type arguments. It is not reserved: a type the program declares as `Dynamic` wins |

There are no other numeric types. `int8`, `int16`, `int32`, `int64`, `uint`,
`uint8`, `uint16`, `uint32`, `uint64`, `byte`, `rune`, `float32` and `float64`
are not names of anything: writing one is a compile error that says to write
`Int` or `Float`, or `UInt` for `uint`, `uint64` and `uintptr`. (`uint` is meow's
spelling of `UInt`; Whisker's is PascalCase.)

### Other Types

| Type | Description |
|------|-------------|
| `list` | ordered collection: `[1, 2, 3]` |
| `dict` | string-keyed dictionary: `{"key": value}` |
| `fn(T1, T2) R` | a function type |
| `Unit` | the type of what has no value, with the one value `()` |

A list written out with one kind of element in it is a list of that kind, and
one written with several holds anything: `[1, 2, 3]` holds ints, `[1, "a"]`
holds whatever it holds. Nothing is refused for being mixed; what changes is
only how much is known about an element before the program runs.

The program declares further types with `type`: aliases, new types, structs,
and sum types (see [Type Declarations](#type-declarations)).

### Decoders

A `Decoder[T]` is a value that says how to read a value of no known type, a
`Dynamic`, as a `T`. It is the way to take apart what Go hands back for an
`any`, such as the result of `json.unmarshal(text, _)`, and to be told where it
does not fit. It takes exactly one type argument; bare, `Decoder` reads a
`Dynamic`. Like `Dynamic`, it is not reserved: a type the program declares as
`Decoder` wins. Decoders are values, built and combined with builtins and
applied with `decode`:

```text
decode(d, v) :: Decoder[T], Dynamic -> Result[T, String]
```

The builtins, and the semantics of each, are in
[the standard library](stdlib.md#decoders). The rules that make decoders part of
the language rather than a library are these:

- `asInt`, `asFloat`, `asString` and `asBool` are **constants**: values of type
  `Decoder[Int]` and so on, written as names and never called. Writing `asInt()`
  is a compile error.
- Every decoder builtin is **pure**. `decodeMap`, `decodeMap2` to `decodeMap8` and
  `decodeAndThen` call the function they are given, and take its effect, as `map`
  does: a pure function may not pass them a function that has effects.
- A decoder **fails with a String** that says where, written `at <place>: expected
  <type>, found <type>`. The place is `.name` for a field of a dict and `[i]` for
  an element of a list, counted from 0, joined from the value decoded inwards, or
  `the top` for the value itself. The first failure is the one reported: the
  leftmost for `decodeMap2` and up, and the first key in sorted order for
  `asDict`.
- Reading a number: a `Float` is an `Int` when it holds a whole number that an
  `Int` can, since JSON numbers arrive as floats. Anything else, including `NaN`,
  an infinity or a number too large, fails.
- A failure is a value (`Err`); handing a builtin the wrong kind of value, such as
  `decode(1, v)`, is a defect.
- Both execution backends, the compiled program and the playground's interpreter,
  run the same runtime functions and give the same results and messages.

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

### Tuple Types

```ebnf
TupleLit      = "(" Expr "," Expr { "," Expr } [ "," ] ")" .
TupleTypeExpr = "(" TypeExpr "," TypeExpr { "," TypeExpr } [ "," ] ")" .
```

A tuple holds two or more values, each of its own type: `(1, "a")` is an `(Int, String)`. `()` is `Unit`, the tuple of nothing, and `(a)` is only `a` in parentheses, so there is no tuple of one. A tuple type is written wherever a type is: a parameter, a result, a type argument, a list element, a field. A tuple cannot change.

A tuple is read only by taking it apart, with a [binding](#binding) `(a, b) := pair` or with a pattern in `match`; there is no `.0`. Two tuples are equal with `==` when their elements are, and `print` writes one as a list writes its elements: `(1, a)`.

```whisker
fn divmod(a Int, b Int) (Int, Int) { (a / b, a % b) }
(q, r) := divmod(17, 5)
print(q)                        // 3
print(divmod(17, 5) == (3, 2))  // true
```

### Result Types

A function that can fail says so in its result type, with `Result[T, E]`: a `T` when it succeeds, an `E` when it does not. A function that may have nothing to give says `Option[T]`: a `T`, or `None`. Both are ordinary sum types (see [Prelude](#prelude)), so `Ok(v)`, `Err(e)`, `Some(v)` and `None` are plain constructors that `match` takes apart, and nothing is lifted into one for you.

```whisker
fn divide(a Int, b Int) Result[Int, String] {
  if b == 0 { Err("division by zero") } else { Ok(a / b) }
}

print(divide(10, 2)) // Ok(5)
print(divide(10, 0)) // Err(division by zero)
```

**There is no built-in error type.** `Error` is not a type, and neither is `T | Error`: writing either is a compile error that says what to write instead, one of

- a type of your own with a variant for each way the call can fail, `Result[T, ParseError]`;
- `String` for a message, `Result[T, String]`;
- `Option[T]` when no reason is needed.

A function that gives no value on success is `Result[Unit, E]`. `|` is no longer part of a type: it belongs to the record update only.

**The error type is the program's choice.** A type of its own is an ordinary `type`, so it can say as much as the program needs, and a `match` over it has to cover every variant:

```whisker
type ParseError struct {
  Empty
  BadDigit(c String)
}

fn parse(s String) Result[Int, ParseError] {
  if s == "" { Err(Empty) } else {
    if s == "x" { Err(BadDigit("x")) } else { Ok(len(s)) }
  }
}

fn describe(r Result[Int, ParseError]) String {
  match r {
    Ok(n) => "ok " + toString(n),
    Err(Empty) => "empty",
    Err(BadDigit(c)) => "bad digit " + c
  }
}
```

**What reads text and the outside world.** `parseInt` and `parseFloat` give an `Option`: text either spells a number or it does not, and there is no more to say about it. A call into a Go package whose last result is an `error` gives a `Result[T, String]` that holds `err.Error()`; a function that returns only an `error` gives a `Result[Unit, String]`, and a method that returns only an `error` gives `Ok(receiver)` when it does not fail. Whisker has no `file`, `http` or `json` modules, and neither has Meow: files, HTTP and JSON are Go's, reached with `import go "os"`, `"net/http"` and `"encoding/json"` (see [Files, HTTP and JSON](stdlib.md#files-http-and-json)). A `String` goes where Go wants a `[]byte`, as its bytes, and a `[]byte` that Go hands back is the `String` it spells.

**The `?` forms.** `?` takes the value out of a success and ends the function on a failure (see [Try](#try)). What it may be applied to depends on what the enclosing function returns:

| The function returns | Form | A failure gives |
|----------------------|------|-----------------|
| `Result[T, E]` | `r?` for a `Result[U, E]` | `Err(e)`, the error as it is |
| `Result[T, E]` | `r ? f` for a `Result[U, F]` | `Err(f(e))` |
| `Result[T, E]` | `o ? f` for an `Option[U]` | `Err(f())`, where `f` takes no arguments |
| `Option[T]` | `o?` for an `Option[U]` | `None` |

Any other combination is a compile error that says what to write, for example `an Option has no error to pass on: write o ? f to give one`, or `? passes the Err of r on, but function f returns an Option, which has no error to hold it`.

```whisker
fn read(s String) Result[Int, ParseError] {
  n := parseInt(s) ? fn() { BadDigit(s) } // an Option, given a reason
  Ok(n)
}

fn wrapped(n Int) Result[Int, ParseError] {
  h := half(n) ? BadDigit // a Result[Int, String], its error made into a ParseError
  Ok(h)
}
```

A function type may say that a function can fail like any other: `fn(String) Result[Int, String]` is a function that answers a `Result`. `map(xs, parse)` with a function that answers a `Result` is a list of them, one for each element, and each is handled where it is used.

## Integers

### Two integer types

An integer is an `Int`, a 64-bit signed number from `-9223372036854775808` to
`9223372036854775807`, or a `UInt`, a 64-bit unsigned number from `0` to
`18446744073709551615`. There are no sized integer types (`Int8`, `Int32`, ...),
and no byte or rune type.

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

### Unsigned integers

A `UInt` is written with the suffix `u`, and is a number of its own kind, not an
`Int` that happens to be positive. It is never mixed with an `Int` or a `Float`:
`h % 1024` with a `UInt` `h` is refused (`Cannot modulo UInt and Int`), and `h % 1024u`
is what to write. `+`, `-`, `*`, `/`, `%` and the comparisons work on two `UInt`s.
There is no unary minus: `-x` of a `UInt` and `-1u` are compile errors, since an
unsigned number has no negative. A subtraction that goes below `0u` is a
defect; a number that can be negative is an `Int`.

```whisker
fn bucket(h UInt, n UInt) UInt { h % n }

print(bucket(1000003u, 1024u))    // 579
print(18446744073709551615u / 2u) // 9223372036854775807
```

`UInt` is where a Go `uint`, `uint64` or `uintptr` goes (see
[Importing a Go package](#importing-a-go-package)), so a hash from `hash/fnv` is a
number to calculate with rather than a value that cannot be used. A property test or a
fuzz test may take a `UInt` argument, and the mutation tester changes a `UInt`
literal as it does an `Int` one (`0u` to `1u`, any other to `0u`).

### Overflow is a defect

Arithmetic does not wrap around. An operation on `Int`s whose result does not
fit in an `Int` is a defect (see [Defects](#defects)), like division by zero:
nothing takes it, and it ends the program with exit status 3. The
operations are `+`, `-`, `*`, unary `-` of the smallest `Int`, and `/` and `%`
of the smallest `Int` by `-1`. A `UInt` is the same: `0u - 1u` and the largest
`UInt` plus `1u` are defects, and so is a division by `0u`. Typed and untyped code, compiled and
interpreted, all say the same:

```whisker
max := 9223372036854775807
print(max + 1)      // ends here: error: Integer overflow, status 3
```

### Conversions

The core has exactly seven conversions, and no others:

| Function | Type |
|---|---|
| `parseInt(s)` | `String -> Option[Int]` |
| `parseFloat(s)` | `String -> Option[Float]` |
| `toString(v)` | any value to a `String`, as it prints |
| `toFloat(n)` | `Int -> Float`, or `UInt -> Float` |
| `truncate(x)` | `Float -> Int`, toward zero |
| `toUInt(n)` | `Int -> Option[UInt]`, `None` if `n` is negative |
| `toInt(u)` | `UInt -> Option[Int]`, `None` if `u` is more than the largest `Int` |

`int(v)`, `float(v)`, `string(v)` and `int(true)` are compile errors that name
the function to write instead. A finer conversion (bytes, runes, a width) goes
through a Go package in effect code.

A string is read as a number, ignoring space around it. Text that is not one,
or one outside the range of the type, is a `None`, to handle with `?`,
`unwrapOr` or `match`. `toFloat` and `truncate` cannot fail; `toUInt` and `toInt` give
`None` for a number the other type cannot hold. (`toFloat` of a `UInt` above 2^53 is
rounded to the nearest `Float`.) The names are function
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

`toUInt` and `toInt` do not guess either:

```whisker
print(toUInt(5), toUInt(-5))                       // Some(5) None
print(toInt(7u), toInt(18446744073709551615u))     // Some(7) None
```

### Division by zero

Integer division or remainder by zero is a defect (see [Defects](#defects)),
not an error: nothing takes it, and it ends the program with exit status 3.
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

- `-` negates an `Int` or a `Float`, and not a `UInt`. `!` negates a `Bool`; any other operand is an error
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

A call applies a function, a lambda, a built-in, or a type's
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
print("a-b" |> replace)          // error: replace requires 3 argument(s), got 1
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
print(g())                    // a defect: lower takes 1 argument, got 0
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

**Recursion.** A compiled program recurses as deep as Go's stack allows; the
playground, which runs programs without a Go toolchain, bounds the depth, and a
call nested deeper than its limit is an error. The playground counts the
expressions being evaluated, one inside another, in the same budget as the
calls (a call is worth 32 and an expression one level deeper is worth 1), so a
recursion under hundreds of levels of expression meets the limit sooner. The
parser refuses expressions and blocks nested more than 1000 levels deep, with
`error: expression nested too deeply (more than 1000 levels)`, in a compiled
program and in the playground alike. A chain of operators, pipes, calls,
members or subscripts counts a level for each link (`a + b + c` is a sum of a
sum), so a chain of 1000 terms is the longest. A *self tail call* takes no
depth at all: when a top-level function's body ends in a call to that same
function with every argument, the function starts over with the new arguments instead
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
written as a pipe, are ordinary calls, and so is
any call in a function with a contract.

### Lambda Expression

```ebnf
LambdaExpr = "fn" "(" [ ParamList ] ")" Block .
```

A lambda is `fn` without a name, and declares no result type: its result type
is inferred. A body that is one expression yields that expression. A longer
body yields, when it ends with an expression statement, that expression's
value (when that is an `if` with an `else`, the value of the branch taken); a
body that does not end in one yields `()`.

```whisker
double := fn(x) { x * 2 }
add := fn(a Int, b Int) { a + b }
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
or a member of an imported Go package or of a value held from Go. A member read
rather than called is a value of its own: a field is what it holds, and a Go
method is that method bound to what it was reached through, a function like any
other:

```whisker
import go "strings"

r := strings.newReplacer("a", "b")
swap := r.replace
print(swap("aaa"))              // bbb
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
fn show(p Point) String { toString(p.x) + "," + toString(p.y) }
fn adder(n Int) fn(Int) Int { fn(x Int) { x + n } }
points := [Point(1, 2)]
handlers := [fn(x) { x * 2 }]

print(adder(1)(2))              // 3: a call of what a call returned
print(handlers[0](3))           // 6: a call through an index
print(points[0] |> show)        // 1,2: a function of an indexed element
print(points[0].x)              // 1: a field of an indexed element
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
  `parse` returning a `Result[Int, String]` is an error, because `inc` would be
  handed a `Result`. Handle the failure in a function of your own (`fn(s String) Int {
  unwrapOr(parse(s), 0) }`). The one that runs second may fail, and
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

### Try

```ebnf
TryExpr = PostfixExpr "?"
        | PostfixExpr "?" ( identifier { "." identifier } | FuncLit ) .
```

`x?` is the value `x` holds when `x` succeeds: the `v` of `Ok(v)` or of `Some(v)`. When it fails, the enclosing function stops there and gives back the failure, so a function that calls one that can fail and wants to fail with it writes `?`. The rest of the block is what runs on success: `h := half(n)?` followed by more statements is a `match` on `half(n)` whose `Ok(h)` arm is the rest.

`x ? f` is the infix form. `f` makes the error the function gives back from what `x` failed with: for a `Result`, `f(e)` of the `e` it holds; for an `Option`, which holds none, `f()` with no arguments. `f` is a function literal, the name of a function (a dotted one such as `errors.wrap` too), or a constructor; a variant with no fields stands for itself, so `o ? Gone` is `o ? fn() { Gone }`.

Which form is meant is read from what follows the `?` on the same line: a name or an `fn` makes it infix, and anything else, a line end, an operator, a `)` or a `,`, leaves it postfix. Both are postfix operators, like a call, an index and a member, so they bind tighter than any binary operator and chain from the left: `a ? f ? g` is `(a ? f) ? g`, `parseInt(s) ? fn() { Bad(s) }` is one expression, and `half(n) ? Bad + 1` adds to the result of `half(n) ? Bad`. The operand `f` is only a name or a function literal; to apply a function and pass its result, put it in a literal: `r ? fn(e) { wrap(e, 1) }`.

```whisker
fn halve(a Int, b Int) Result[Int, String] {
  divide(a, b)? / 2 // divide fails: halve fails with the same Err
}
```

Where the enclosing function cannot give a failure back, `?` is a compile error that says why: a function that declares no result type, or one whose declared type is not a `Result` or an `Option`. A function that returns an `Option` may apply `?` to an `Option` and not to a `Result`, and a function that returns a `Result` may apply it to either, as the table under [Result Types](#result-types) says. With `r?` the error type of `r` has to be assignable to the error type of the function; when it is not, write `r ? f`. Inside a lambda it returns from the lambda, and a lambda declares no type, so the form is read when it runs. At the top level of a program, and in a `test` or `example` function, a failure that `?` meets ends the program with exit status 1 (the test fails), for a `None` as for an `Err`, and the failure is reported as one nothing handled.

`?` may stand in a branch of an `if` or an arm of a `match` that something follows, as a value or as a statement:

```whisker
fn plusOne(n Int) Result[Int, String] {
  k := if n > 0 { half(n)? } else { 0 }
  Ok(k + 1)
}
```

When `half(n)` fails, `plusOne` gives that `Err`; the branch that is not taken never runs `half`, which writing `half(n)?` on a line of its own first would not give. Every branch gives the value of its last expression, and an `if` with no `else` gives nothing, so the branches have to agree in their types as they do without a `?`; the failure the `?` passes on is not one of them. A nested `if` or `match` works the same, from the inside out.

`?` may not stand where its operand may not run: on the right of `&&` or `||`, or in the guard of a `match` arm, nor in a `requires` or `ensures` clause, which states what is true and does not leave the function. The compiler refuses it; handle the result in a binding first.

### Match Expression

```ebnf
MatchExpr = "match" Expr "{" { MatchArm } "}" .
MatchArm  = Pattern [ "if" Expr ] "=>" ( Expr | Block ) [ "," ] .
Pattern   = CtorPattern | TuplePattern | ListPattern | LitPattern | RangePattern | "_" .
CtorPattern  = Constructor "(" [ SubPattern { "," SubPattern } ] ")" .
SubPattern   = identifier | Pattern .   (* a lower-case identifier binds the field *)
TuplePattern = "(" SubPattern "," SubPattern { "," SubPattern } [ "," ] ")" .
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
in a block (`{ d := { k: 1 }; d }`) or bound first. A block arm is worth its
last expression.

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
subject that is not a number never matches. A `UInt` subject matches `UInt`
bounds only, compared exactly; an `Int` bound never matches it. `_` matches anything.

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

A tuple is covered once every combination of its elements is, and the error names the missing one: leave the `(Err(_), Err(_))` arm out of the `match` above and it does not compile (`match does not cover (Err(_), Err(_)); add an arm for it or a _ arm`). An arm of a tuple pattern that earlier arms already cover is `unreachable-arm` too.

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

A literal of another kind than the value it is compared with does not match: `Some(0)` against `Some(Some(2))` falls through to the next arm, and is not an error.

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

#### Tuple Patterns

A pattern in parentheses with a comma takes a tuple apart, element by element, and each element is any pattern: a name, `_`, a literal, a constructor, a list pattern or another tuple pattern. It is how two results are looked at together:

```whisker
fn both(a Result[Int, String], b Result[Int, String]) String {
  match (a, b) {
    (Ok(x), Ok(y)) => "sum " + toString(x + y),
    (Err(e), Ok(_)) => e,
    (Ok(_), Err(e)) => e,
    (Err(e), Err(f)) => e + " and " + f
  }
}
```

A tuple pattern on a value known not to be a tuple, or a tuple of another size, is a compile error. A self tail call in the arm of a tuple pattern is still a loop.

#### Exhaustiveness

Every `match` must cover every value its subject can have. One that leaves a
value out is a compile error that names it:

| Subject | Covered by |
|---------|------------|
| a sum type | an arm for every variant (and every value of each field) |
| `Bool` | `true` and `false` together |
| a list | list patterns that between them take every length (`[]` with `[_, .._]`, or `[]`, `[x]` and `[x, y, .._]`), or a `_` arm |
| a tuple | arms that between them cover every combination of its elements; each element is covered as it would be alone |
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

A tuple is taken apart where it is bound:

```ebnf
DestructStmt   = "(" BindingPattern "," BindingPattern { "," BindingPattern } ")" ":=" Expr newline .
BindingPattern = identifier | "_" | "(" BindingPattern "," BindingPattern { "," BindingPattern } ")" .
```

```whisker
(oks, errs) := partition(results)
(name, (x, _)) := ("a", (1, 2))
```

A binding has to match every value, so it takes only names, `_` and tuples of them; a literal, a constructor or a list there is a compile error (`the left of := must be a name, _ or a tuple of them`); to take any other shape apart, use `match`. A typed binding with a tuple type, `x (Int, Int) := v`, reads its parentheses as the type, and `x (Int) := v` means `x Int := v`. Each name is bound as a plain one is, and cannot be bound twice in one scope.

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

That is a defect (see [Defects](#defects)), not an error: nothing takes it,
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
a value needs a result type. A function that can fail returns a
`Result[T, E]` or an `Option[T]` (see [Result Types](#result-types)). Grouped parameters share the type that follows
them: in `fn add(a, b Int)`, both are `Int`. A function without a result type
returns `()`: its result type is `Unit`.

A block has a value: its last expression. A function that declares a result
type returns the last expression of its body, however many statements come
before it. What counts is one expression, not one line, so a pipe that spans
lines qualifies. The last statement may be an `if` with an `else`, or a
`match`, whose branches give the value; an early exit is written as
`if c { a } else { rest }`. A body that ends in anything else (a
binding, a function) has no value to return, and is refused with `does not
return on all paths`. A function without a result type returns nothing,
whatever its body ends with, and one declared `Unit` has no value to give
either.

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

fn square(x Int) Int { x * x }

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
does nothing else. A pure function (or lambda) may call only other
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
  since a failure is a value;
- every member of a Go package imported with `import go`;
- every member of the standard packages (`clock`, `random`, `env` and testing);
- a call of a function or lambda whose type says it has effects.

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

`whisker verify -strict` closes that place, on the principle that what cannot
be shown to hold is refused. There, calling a value whose type is not known, or
a method of a Go value, counts as an effect: a pure function or a contract
clause that does it is an error, and a lambda that does it is a lambda with
effects. A value of no known type, or a builtin that has effects, may not be
passed, bound, returned or stored (as a field, or an element of a `List` or
`Dict` written out) where a pure function type is wanted, or a type that holds one (a `List`,
an `Option`, a tuple, a struct with a function field). So is a value whose
type is only partly unknown (a `List[Dynamic]`, a tuple with a `Dynamic` member)
where the type wanted holds a pure function at that place. Give the value a
type, for instance by reading it with `decode`, or, where a function type is
wanted, declare it `effect fn`.

A failure is a value, not an effect: a pure function may be
declared to fail (`fn parse(s String) Result[Int, String]`). A defect (division by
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
of their own, and are allowed on named functions, not on a lambda.
`whisker fmt` writes each clause on its own line, indented two spaces, with the
opening brace on a line of its own.

```whisker
fn abs(x Int) Int
  requires x > -9223372036854775807
  ensures result >= 0
{
  if x < 0 { -x } else { x }
}
```

Every clause is checked each time the function runs, under `whisker run`,
`whisker build` and `whisker test` alike: the `requires` clauses on the way in,
in order, and the `ensures` clauses on the value about to be returned,
whichever path of the body it comes from.

A clause that does not hold is a *defect*, not an error. A contract is the
program's own promise about itself: a `requires` that does not hold means a
function was called wrongly, an `ensures` that does not hold means it answered
wrongly, and a correct program never meets either. So nothing in the language
handles one. There is no form that turns it into a value. The program stops, writes a report
to standard error and ends with exit status 3. (1 stays the status of an error
nothing handled. 2 is never used: the Go runtime ends a program with 2 for a
panic of its own, which a report could not be told from.) There is no
transition period; a program that used to catch a violation now ends at it, and
the report says where.

A contract violation is not an `Err`, so no `match` or `unwrapOr` sees it either: a function that has a contract and also returns a `Result` still ends the program when the contract is broken.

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
names that. A `requires` that mentions only `lo` and
`hi` reports those two and not `x`. A global the clause reads is not listed,
since the function has no value of its own to show for it, and neither is a name
that is no parameter. An `ensures` that names `result` and a global reports only
`result`:

```whisker
limit := 10
fn below(x Int, y Int) Int
  ensures result < limit
{
  x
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
function held in a variable, or passed to `map`), and a partially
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
where it comes in, giving an `Err` when it is wrong, and let the contract guard
what lies behind that check:

```whisker
// The contract: a caller that gets this wrong has a bug.
fn clamp(x Int, lo Int, hi Int) Int
  requires lo <= hi
{
  if x < lo { lo } else if x > hi { hi } else { x }
}

// The door: the range comes from outside, so it is checked as an error.
fn clampInput(x Int, lo Int, hi Int) Result[Int, String] {
  if lo > hi { Err("lo is above hi") } else {
    Ok(clamp(x, lo, hi))
  }
}

print(clampInput(15, 0, 10)) // Ok(10)
print(unwrapOr(clampInput(1, 5, 2), -1)) // -1
```

The rule of thumb is to ask where the value came from. A value the program
computed itself, from values it has already checked, is the program's to get
right: write a contract. A value that came in from a user, a file or the
network is not the program's to get right: give an `Err`. A program is
usually both, with the entrance doing the checking and the functions behind it
keeping their promises:

```whisker
// Inside: the program's own promises. A caller that breaks one has a bug.
fn percent(part Int, whole Int) Int
  requires whole > 0
  requires part >= 0
  ensures result >= 0
{
  part * 100 / whole
}

// The entrance: both numbers arrive as text from outside, so every way they
// can be wrong is an error the caller can handle.
fn percentOfText(part String, whole String) Result[Int, String] {
  p := parseInt(part) ? fn() { "part is not a number" }
  w := parseInt(whole) ? fn() { "whole is not a number" }
  if w <= 0 { Err("whole must be above zero") } else {
    if p < 0 { Err("part must not be negative") } else {
      Ok(percent(p, w))
    }
  }
}

print(percentOfText("3", "4")) // Ok(75)
print(unwrapOr(percentOfText("three", "4"), -1)) // -1
print(percentOfText("3", "0")) // Err(whole must be above zero)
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
overflows; no overflow side condition is generated yet. A `UInt` is an unsigned
64-bit vector, compared, divided and taken the remainder of as one (`bvult`,
`bvudiv`, `bvurem`). A division adds the question whether its
divisor can be zero. A call of another pure function is not expanded: its
`requires` is proved at the call and its `ensures` is assumed of the value it
returns, so each function is proved once, against its own contract. A function
whose proof relies on the contract of a callee that is not itself proved is
reported as `unknown`, and so is a counterexample that depends on what a
callee promises rather than on what it does.

A tuple is its elements, one solver symbol each, so tuple values, tuple
bindings (`(a, b) := p`) and tuple patterns are translated, and a
counterexample shows a tuple parameter whole, as `p = (0, true)`. A `List` of
integers, bools or lists of them is a list datatype, built from an empty list
and a constructor that puts an element in front: a list pattern tests which
built it and names what it takes off, a list literal is built from them, and
two lists compare with `==` and `!=`. A counterexample shows a list as
`xs = [3, 0]`. A `match` that takes a list or a tuple apart covers every value,
as the checker made sure, and needs no `_` arm. A function may call itself on
the rest a list pattern took at least one element off one of its parameters
(`[x, ..rest] => larger(x, max0(rest))`), passed in that parameter's place: the
call is replaced by the function's own contract, as a call of another function
is, which is a proof by induction on the length of the list. Any other
recursion is out of scope, and so is a list of tuples.

| Report | Meaning | Exit status |
|--------|---------|-------------|
| `proved: f` | no input breaks the contract | 0 |
| `counterexample: f (x = -9223372036854775808)` | this input does; the clause it breaks follows | 1 |
| `unknown: f (reason)` | z3 did not decide in time (`-timeout`, default 10s per obligation) | 1 |
| `skipped: f (reason)` | outside what is translated: recursion other than on the rest of a list, a float, a string, a list of tuples or a dict | 0, or 1 with `-strict` for a function with a contract |

Without the `requires` clause, the `abs` above is disproved:

```text
counterexample: abs (x = -9223372036854775808)
  breaks: ensures result >= 0
```

since `-x` of the smallest `Int` is not an `Int` (the solver wraps it; the
program stops with a defect). A file with no function to verify says so and
exits 0. Without `-strict` the functions to verify are the pure ones that have a
contract; with it, every pure function is one. Without `z3` on the `PATH` the
command says how to install it and exits 1.

`-strict` verifies every pure function, not only those with a contract. A function with no contract is proved for the divisions it makes and for the `requires` of the functions it calls, so a division by a value that may be zero is a counterexample. Nothing is shown about its result, since it has no `ensures`. A skipped function with a contract is a failure: its line is printed as before, the exit status is 1, and the command adds a note on stderr that it refused the skipped functions. A skipped function with no contract is only reported. Without `-strict` a skip changes nothing, so a file that cannot be translated still exits 0, and a function with no contract is not verified at all. Use it where a silent skip would let unchecked code through, such as a CI gate. It also checks purity strictly, as described under [Pure Functions and Effects](#pure-functions-and-effects): a pure function that calls a value of no known type is an error, and the file is not verified.

`whisker guard -since <rev> [files]` compares the declarations of each file with the ones it had at a git revision, and reports each one that was loosened: a `requires` or `ensures` clause removed or changed, a pure `fn` made `effect fn`, a function with a contract removed, or an `import go` added. It exits 1 when it reports anything. `whisker check [-since <rev>] [-timeout d] [files]` runs `verify -strict` and, when `-since` is given, `guard` on the same files, and exits 1 if either refuses. It is the one command to put in CI or an agent hook. The [guardrails guide](../guardrails.md) describes what a person reviews with them and what they do not catch yet.

### Returning a Value

A function has no return statement. It gives the value of the last expression of its body, and a lambda block, an `if` branch and a block `match` arm are each worth their last expression the same way. A function with a result type (other than `Unit`) returns that expression; a function with no result type, or `Unit`, returns nothing.

An early exit is written by giving each path its value: `if c { a } else { rest }`, or a `match`, or `?` (see [Try](#try)); `f()?` passes on a failure of `f` and gives its value otherwise.

`return` was the return statement and has been removed. The word stays reserved: writing it is a compile error from the parser that says what to write instead (`return was removed: a function gives the value of the last expression of its body; ...`). `whisker fmt` still reads old sources and rewrites the returns that can go without copying code: a `return` that ends a body, one in each branch of a final `if`/`else` or `match`, an early exit at any depth (it becomes an `else`), an else-if chain, and a bare `return` in a function that gives nothing. In a lambda it rewrites only a final `return`, or branches whose values are all literals of one kind, because a lambda declares no type and its branches must agree. A `return` whose removal would need the rest of a block copied into more than one branch, such as `if a { if b { return 1 } } return 2`, is left as written, and the compiler refuses it; rewrite those by hand.

A function whose result is a `Result[T, E]` or an `Option[T]` ends in `Ok(v)` or `Err(e)` (or `Some(v)` or `None`).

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
A branch that gives a `Result` and one that gives a plain value are two types,
so the branches disagree: write `Ok(v)` in the second.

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

Give each branch its value as its last expression. A `?` is allowed there (see [Try](#try)): it passes its failure on
as the value of the whole `if`, and the rest of that branch runs only when there
is none. An `if` at the end of a function body is the value of the function when each branch ends in an expression.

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

parsed := u.parse("https://example.com/a/b")?
print(parsed.host)                       // example.com
```

**Names.** The package is called by the last element of its path — `url` for
`"net/url"` — except that a major-version element belongs to the module, so
`"github.com/x/y/v2"` is `y`. When that leaves a name a program cannot write,
such as one that is a reserved word or holds a `-`, a name before the path
gives it one. Go names are spelled the way Whisker writes names:
`strings.toUpper` is `strings.ToUpper`, and `sts.newFromConfig` is
`sts.NewFromConfig`. An initialism is lowercase with the rest of its word:
`time.rfc3339` is `time.RFC3339`, `json.htmlEscape` is `json.HTMLEscape`,
`url.parseRequestURI` is `url.ParseRequestURI`. The compiler reads the exported
names of the package when it builds and matches what is written against them
without regard to case; an exact spelling is preferred, so a package with both
`Foo` and `FOO` gives `Foo` for `foo`. A name that matches several names
differing only in case is a compile error listing them, and one that matches
none is a compile error naming the package. Go's own capitalised spelling is a
compile error that names the lowercase one. A Go method `String()` is written
`.string()`. The playground has no Go to call, so it does not read any package.

**Types.** The compiler reads the types of the Go packages a program imports,
and a call of a Go function or method is checked against them: the number of
arguments, the type of each, and where `_` may stand. What the call answers has
the type Go gives it, so `strings.toUpper(5)` is a compile error (`Argument 1:
expected String but got Int`) and `strings.repeat("a")` is one too
(`strings.repeat expects 2 arguments but got 1`), rather than a defect when the
program runs. A Go type maps to a Whisker type like this:

| Go | Whisker |
|----|---------|
| `int`, `int8` … `int64`, `uint8`, `uint16`, `uint32` | `Int` |
| `uint`, `uint64`, `uintptr` | `UInt` |
| `float32`, `float64` | `Float` |
| `string`, `[]byte` | `String` |
| `bool` | `Bool` |
| `[]T`, `[N]T` (but not a byte slice) | `List[T]` |
| `map[string]T` | `Dict[T]` |
| `any`, `interface{}` | `Dynamic` |
| a trailing `error` | `Result[…, String]` |
| several results | a tuple |
| a struct, a pointer to one, an interface with methods | the Go type, written `pkg.Type` |

A pointer and a value of a type are the same type. A named type whose underlying
type is one of the first rows is read as that: `time.Duration` is an `Int`,
`url.Values` a `Dict[List[String]]`, and `time.Time` a `String`. What the table does
not cover — a generic function or type, a channel, a function value, a map keyed
by anything but text — is a `Dynamic`, and is called as it always was, checked when
the program runs.

- Several results from a Go function are a tuple, `(a, b)`, not a list. A tuple
  goes where Go wants a slice, an array or an `any`, its elements converted to
  the element type.
- A Go array is a `List`. Only a byte slice is a `String`.
- A parameter of Go's `uint`, `uint64` or `uintptr` takes a `UInt` and nothing
  else: an `Int` there is a compile error, so `strconv.formatUint(5, 10)` is
  written `strconv.formatUint(5u, 10)`. A parameter of `uint8` … `uint32` takes an
  `Int`. A `Float` parameter takes an `Int` or a `Float`, and not a `UInt`: write
  `toFloat(x)`.
- A `Dict` goes where Go wants a struct, as it did, and `()` goes where Go has a
  nil (a pointer, an interface, a slice, a map). A value of a Go struct does not
  go where a `Dict` is wanted: that is a compile error.
- A type of an imported package is written `pkg.Type`, anywhere a type may be
  written: `fn hostOf(x u.URL) String { x.host }`, with `u` the name the package
  goes by. `url.URL` stands for `*url.URL` as well.
- A named type that is read as a number or text keeps its Go type through
  arithmetic, as it does in Go, so its methods are still there: `time.second * 90`
  is a `time.Duration`, and `(time.second * 90).string()` is `1m30s`. Whisker has
  no untyped constants, so a plain number takes the place of Go's: `90 * time.second`
  and `time.second + n` are a `time.Duration` too, and so is `-time.second`. Two
  different named types do not meet, as in Go: `time.second + time.january` is a
  compile error (`Cannot add time.Duration and time.Month`). A comparison is a
  `Bool`, as it was. A Go number is still a number where one is wanted, so
  `n Int := time.second / time.millisecond` is `1000`, and it prints as the number
  (`print(time.second * 90)` shows `90000000000`). The same holds for a type read
  as a `UInt`, a `Float` or a `String`; a result that does not fit the type (an
  `os.FileMode` past 32 bits) is a defect, as an overflow is for an `Int`.
- A Go type is converted to by writing it as a call, `time.Duration(5)`, as in Go,
  and the result has the type's methods: `time.Duration(90000000000).string()` is
  `1m30s`, `time.Month(3).string()` is `March`. The type is written as Go spells
  it, with its capital, so it reads the same in Whisker and Meow (a capital is a
  type everywhere in Whisker); the lowercase spelling every function has is a
  compile error that says to write `time.Duration(5)`. Only a type that is read as
  a number, text, a `List` or a `Dict` can be converted to, and the argument has to
  be what it is read as: `time.Duration(1.5)` and `time.Duration("x")` are compile
  errors, a `UInt`-based type takes a `UInt`, and another Go type with the same
  representation goes (`time.Month(time.second)`). A struct has nothing it is read
  as, so `url.URL(x)` is a compile error (`url.URL is a Go type, not a value, so
  it cannot be used as one`). A type narrower than an `Int` is held to its range:
  `os.FileMode(-1)` is a defect, not a wrapped number. The playground converts to
  the types of the packages it has (`time.Duration`, `time.Month`, and so on).
- A member of a Go value is typed too. A field has the type Go gives it; a method
  is checked like a function, and a method that has no result of its own answers
  its receiver. A member that is read rather than called is a function of the
  method's signature (`f := p.hostname` is an `fn() String`).
- A call that can fail answers a `Result`, and a method is no different:
  `p.unmarshalBinary(text)` as a statement of its own is a compile error (`this
  Result[url.URL, String] is never used`), as it is for any other value dropped.
  Take it apart with `?` or `match`, or discard it on purpose with `_ := …`.

If the types of a package cannot be read (no Go toolchain, a package that will not
load), its calls are left to be answered when the program runs, and the error comes
from `go build`.

**Results.** What comes back is read if Whisker has a shape for it and held if
not. A record is a value of its Go type, which the program reads with a dot,
under the names a Whisker program writes — `p.host`, and Go's own spelling
`resp.StatusCode` for `resp.statusCode`. It is not indexed: `p["host"]` is a
compile error that says to write `p.host`, since the type is known and two ways
of reading a field would be one too many. (A `Dynamic` — what
`json.unmarshal(text, _)` gives back — is a `Dict`, and is read by key as ever.)
A method the name spells exactly is the method even when a field has the same
name in lower case. A `time.Time` becomes its text; a trailing `error` becomes the
`Err` of a `Result[T, String]` that holds its text. A client, a connection, a handle — anything with methods and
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

p := u.parse("https://example.com/a/b?x=1")?
print(p.host)                            // example.com
print(p.hostname())                      // example.com

d := time.parseDuration("90m")?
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
change has somewhere to show; the checker knows it, and types the call as the
receiver's type:

```whisker
import go u "net/url"

q := u.parseQuery("x=1&y=2")?
print(q.set("z", "9"))                   // {x: [1], y: [2], z: [9]}
print(q)                                 // {x: [1], y: [2]}
```

A method with nothing to say is not the same as one whose answer is nothing: a
search that found nothing answers `()`, and a method that failed answers with
an error.

Go has a nil and Whisker does not. What Go gives back as nothing (a function
with no result, a nil pointer, interface, slice or map) arrives as the unit
value `()`. A `List`, a `Dict` or a Go value may be compared with `()` for that
(`xs == ()`), the one comparison between different types that is allowed; a value
of any other type is never `()`, so asking is a compile error, and a `Dynamic`
is asked `== ()` or settled first. JSON is read the same way: a `null` is `()`, and `()` is written as `null`.

A Go `uint`, `uint64` or `uintptr` is a `UInt`, whatever its value, so a hash from
`hash/fnv` or `strconv.parseUint` is a number like any other
(`18446744073709551615u`) and is calculated with (`h.sum64() % 1024u`). A smaller
Go integer is read as an `Int`, and an `Int` given to a Go parameter of a narrower
unsigned type (`uint8` … `uint32`) is checked against its range: one that does not
fit is a defect, not a wrapped number. A Go constant past the largest `Int`, such as
`math.MaxUint64`, is a `UInt` when it fits 64 unsigned bits (`math.maxUint64 % 1024u`), and refused (`does not fit in an Int`) when it fits neither.

Some things are held where they would otherwise be read wrongly: a
record with no field to read and methods to call, which shows as what it says
of itself; a record met again while it is being read, and anything more than 64
levels down. A pointer to a plain number or text
(`*int`, `*string`, a named kind such as `*time.Duration`) is a value of its own,
not the number or text it points at: it is typed `*Int`, `*UInt`, `*Float`,
`*String` or `*Bool`, is held as the pointer, and shows as `<*Int>`. A nil one is
`()`, so `p == ()` asks. `p.deref()` reads what it points at now, every time, as
the type it points at (`Int`, `UInt`, `Float`, `String` or `Bool`); on a nil `p`
it is a defect. `p + 1` and an `Int` binding given `p`
are compile errors that point at `.deref()`. Two pointers are compared only with
`()`: `p == q` is a compile error that names `.deref()`, because the address of a
pointer is not a value. A Go parameter of type `*T` takes a
pointer, `()` or a value of `T`; the Go type pointed at has to match, so a `*Int`
from `flag.int` is not a `*int64`. A pointer type cannot be written (`fn f(p *Int)`
is a parse error); a `Dynamic` parameter takes a pointer, and a Go parameter of
type `any` receives the pointer itself (`fmt.sprintf("%v", p)` prints an address).
`json.marshal` writes what the pointer points at only because Go's `encoding/json`
does so for a pointer. `flag.int` is used by
keeping what it gave, calling `flag.parse()`, then `n.deref()`.

A program written before the dot was the one way to read a field can be moved by
`whisker fmt` (and `meow fmt`), which writes `v["field"]` as `v.field` wherever the
checker knows `v` is a Go struct. The index is matched against the field by the
name the program reads it under, and the dot is spelled in the dialect's own way
(`rawQuery` in Whisker, `raw_query` in meow). A chain is rewritten whole:
`r["url"]["host"]` becomes `r.url.host`. A `Dict`, a `url.Values` and a `Dynamic` are
indexed by key and are left as they are, as is every index that is not a string
literal. `fmt` needs the Go packages' types to tell which is which, so a program
with no `import go` is never touched, and when the packages cannot be read (no
Go toolchain, a package that will not load) nothing is rewritten. It reads them with
the Go toolchain but never goes out to the network: the Go commands it runs have
`GOPROXY=off` and `GOTOOLCHAIN=local`, and `-mod=mod` added to `GOFLAGS`, so a module
that is not in the Go module cache is a package that cannot be read (a build puts it
there), and the toolchain's own messages are not shown. Other type errors in the
program do not stop it. Formatting the result again changes nothing. `fmt -w` writes
through a temporary file and a rename, so a failed write leaves the original, keeps its
permissions, follows a symbolic link to the file it points to, and does not write a
file whose formatted text is the same.

**Arguments.** A function taking an empty interface — `fmt.sprintf`,
`json.marshal` — gets the plain Go value behind the Whisker one: what was read
out of Go arrives as the Go value it was, and what the program wrote itself
arrives as a plain one, a list or a tuple as a slice and a dict as a map. A
tuple can also be passed where Go wants a slice or an array, its elements
converted to the element type. A list of ints read from a Go `[]byte`, arrives
as a `[]byte`; any other list of ints arrives as a slice of `int64`. A function that takes a context is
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

Generics, channels, and functions taking functions are not reached this way.

The playground has no Go toolchain, so it reaches only the Go packages built
into it: `strings`, `strconv`, `math`, `unicode`, `unicode/utf8`, `regexp`,
`encoding/json` and `time`. They are called as above, through the same bridge
and under the same rules about effects. Any other `import go`, a pinned one
(`@version`) included, is refused before the program runs, so that nothing it
printed comes first; the refusal lists the packages the playground has and the
command that runs the program with them all, `whisker run file.wsk`.

#### Out-parameters: `_`

Some Go functions do not return what they find; they write it through a pointer
the caller made, as `json.Unmarshal(data, &v)` does. A program has no pointer to
make, so an argument written `_` stands for one: the bridge makes the target,
hands the function a pointer to it, and after the call gives the target's value
back as the result of the call.

```whisker
import go "encoding/json"

effect fn nameOf(text String) Result[String, String] {
  cat := json.unmarshal(text, _)?
  Ok(cat["name"])
}

print(nameOf("{\"name\": \"Tama\", \"age\": 3}"))   // Ok(Tama)
print(nameOf("{\"name\": "))                          // Err(unexpected end of JSON input)
```

What gets made depends on the Go parameter `_` lands on:

- A pointer, `*T`: a `T` is made and a pointer to it passed. What comes back is
  that `T`, read the way any Go value is.
- `any`, `interface{}`: an `any` is made and a pointer to it passed, which is
  what `json.Unmarshal`, `gob` and the decoders like them want. What was
  written is read as Go's plain values are: a `map[string]any` is a `Dict`, a
  `[]any` a `List`, a `string` a `String`, a `bool` a `Bool`, a `float64` a
  `Float` and `nil` is `()`. A JSON number is always a `Float`, as Go reads it.
- Anything else is a defect: `_ marks where a Go function writes its result, so
  the parameter has to be a pointer or any; this one is int`.

What the call answers is the out-value together with whatever the function
returns itself:

| The Go function returns | The call answers |
|-------------------------|------------------|
| nothing | the out-value |
| only an `error` | `Result[out, String]`: `Ok` of the out-value, or `Err` of Go's error text |
| results `R...` | the tuple `(out, R...)` |
| results `R...` and an `error` | `Result[(out, R...), String]` |

With more than one `_` in a call, the out-values come back as a tuple in the
order they are written, ahead of the function's own results. The type of an
out-value is that of what the parameter points to (`*T` gives `T`), and a `Dynamic`
for an `any`. `_` is only an
argument of a Go call, a function of a package taken in with `import go` or a
member of a Go value; anywhere else it is a compile error: `_ marks a Go
out-parameter, so it only goes in a call to a Go function`. A Go call is an
effect, so it is made in `effect` code, as any other is.

A function field of a record or sum type the program declares is not a Go
function, so `_` is refused in a call of one as well, and the error names the
field and its record: `h.run(_)` where `run` is a field of `Handler` is a compile
error. The checker settles this from the receiver's type where it knows it; a
receiver whose type it does not know keeps the run-time check.

### Type Declarations

```ebnf
TypeDecl      = "type" identifier [ TypeParams ] ( AliasDecl | NewTypeDecl | StructDecl ) .
AliasDecl     = "=" TypeExpr newline .
NewTypeDecl   = TypeExpr newline .
StructDecl    = "struct" "{" ( { Field [ "," ] newline } | { Variant [ "," ] newline } ) "}" .
Field         = identifier TypeExpr .
Variant       = identifier [ "(" [ VariantField { "," VariantField } ] ")" ] .
VariantField  = identifier [ TypeExpr ] .
```

| Form | Meaning |
|------|---------|
| `type A = Int` | `A` is another name for `Int` |
| `type A Int` | `A` is a new type, distinct from `Int` |
| `type P struct { x Int }` | a struct |
| `type S struct { Circle(r Float), Dot }` | a sum type |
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
be read with `.` when every variant has it.

### No methods or interfaces

The language has no methods and no interfaces. Everything is a plain function:
a value's behaviour is a function that takes the value as its first argument.
`x.field` reads a field, and a field that holds a function is called with a
dot, `h.run(x)`; a member of a value held from Go is Go's, and is called with a
dot as before.

Writing a method, `fn (c T) name(...)`, or an interface, `type T interface {
... }`, is a compile error that says what to write:

```text
methods are gone: write a function that takes the value as its first argument, e.g. fn area(s Shape) Float, and call it as area(s) or s |> area
interfaces are gone: use a sum type for a closed set of cases, or pass the function itself (a parameter of type fn(T) R)
```

A call such as `c.show()` on a value of a type the program declares, where
`show` is not a field, gives the first. The forms to use instead:

```whisker
type Cat struct { name String, age Int }

// A function over the value, called plainly or with the pipe.
fn show(c Cat) String { c.name + " (age " + toString(c.age) + ")" }
print(show(Cat("tama", 2)))     // tama (age 2)
print(Cat("tama", 2) |> show)   // tama (age 2)

// A sum type for a closed set of cases, taken apart with match.
type Shape struct { Circle(r Float), Rect(w Float, h Float) }
fn area(s Shape) Float {
  match s { Circle(r) => 3.14 * r * r, Rect(w, h) => w * h }
}

// The function itself, when the behaviour is the caller's to choose.
fn describe(label fn(Cat) String, c Cat) String { label(c) }
print(describe(show, Cat("tama", 2)))
```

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
  Err(error E)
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

`Result[T, E]` is one ordinary sum, whatever `E` is, and there is no other result type. `?` works on it and on an `Option` (see [Try](#try)).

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

**Names a program may declare.** The two types are held under internal names (`__Option` and `__Result`, with `__Some`, `__None`, `__Ok` and `__Err`) that a program cannot write: a name that starts with `__` is refused. They are shown as `Option`, `Some`, `None`, `Result`, `Ok` and `Err` in Whisker, and as `hunt`, `caught`, `missed`, `landing`, `landed` and `tumbled` in Meow. A program may therefore declare a type called `Option` or `Result`, or variants called `Some`, `None`, `Ok` and `Err`, without touching the built-in ones: its own `Option` and the built-in one are two different types, and `head` answers the built-in `Option` whatever the program declares. Inside such a program the program's own names are what `Option` and `Some` mean; a built-in is reached through a function that returns one (`head`, `find`, `get`, `parseInt`).

### Expression Statement

Any expression can stand as a statement, but its value must not be left
unused. In every block (a function body, a lambda body, the branches of an `if`,
the arms of a `match`, and the top level of a program) each expression statement
except the block's last has to have type `Unit`; the last one is the block's
value (see [Function Declaration](#function-declaration)). An expression statement of any other type is a
compile error that names the type and the two ways out:

```text
error: this Result[Int, String] is never used: use it, or write _ := … to discard it
```

Use the value (bind it, pass it on with `?`, take it apart with `match` or
`unwrapOr`), or discard it on purpose with `_ := …`. `_` binds nothing, so it may
be written as often as is wanted in one scope, and it cannot be read. A
statement `f(x)?` is judged by the type the `?` unwraps to.

The rule has these edges:

- A program has no value, so at the top level the last expression is not
  exempt: every top-level expression statement must be `Unit`.
- A function that declares no result type, or declares `Unit` (so an `effect fn`
  with none), has no value either, so its last expression is checked like the
  others. A function that declares a result returns its last expression.
- An expression of unknown type (gradual typing) is not refused; only a known
  type other than `Unit` is.
- Assertions (`assert`, `assertEq`, ...), `seed` and `each` give `Unit`, so they
  may stand as statements. `assertViolates` answers with the report of a broken
  contract, which is a value: use it or discard it.

```whisker
fn check(x Int) Result[Int, String] {
  if x < 0 { Err("negative") } else {
    Ok(x)
  }
}

effect fn runChecks(x Int) Result[Int, String] {
  v := check(x)? // a failure ends runChecks here
  print("checked")
  Ok(v)
}
```

## Built-in Functions

Built-ins are [predeclared identifiers](#predeclared-identifiers) and can be
rebound. The [standard library reference](stdlib.md) describes each one.

| Function | Purpose |
|----------|---------|
| `print(args...)` | print values |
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
| `partition(results)` | a list of `Result`s split into `(values, errors)`, each in order |
| `upper(s)`, `lower(s)`, `trim(s)` | change case; strip whitespace |
| `replace(s, old, new)`, `pad(s, width)` | replace text; pad with spaces |
| `contains(s, sub)` | whether `s` contains `sub` |
| `indexOf(s, sub)` | character offset of `sub` in `s`, or `-1` |
| `split(s, sep)` | split `s` around `sep` |
| `join(list, sep)` | join strings with `sep` |
| `slice(s, start, end)` | substring by character position |
| `parseInt(s)` `parseFloat(s)` | text to an `Option[Int]` or `Option[Float]` |
| `toString(v)` | any value as it prints |
| `toFloat(n)` `truncate(x)` | `Int` to `Float`, `Float` to `Int` |
| `assert(cond [, msg])` | test assertion |
| `assertEq(got, want [, msg])` | test assertion |
| `assertNot(cond [, msg])` | test assertion |
| `seed(values...)` | an example input for a property or fuzz test |

The members of an imported Go package are named after the package:
`strings.toUpper`, `os.readFile`, `http.get`, ... An initialism is lowercase
with its word (`time.rfc3339`, `json.htmlEscape`): the compiler matches the spelling against
the package's exported names.

A test function gives nothing back. A function of a test file whose name starts
with `test`, `prop`, `fuzz` or `example` (followed by a capital or a digit) fails
through `assert`, `assertEq`, `assertNot` or an error that `?` passes up, never
through a value it returns, so writing a return type on it (`Bool`, or even
`Unit`) is a compile error: `test function testEq returns nothing: state what it
checks with assert`. Without a return type, a last value that is not used is the
usual "never used" error.

### Property tests

In a `*_test.wsk` file, a function named `propXxx` is a property. `whisker test`
runs it on generated inputs and reports the first that makes it fail.

- Every parameter needs a type annotation, and there must be at least one. The
  types that can be generated are `Int`, `Float`, `Bool`, `String`, `UInt` and
  `List`. A `List[T]` is made of elements of type `T`, which may be any of these
  types, a `List` included (`List[String]`, `List[List[UInt]]`), and a failing list is shrunk
  by shrinking its elements too; a `List` with no type argument is a list of
  Ints. A `List` of any other element type (`Dict`, a declared type, a tuple) is
  refused. A fuzz function takes the same except `List`. The generated ints include the smallest and the largest `Int`, so a
  property that adds or multiplies them meets the overflow defect; the generated `UInt`s cover 0 to 2^64-1, with the largest as an edge.
- An input passes when the body returns with no failed assertion or error that
  `?` passed up to it. A defect and a panic fail it too.
- It runs on 100 inputs, or `-prop-count <n>` (1 or more). Edge values come
  first. A generated string or list has 0 to 20 elements.
- `-seed <n>` fixes the inputs; a failure always prints the seed.
- A failing input is shrunk, each argument on its own, in at most 1,000
  attempts. The report shows the shrunk input, the original and the seed.
- `seed(values...)` as a statement of the body adds an example that runs first
  and is not counted. It is worked out before the generated inputs and before
  the body, so its values may not use a parameter or a name the body binds at
  its top level; a top-level name of the file may be used.
- A seed takes one value for each parameter, of exactly that parameter's
  type: `Int`, `UInt` and `Float` are never mixed, so `seed(7)` for a `UInt` is
  an error that says to write `7u`, and `seed(7.0)` for an `Int` says to
  write `7`. These are checked when the program is checked, so `whisker test`
  finds them without `-fuzz`.

### Fuzz targets

A function named `fuzzXxx` is a target for `whisker test -fuzz`, which hands it
to Go's fuzzer.

- There must be at least one parameter, and each needs a type annotation of
  `Int`, `UInt`, `Float`, `String` or `Bool`: the types Go's fuzzer makes. Any
  other type, including `List`, is an error.
- `seed(values...)` as a statement of the body adds an entry to the corpus.
  The corpus is fixed before the fuzzer starts, so every value must be a
  literal: a number (with a leading `-` where it has one), a string, `true` or
  `false`. `seed(x)` and `seed(1 + 2)` are errors. Each value has exactly its
  parameter's type, as in a property.

## Error Model

A program meets two kinds of failure, and the language treats them differently.

An *error* is something the outside world does to a program: a missing file, text that is not a number, a server that does not answer. A correct program meets errors, so an error is a value the program can handle, and a function that can fail says so in its signature, with a `Result[T, E]` or an `Option[T]`. A *defect* is a mistake in the program itself: a function called in a way it said it would not accept, an operation that cannot be done, or an answer that breaks the function's own promise. A correct program does not make one, so nothing in the language handles it: the program stops with a report that says whose mistake it was. An error that nothing handled is reported as `error: ...`; a defect as `contract violated: ...` or by what it was.

There is no built-in type of error. An error is a value of a type the program, or a package, names. That is what lets the type of a failure say how a call can fail, and lets `match` check that every way is handled.

### Making errors

`Err(e)` makes an error from any value `e`, and `None` says that there is nothing to give. Both are plain values: building one fails nothing until it is handled or passed on. A function fails by giving one back as its last expression, or with `?` (see [Try](#try)).

A type of the program's own is the usual `e`: a type with a variant for each way the call can fail, each carrying what a handler needs to know. A message is a `String`.

What comes from outside the program is a `Result` or an `Option` as well: `parseInt` and `parseFloat` give an `Option`, and a Go function whose last result is an `error` gives a `Result[T, String]` that holds `err.Error()` (a function that returns only an `error` gives a `Result[Unit, String]`, and a method that returns only an `error` gives `Ok(receiver)` on success). A conversion of something known to be a number, `truncate(3.7)`, cannot fail and is not an `Option`.

### Declaring errors

A function says which failures it has in its result type. The checker holds a function that declares a result type to it: a `?` in a body whose function does not return a `Result` or an `Option` is a compile error, and so is a failure given where another error type is declared. A function with no result type, a lambda and the top level are not held to a declaration, but `?` works in them all. A failure an operation causes, such as a division by zero or an index out of range, is not an error: it is a defect.

### Handling errors

A `Result` or an `Option` is a value like any other and is handled by what handles any sum:

- `match` takes it apart, and has to cover every variant;
- `unwrapOr(x, fallback)` takes the value out of an `Option` or a `Result`, or gives `fallback`;
- `x?` passes the failure on, and `x ? f` turns it into the error of the function that passes it on (see [Try](#try)).

There is no test of whether a value is a failure apart from handling it where it is used.

Three tools look at failures, and they differ in how many results they look at:

- `?` looks at one result and stops at the first failure: the function gives that failure back and the rest does not run.
- A `match` of a tuple, `match (a, b) { ... }`, looks at a fixed number of results together, and has an arm for each combination of them.
- `partition` looks at a list of results of any length, and gives back every `Ok` value and every `Err` error, so no failure is lost:

```whisker
fn checkAge(n Int) Result[Int, String] {
  if n < 0 { Err("negative age") } else { Ok(n) }
}
(ages, problems) := partition(map([30, -1, 41, -5], checkAge))
print(ages)      // [30, 41]
print(problems)  // [negative age, negative age]
```

```whisker
fn divide(a Int, b Int) Result[Int, String] {
  if b == 0 { Err("division by zero") } else { Ok(a / b) }
}

print(unwrapOr(divide(10, 0), 0)) // 0
print(match divide(10, 0) { Ok(n) => toString(n), Err(why) => "no: " + why })
// no: division by zero
fn twice(a Int, b Int) Result[Int, String] {
  h := divide(a, b)?
  Ok(h * 2)
}
print(unwrapOr(twice(8, 2), 0)) // 8
print(unwrapOr(twice(8, 0), -1)) // -1
```

### Reporting errors

An error that nothing handles and that reaches the top of the program, through a `?` there, ends it, and is written to standard error prefixed with the position of the statement that was running, in the same `file:line:column` form the compiler's own errors use:

```text
probe.wsk:12:3: error: open /no/such/file.txt: no such file or directory
```

An `Err` of a `String` reports the text, an `Err` of a value of another type reports it as it is written, with its type's name and its fields, and a `None` reports that `?` met a `None` with no reason to give.

### Defects

A *defect* is a mistake in the program itself, which a correct program does not make. It is not a value: nothing handles it, and it ends the program with exit status 3 and a report. There is no form that catches a defect and carries on; the test runner and the playground are the places that stop at one without ending the process. The defects are:

- a broken `requires` or `ensures` (see [Contracts](#contracts)), reported as `contract violated: ...` with a report that says whose mistake it was;
- an operation that cannot be done: a division by zero, an integer overflow (a result that does not fit in an `Int`), an index out of range (or a key of the wrong kind), recursion that is too deep, a number that has no integer to give;
- a builtin used wrongly: `len(42)`, a `sort` of mixed kinds, `replace` with an empty `old`, a call into a Go package made with the wrong kind of value or a method it does not have;
- a name read before it is bound.

A failed `assert`, `assertEq` or `assertNot` is not a defect: it fails the test it is in, and ends a program with status 1.

What an error is and what a defect is decides how a condition is written: a condition that depends on outside input is checked and given back as an `Err`, and a contract guards what lies behind that check. See [Contracts or errors](#contracts-or-errors).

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
value except `false`, `()`, zero, `""`, an empty list or dict
(and the reverse).

## Program Structure

A Whisker program is a single `.wsk` file holding a sequence of top-level
statements: imports, type declarations, functions, bindings and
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
