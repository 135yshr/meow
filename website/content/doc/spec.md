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

The following 22 identifiers are reserved as keywords:

```ebnf
keyword = "nyan"   | "meow"  | "sniff"    | "scratch" | "paw"
        | "nya"    | "lick"  | "picky"    | "curl"    | "peek"
        | "hiss"   | "nab"   | "flaunt"   | "yarn"    | "hairball"
        | "kitty"  | "breed" | "collar"   | "pounce"  | "beg"
        | "vow"    | "prey" .
```

`flaunt` is reserved for a future export form and has no meaning yet; using it is a syntax error.

`pose` and `groom` once began interfaces and methods, which the language no longer has (see [No methods or interfaces](#no-methods-or-interfaces)). They stay reserved so that writing one says what to write instead.

`purr`, `bolt` and `slink` are reserved too, but only so that the parser can refuse them: the loop forms were removed, and writing one is a syntax error that names the functions to iterate with instead. They have no other meaning.

`bring` is reserved for the same reason. It was the return statement; a function gives the value of its last expression now (see [Returning a Value](#returning-a-value)), and writing `bring` is a compile error that says what to write instead.

`catnap` is reserved for the same reason. It was the nil literal; there is no nil now, and writing `catnap` is a syntax error that points at `missed` (a `hunt`, for a missing value) and `()` (the unit value).

`trill` is reserved for the same reason. It used to mark a function as pure; functions are pure by default now, so writing it is a syntax error that says to remove it and to mark side effects with `pounce` instead.

`beg`, `vow` and `prey` (contract clauses, see [Contracts](#contracts-beg-and-vow)) are reserved like every other keyword in Meow: Meow has no contextual keywords, so `nyan beg = 1` is a syntax error, as `nyan pounce = 1` is. A program that used one of these words as a name must rename it. (Whisker, which reserves few words, reads `requires`, `ensures` and `result` as contextual words, so `requires := 1` is still a binding there.)

### Type Keywords

The following 9 identifiers are reserved as type keywords:

```ebnf
type_keyword = "int" | "uint" | "float" | "string" | "bool" | "furball" | "litter" | "basket" | "unit" .
```

`uint` is the newest of them: a program that used it as a name (`nyan uint = 1`) must rename it.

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

### Unsigned Integer Literals

```ebnf
uint_lit = digit { digit } "u" .
```

An integer literal followed by `u` is a `uint`: `0u`, `1024u`, `18446744073709551615u`. The suffix is written the same in Whisker. A literal larger than `18446744073709551615` is a compile error (`18446744073709551616u overflows uint`). There is no negative literal: `-1u` is a compile error, since an unsigned integer has no negative; a number that can be negative is an `int`.

An `int` and a `uint` are different types and are never mixed (see [Binary Expressions](#binary-expressions)); `1024` is an `int` and `1024u` is a `uint`.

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
  |=|  >>   <<   ?    .    ..   =>

Delimiters:
  (    )    {    }    [    ]    ,    :    |
```

`|` is written after the value of a [record update](#record-update-expression),
`{ u | age: 21 }`. It is no longer part of a type: the old `T | furball` is a
compile error that points at `landing[T, E]` (see [Result Types](#result-types)).

`>>` and `<<` compose functions (see [Composition Expression](#composition-expression)).
Operators associate to the left. From loosest to tightest: `||`, `&&`,
`==` `!=`, `<` `>` `<=` `>=`, `>>` `<<`, `|=|`, `+` `-`, `*` `/` `%`, unary `!`
`-`, then calls, indexes, members and `?` (both of its forms, see [Try Expression](#try-expression)).

## Types

Meow uses a gradual type system. Values are dynamically typed at runtime (boxed as `Value`), but static type annotations enable compile-time checking and optimized code generation. They are optional on variables and `paw` parameters, and required on `meow` function signatures (see [Type Annotations](#type-annotations)).

### Primitive Types

| Type | Description | Examples |
|------|-------------|---------|
| `int` | 64-bit signed integer | `42`, `-7`, `0` |
| `uint` | 64-bit unsigned integer, 0 up to 18446744073709551615 | `0u`, `1024u` |
| `float` | 64-bit floating-point | `3.14`, `-0.5` |
| `string` | UTF-8 text | `"hello"`, `""` |
| `bool` | Boolean | `yarn` (true), `hairball` (false) |

### Special Types

| Type | Description |
|------|-------------|
| `unit` | The type of what has no value, with the one value `()`: an `sniff` with no `scratch`, a call of `nya` or `prowl`, a function with no declared result type. There is no `catnap`: it is reserved, and writing it is a compile error that points at `missed` (a `hunt`, for a missing value) and `()` |
| `mystery` | The type of a value that is not known until the program runs, such as what Go hands back for an `any` (`json.unmarshal(text, _)`). It is checked gradually: a `mystery` goes where any type is wanted, and any value goes where a `mystery` is. It takes no type arguments. It is not a reserved word: it is read as a type name only where a type is expected, so a variable may still be called `mystery`, and a type the program declares under that name wins (`meow name_of(v mystery) mystery { v["name"] }`) |

| `palate[T]` | A decoder: a value that reads a `mystery` as a `T`. It takes exactly one type argument; bare, `palate` reads a `mystery`. Like `mystery`, it is read as a type name only where a type is expected, and a type the program declares under that name wins (see [Decoders](#decoders)) |

### Composite Types

| Type | Description | Syntax |
|------|-------------|--------|
| `litter` | Ordered collection of values; `litter[T]` names the element type | `[1, 2, 3]` |
| `basket` | String-keyed dictionary — keys are string literals | `{"key": value}` |
| tuple | A fixed number of values of any types, two or more | `(1, "a")`, type `(int, string)` |
| `kitty` | User-defined struct | `kitty Name { field: type }` |
| sum `kitty` | One of several variants | `kitty Shape { Circle(r: float), Dot }` |
| `hunt[T]`, `landing[T, E]` | Predeclared sum kitties (see [Prelude](#prelude)) | `caught(1)`, `landed(1)`, `tumbled("no")` |
| generic `kitty` | A struct or sum with type parameters | `kitty Option[T] { Some(value: T), None }` |
| `breed` | Type alias (transparent) | `breed Nickname = string` |
| `collar` | Newtype (nominal wrapper) | `collar UserId = int` |

A `litter` written out with one kind of thing in it is a litter of that kind,
and one written with several is a litter of anything — `[1, 2, 3]` holds ints,
`[1, "a"]` holds whatever it holds. Nothing is refused for being mixed; what
changes is only how much is known about an element before the program runs.

### Tuples

```ebnf
TupleLit      = "(" Expr "," Expr { "," Expr } [ "," ] ")" .
TupleTypeExpr = "(" TypeExpr "," TypeExpr { "," TypeExpr } [ "," ] ")" .
```

A tuple holds two or more values, each of its own type: `(1, "a")` is an
`(int, string)`. `()` is `unit`, the tuple of nothing, and `(a)` is only `a` in
parentheses, so there is no tuple of one: `(int)` as a type is a compile error
(`Hiss! a tuple type has two or more types: unit is the type of no value, and (T) is only T, nya~`).
A tuple type is written wherever a type is: a parameter, a result, a type
argument, an element of a `litter`, a field of a `kitty`. A tuple cannot change.

A tuple is read only by taking it apart: with a [binding](#variable-declaration)
`nyan (a, b) = pair`, or with a pattern in `peek` (see [Tuple Patterns](#tuple-patterns)).
There is no `.0`. Two tuples are equal with `==` when their elements are, one by
one, and `nya` writes one with its elements as a `litter` writes its own:
`(1, a)`, with a string unquoted.

```meow
meow divmod(a int, b int) (int, int) { (a / b, a % b) }
nyan (q, r) = divmod(17, 5)
nya(q)                        # => 3
nya(divmod(17, 5) == (3, 2))  # => yarn
```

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
that gives a value must declare its result type. Grouped parameters satisfy the
requirement without repeating the type — in `meow add(a, b int)`, `a` takes the
type of the next parameter that has one.

```ebnf
TypeExpr     = type_keyword [ TypeArgs ] | identifier [ TypeArgs ] | FuncTypeExpr .
TypeArgs     = "[" TypeExpr { "," TypeExpr } "]" .
FuncTypeExpr = [ "pounce" ] "paw" "(" [ TypeExpr { "," TypeExpr } ] ")" [ ResultType ] .
ResultType   = TypeExpr .
```

A function type is written the way a lambda's head is: `paw`, the parameter
types in parentheses, and the return type. It can stand anywhere a type can —
a parameter, a return type, a binding, a kitty field, or a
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
`f string` or `f litter` for a parameter and then calling `f` is a compile
error. A kitty field of a function type is called with a dot, `h.run(x)`: it is a
field that holds a function.

#### Result Types

A function that can fail says so in its return type, with `landing[T, E]`: a `T` when it succeeds, an `E` when it does not. A function that may have nothing to give says `hunt[T]`: a `T`, or `missed`. Both are ordinary sum types (see [Prelude](#prelude)), so `landed(v)`, `tumbled(e)`, `caught(v)` and `missed` are plain constructors that `peek` takes apart, and nothing is lifted into one for you.

```meow
meow divide(a int, b int) landing[int, string] {
  sniff (b == 0) { tumbled("division by zero") } scratch { landed(a / b) }
}

nya(divide(10, 2)) # => landed(5)
nya(divide(10, 0)) # => tumbled(division by zero)
```

**There is no built-in error type.** `furball` is not a type, and neither is `T | furball`: writing either is a compile error that says what to write instead, one of

- a `kitty` of your own with a variant for each way the call can fail, `landing[T, ParseError]`;
- `string` for a message, `landing[T, string]`;
- `hunt[T]` when no reason is needed.

A function that gives no value on success is `landing[unit, E]`. `|` is no longer part of a type: it belongs to the [record update](#record-update-expression) only.

**The error type is the program's choice.** A type of its own is an ordinary `kitty`, so it can say as much as the program needs, and a `peek` over it has to cover every variant:

```meow
kitty ParseError {
  Empty
  BadDigit(c: string)
}

meow parse(s string) landing[int, ParseError] {
  sniff (s == "") { tumbled(Empty) } scratch {
    sniff (s == "x") { tumbled(BadDigit("x")) } scratch { landed(len(s)) }
  }
}

meow describe(r landing[int, ParseError]) string {
  peek(r) {
    landed(n) => "ok " + voice(n),
    tumbled(Empty) => "empty",
    tumbled(BadDigit(c)) => "bad digit " + c
  }
}
```

**What reads text and the outside world.** `chew_int` and `chew_float` give a `hunt`: text either spells a number or it does not, and there is no more to say about it. A Go function that returns an `error` gives a `landing[T, string]` that holds the text of the error, which is how a file that is not there or a request that got no answer comes back (see [Files, HTTP and JSON](#files-http-and-json)).

**The `?` forms.** `?` takes the value out of a success and ends the function on a failure (see [Try Expression](#try-expression)). What it may be applied to depends on what the enclosing function returns:

| The function returns | Form | A failure gives |
|----------------------|------|-----------------|
| `landing[T, E]` | `r?` for a `landing[U, E]` | `tumbled(e)`, the error as it is |
| `landing[T, E]` | `r ? f` for a `landing[U, F]` | `tumbled(f(e))` |
| `landing[T, E]` | `o ? f` for a `hunt[U]` | `tumbled(f())`, where `f` takes no arguments |
| `hunt[T]` | `o?` for a `hunt[U]` | `missed` |

Any other combination is a compile error that says what to write, for example `an Option has no error to pass on: write o ? f to give one` (spelled `a hunt` in Meow), or `? passes the tumbled of r on, but function f returns a hunt, which has no error to hold it`.

```meow
meow read(s string) landing[int, ParseError] {
  nyan n = chew_int(s) ? paw() { BadDigit(s) } # a hunt, given a reason
  landed(n)
}

meow wrapped(n int) landing[int, ParseError] {
  nyan h = half(n) ? BadDigit # a landing[int, string], its error made into a ParseError
  landed(h)
}
```

Where a type is written, a function type may say that a function can fail like any other: `paw(string) landing[int, string]` is a function that answers a `landing`. `lick(xs, parse)` with a function that answers a `landing` is a litter of them, one for each element, and each is handled where it is used.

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

## Decoders

A `palate[T]` is a value that says how to read a value of no known type, a
`mystery`, as a `T`. It is the way to take apart what Go hands back for an
`any`, such as the result of `json.unmarshal(text, _)`, and to be told where it
does not fit. Decoders are values: they are built with builtins, combined with
builtins, and applied with `taste`:

```text
taste(d, v) :: palate[T], mystery -> landing[T, string]
```

The builtins, and the semantics of each, are in
[the standard library](stdlib.md#decoders). The rules that make decoders part of
the language rather than a library are these:

- `taste_int`, `taste_float`, `taste_string` and `taste_bool` are **constants**:
  values of type `palate[int]` and so on, written as names and never called.
  Writing `taste_int()` is a compile error.
- Every decoder builtin is **pure**. `taste_map`, `taste_map2` to `taste_map8` and
  `taste_then` call the function they are given, and take its effect, as `lick`
  does: a pure function may not pass them a function that has effects.
- A decoder **fails with a string** that says where, written `at <place>: expected
  <type>, found <type>`. The place is `.name` for a field of a basket and `[i]`
  for an element of a litter, counted from 0, joined from the value decoded
  inwards, or `the top` for the value itself. The names of the types in a message
  are the dialect's own words. The first failure is the one reported: the
  leftmost for `taste_map2` and up, and the first key in sorted order for
  `taste_basket`.
- Reading a number: a `float` is an `int` when it holds a whole number that an
  `int` can, since JSON numbers arrive as floats. Anything else, including `NaN`,
  an infinity or a number too large, fails.
- A failure is a value (`tumbled`); handing a builtin the wrong kind of value, such
  as `taste(1, v)`, is a defect.
- Both execution backends, the compiled program and the playground's interpreter,
  run the same runtime functions and give the same results and messages.

## Expressions

### Literal Expressions

```ebnf
IntLit     = int_lit .
FloatLit   = float_lit .
StringLit  = string_lit .
BoolLit    = "yarn" | "hairball" .
UnitLit    = "(" ")" .
TupleLit   = "(" Expr "," Expr { "," Expr } [ "," ] ")" .   (* see Tuples *)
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

- `-` negates an `int` or `float`. It does not negate a `uint`, which has no negative.
- `!` negates a `bool`. There is no [truthiness](#truthiness): any other operand
  is an error.

### Binary Expressions

```ebnf
BinaryExpr = Expr op Expr .
```

Arithmetic operators (`+`, `-`, `*`, `/`, `%`) require operands of the same type. `+` also concatenates strings.

Comparison operators (`<`, `>`, `<=`, `>=`) work on `int`, `uint` and `float`.

A `uint` is not an `int` and is not a `float`, and the two are not mixed in an operation: `h % 1024` with a `uint` `h` is an error (`Cannot modulo uint and int`), and `h % 1024u` is what to write. A `uint` operation that leaves the range 0 up to 18446744073709551615 — `0u - 1u`, the largest `uint` plus `1u` — is a defect, as it is for an `int`: it ends the program with exit status 3 and `Hiss! Integer overflow`. Dividing a `uint` by `0u` is a defect as well. To move between the types, use `sheathe`, `unsheathe`, and `fluff` (see [Type Conversion](#type-conversion)).

Equality operators (`==`, `!=`) require operands of the same type — comparing
two different types, as in `1 == "one"`, is an error. One thing is excepted.

`()` is not a missing value and is not compared as one: it equals only `()`. A
value that came from Go or from JSON may be `()` where a program expected
something else, and is asked with `== ()`. A value that may be missing is an
`hunt`, and `snag(m, key)` and `head(xs)` give one.

```meow
nyan token = settle(env.hunt("API_TOKEN"), "none")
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
is 10000 calls, the default of the interpreter and the playground's alike, so
a deeply recursive program can succeed when compiled and fail there. The
interpreter counts the expressions being evaluated, one inside another, in the
same budget as the calls: a call is worth 32 and an expression one level
deeper is worth 1, and the limit is the limit of calls times 32. A recursion
whose call sits in a few levels of expression gets as many calls as the limit
says; one whose call sits under hundreds of levels reaches the same defect
sooner, instead of exhausting Go's stack.

Nesting depth: the parser refuses a program that nests expressions and blocks
more than 1000 levels deep, with the parse error
`Hiss! expression nested too deeply (more than 1000 levels), nya~` at the place
it passes, in a compiled program and in the playground alike. A chain of
operators, pipes, calls, members or subscripts counts a level for each link,
since `a + b + c` is a sum of a sum: a chain of 1000 terms is the longest. No program
written by a person comes near it.

A *self tail call* takes no depth at all. When a top-level function declares
a result type (other than `unit`) and the last expression of its body is a
call of that same function with every argument, as in
`count(n - 1, acc + 1)` below, there is nothing left for the function to do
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

The arguments are worked out before the next turn begins, so a body that
ends in `gcd(b, a % b)` swaps as a call would, and a lambda made on one turn
keeps the values it saw then. A tail call is the last expression of the body,
or of a branch of a `sniff` or an arm of a `peek` that ends the body, however
deeply these nest (see [Match Expression](#match-expression)). Only a call of
the function to itself counts: a call to another function, one inside a lambda
or a nested `meow`, and one written as a pipe (`x |=| f`) are ordinary calls.
A function that declares no result type, or `unit`, returns nothing, so a call
it ends in is an ordinary call.

### Lambda Expression

```ebnf
LambdaExpr = [ "pounce" ] "paw" "(" [ ParamList ] ")" "{" ( Expr | { Stmt } ) "}" .
```

Creates an anonymous function. The body is either a single expression, whose
value is the result, or a block of statements.

In a block body, a trailing expression statement is the result — matching the
way the single-expression form yields its value. A block that ends in anything
else evaluates to `()`. A block that ends in a `sniff` with a `scratch` gives the value of the branch taken (see [If Expression](#if-expression)).

```meow
nyan double = paw(x int) { x * 2 }

nyan size = paw(n) { sniff (n > 10) { "big" } scratch { "small" } }

nyan area = paw(w, h) {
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

The type of the expression is the type the two branches share; branches of different types are refused with `Branches of the sniff have inconsistent types`. A branch that gives a `landing` and one that gives a plain value are two types, so the branches disagree: write `landed(v)` in the second.

A `sniff` with no `scratch` has no value. Its type is `unit`, so its branch must give nothing too: `nyan x = sniff (c) { 1 }` is refused with `sniff without scratch has no value; add a scratch branch`. Written as a statement (where a statement is expected, with nothing to its left) it is the [Conditional Statement](#conditional-statement), and needs no `scratch`.

Give each branch its value as its last expression. A `?` is allowed there (see [Try Expression](#try-expression)): it passes its failure on as the value of the whole `sniff`, and the rest of that branch runs only when there is none. A `sniff` at the end of a function body is the value of the function when each branch ends in an expression.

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

Reaches a field on a `kitty` instance, or a member of an imported package or of a value held from Go. Reaching one is all this does; calling it is a `CallExpr` around it.

A member that is read rather than called is a value of its own. A field is what
it holds; a method of something from Go is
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
nya(cats[0].name)               # a field of a subscripted element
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
  with `parse` returning a `landing[int, string]` is an error, because `inc` would
  be handed a `landing`. Handle the failure in a function of your own. The one that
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

### Try Expression

```ebnf
TryExpr = PostfixExpr "?"
        | PostfixExpr "?" ( identifier { "." identifier } | LambdaExpr ) .
```

`x?` is the value `x` holds when `x` succeeds: the `v` of `landed(v)` or of `caught(v)`. When it fails, the enclosing function stops there and gives back the failure, so a function that calls one that can fail and wants to fail with it writes `?`. The rest of the block is what runs on success: `nyan h = half(n)?` followed by more statements is a `peek` on `half(n)` whose `landed(h)` arm is the rest.

`x ? f` is the infix form. `f` makes the error the function gives back from what `x` failed with: for a `landing`, `f(e)` of the `e` it holds; for a `hunt`, which holds none, `f()` with no arguments. `f` is a lambda, the name of a function (a dotted one such as `errors.wrap` too), or a constructor; a variant with no fields stands for itself, so `o ? Gone` is `o ? paw() { Gone }`.

Which form is meant is read from what follows the `?` on the same line: a name or a `paw` makes it infix, and anything else, a line end, an operator, a `)` or a `,`, leaves it postfix. Both are postfix operators, like a call, a subscript and a member, so they bind tighter than any binary operator and chain from the left: `a ? f ? g` is `(a ? f) ? g`, `parse(s) ? paw() { Bad(s) }` is one expression, and `half(n) ? Bad + 1` adds to the result of `half(n) ? Bad`. The operand `f` is only a name or a lambda; to apply a function and pass its result, put it in a lambda: `r ? paw(e) { wrap(e, 1) }`.

```meow
meow halve(a int, b int) landing[int, string] {
  divide(a, b)? / 2 # divide fails: halve fails with the same tumbled
}
```

Where the enclosing function cannot give a failure back, `?` is a compile error that says why: a function that declares no return type, or one whose declared type is not a `landing` or a `hunt`. A function that returns a `hunt` may apply `?` to a `hunt` and not to a `landing`, and a function that returns a `landing` may apply it to either, as the table under [Result Types](#result-types) says. With `r?` the error type of `r` has to be assignable to the error type of the function; when it is not, write `r ? f`. Inside a lambda it returns from the lambda, and a lambda declares no type, so the form is read when it runs. At the top level of a program, and in a `test_` or `example_` function, a failure that `?` meets ends the program with exit status 1 (the test fails), for a `missed` as for a `tumbled`, and the failure is reported as one nothing handled.

`?` may stand in a branch of a `sniff` or an arm of a `peek` that something follows, as a value or as a statement:

```meow
meow plus_one(n int) landing[int, string] {
  nyan k = sniff (n > 0) { half(n)? } scratch { 0 }
  landed(k + 1)
}
```

When `half(n)` fails, `plus_one` gives that `tumbled`; the branch that is not taken never runs `half`, which writing `half(n)?` on a line of its own first would not give. Every branch gives the value of its last expression, and a `sniff` with no `scratch` gives nothing, so the branches have to agree in their types as they do without a `?`; the failure the `?` passes on is not one of them. Nested `sniff` and `peek` work the same, from the inside out.

`?` may not stand where its operand may not run: on the right of `&&` or `||`, or in the guard of a `peek` arm, nor in a `beg` or `vow` clause, which states what is true and does not leave the function. The compiler refuses it; handle the result in a binding first.

### Match Expression

```ebnf
MatchExpr = "peek" "(" Expr ")" "{" { MatchArm } "}" .
MatchArm  = Pattern [ "sniff" Expr ] "=>" ( Expr | Block ) [ "," ] .
Pattern   = CtorPattern | TuplePattern | LitPattern | RangePattern | WildcardPattern .
TuplePattern    = "(" SubPattern "," SubPattern { "," SubPattern } [ "," ] ")" .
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
block arm is worth its last expression. A [record update](#record-update-expression) in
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
matches. A `uint` subject matches `uint` bounds only, compared exactly; an `int`
bound never matches it. `_` as a whole pattern is the wildcard and matches anything.

```meow
nyan label = peek(n) {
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

meow describe(found Option) string {
  peek(found) {
    Some(0) => "zero",
    Some(Some(x)) => "nested " + voice(x),
    Some(x) => "got " + voice(x),
    None => "nothing"
  }
}

nya(describe(Some(Some(7))))   # nested 7
```

A literal of another kind than the value it is compared with does not match: `Some(0)`
against `Some(Some(7))` falls through to the next arm, and is not an error.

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

#### Tuple Patterns

A pattern in parentheses with a comma takes a tuple apart, element by element.
Each element is any pattern: a name, `_`, a literal, a range, a constructor, a
list pattern or another tuple pattern. It is how two results are looked at together:

```meow
meow both(a landing[int, string], b landing[int, string]) string {
  peek((a, b)) {
    (landed(x), landed(y)) => "sum " + voice(x + y),
    (tumbled(e), landed(_)) => e,
    (landed(_), tumbled(e)) => e,
    (tumbled(e), tumbled(f)) => e + " and " + f
  }
}
```

A tuple pattern on a value known not to be a tuple, or a tuple of another size,
is a compile error: it can never match. A self tail call in the arm of a tuple
pattern is still a loop.

#### Guards

`sniff` after a pattern adds a guard: a `bool` condition tested once the pattern
has matched, with its bindings in scope. When the guard does not hold, matching
continues with the next arm.

```meow
nyan text = peek(reading) {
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
| a tuple | arms that between them cover every combination of its elements; each element is covered as it would be alone |
| anything else: an `int`, `float`, `string`, basket, kitty or collar, or a value whose type is not known | a `_` arm |

```meow
nyan _ = peek(found) { caught(x) => x }            # Hiss! peek does not cover missed
nyan _ = peek(found) { caught(x) sniff (x > 0) => x, missed => 0 }
                                        # Hiss! peek does not cover caught(_)
nyan _ = peek(n) { 0 => "zero", 1 => "one" }     # Hiss! peek does not cover every int; add a _ arm
nyan _ = peek(flag) { yarn => 1 }                # Hiss! peek does not cover hairball
nyan _ = peek(xs) { [] => 0, [x] => x }          # Hiss! peek does not cover [_, _, .._]; add an arm for it or a _ arm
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

A tuple is covered once every combination of its elements is, and the error
names the combination that is missing: leave the `(tumbled(_), tumbled(_))` arm
out of the `peek` above and it does not compile (`Hiss! peek does not cover (tumbled(_), tumbled(_)); add an arm for it or a _ arm, nya~`).
An arm of a tuple pattern that earlier arms already cover is `unreachable-arm` too.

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

A tuple can be taken apart where it is bound:

```ebnf
DestructStmt = "nyan" "(" BindingPattern "," BindingPattern { "," BindingPattern } ")" "=" Expr newline .
BindingPattern = identifier | "_" | "(" BindingPattern "," BindingPattern { "," BindingPattern } ")" .
```

```meow
nyan (oks, errs) = sift(results)
nyan (name, (x, _)) = ("a", (1, 2))
```

A binding has to match every value, so it takes only names, `_` and tuples of
them; a literal, a constructor or a list there is a compile error that says to
use `peek` (`Hiss! a binding takes only names, _ and tuples of them, because it has to match every value; to take any other shape apart, use peek, nya~`).
Each name is bound as a plain variable is, and cannot be bound twice in one scope.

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

Declares a named function. A function that declares no result type has the result type `unit` and returns `()`. A function that can fail returns a `landing[T, E]` or a `hunt[T]` (see [Result Types](#result-types)).

A block has a value: its last expression. A function that declares a result type returns the last expression of its body when that is an expression, however many statements come before it, and a function has no other way to give a value. The last statement may be a `sniff` with a `scratch`, or a `peek`, whose branches give the value; an early exit is written as `sniff (c) { a } scratch { rest }`. A body that ends in anything else (a `nyan`, a `meow`) has no value to return, and is refused with `does not return on all paths`. A function that declares no result type returns nothing, whatever its body ends with, and one declared `unit` has no value to give either.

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
nya(g())                        # a defect: lower takes 1 argument, got 0
```

A builtin *called* with the wrong number of arguments is refused where it is
written, rather than run. The count is part of what the name means, so it is
settled while the program is checked and the failure carries the position of
the call:

```meow
nya(lower())                    # => Hiss! lower requires 1 argument(s), got 0
nya("a-b" |=| replace)          # => Hiss! replace requires 3 argument(s), got 1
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
  nyan double = paw(a, b) { a + "/" + b }
  double("x", "y") # => x/y, and takes two arguments
}
```

This covers a builtin and a `kitty` or `collar` constructor as well as another
declaration. A name bound over one of those reaches the binding, and the
builtin or the constructor is out of reach for as long as the binding is in
scope:

```meow
nyan upper = paw(s) { "shadowed:" + s }
nya(upper("hi"))                # => shadowed:hi
nya("hi" |=| upper)             # => shadowed:hi

kitty Point { x: int }
nyan Point = paw(n) { "not the constructor" }
nya(Point(2))                   # => not the constructor
```

A parameter is a binding too, so it takes the name for
the body it names. Taking a builtin's name this way is legal and quiet, so
`meow lint` warns about it where the binding is written.

Only the cat words are beyond reach: `nya`, `lick`, `picky` and `curl`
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

A function is pure by default: it computes its result from its arguments and does nothing else. A pure function (or lambda) may only call other pure functions and builtins that have no side effects. A function that has side effects says so with `pounce`:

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

- the builtins `nya` (print), `scram` (exit), `prowl`, `seed`, and the assertions `judge`, `expect`, `refuse` and `betray`; every other builtin is pure, since a failure is a value;
- every member of a Go package imported with `nab go`;
- every member of Meow's own packages: `clock`, `random` and `env`, and the testing package;
- a call of a function or lambda whose type says it has effects.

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
# twice(paw(x int) { nya(x) x }, 1)
#   Hiss! expected paw(int) int but got pounce paw(int) (the function has side effects, ...)
```

Naming a function with effects is not calling it, so a pure function may take one as a value and hand it on; it may not call it.

The builtins that call the function they are given (`lick`, `picky`, `curl` and `knead`) take that function's effect. With a pure function the call is pure. With a function that has side effects the call has side effects itself, so it is allowed in an effect context and an error in a pure body: `function f is pure, so it cannot call lick with a function that has side effects`. `prowl` is for effects and takes either.

```meow
nyan names = ["tama", "mike"]
nya(lick(names, upper))                          # pure callback, pure call
prowl(names, paw(n) { nya(n) })                   # effect callback
nya(lick(names, paw(n) { nya(n) n }))      # allowed at the top level: lick has effects here
```

Calling a value whose type is not known (the gradual `any`) is not checked: nothing can be said about it, and refusing it would make every program that mixes typed and untyped code unwritable. It is the one place a pure function can reach an effect.

`meow verify -strict` closes that place, on the principle that what cannot be shown to hold is refused. There, calling a value whose type is not known, or a method of a Go value, counts as an effect: a pure function or a contract clause that does it is an error, and a lambda that does it is a lambda with effects. A value of no known type, or a builtin that has effects, may not be passed, bound, returned or stored (as a field, or an element of a `litter` or `basket` written out) where a pure function type is wanted, or a type that holds one (a `litter`, a `hunt`, a tuple, a `kitty` with a function field). So is a value whose type is only partly unknown (a `litter[mystery]`, a tuple with a `mystery` member) where the type wanted holds a pure function at that place. Give the value a type, for instance by reading it with `taste`, or, where a function type is wanted, declare it `pounce paw`.

A failure is a value, not an effect: a pure function may be declared to fail (`meow parse(s string) landing[int, string]`). Defects (division by zero, overflow, a broken contract) are not effects either.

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
  nyan helper = paw(x) { x + 1 }
  helper(n) # the local, and so allowed
}
```

#### Contracts (beg and vow)

A named function may state what it needs and what it promises, between its signature and its body:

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
  sniff (x < 0) { -x } scratch { x }
}
```

Every clause is checked each time the function runs, under `meow run`, `meow build` and `meow test` alike. The `beg` clauses are checked on the way in, in order, and the first that does not hold ends the call before the body runs; the `vow` clauses are checked, in order, on the value the function is about to return, whichever path it comes from. A recursive call is checked like any other call, so a function with a contract is not turned into a loop for its tail calls.

A clause that does not hold is a *defect*, not an error. A contract is the program's own promise about itself: a `beg` that does not hold means a function was called wrongly, a `vow` that does not hold means it answered wrongly, and a correct program never meets either. So nothing in the language handles one. Nothing catches it, and there is no form that turns it into a value. The program stops, writes a report to standard error and ends with exit status 3. (1 stays the status of an error nothing handled at the top of the program. 2 is never used: the Go runtime ends a program with 2 for a panic of its own, which a report could not be told from.) There is no transition period; a program that used to catch a violation now ends at it, and the report says where.

A contract violation is not a `tumbled`, so no `peek` or `settle` sees it either: a function that has a contract and also returns a `landing` still ends the program when the contract is broken.

The report has five fields:

| Field | Type | Meaning | Example |
|-------|------|---------|---------|
| `kind` | string | `"beg"` or `"vow"` | `beg` |
| `function` | string | the function whose contract it is | `clamp` |
| `clause` | string | the clause that did not hold, written back in one fixed spelling, with `prey` for the returned value | `lo <= hi` |
| `values` | basket | each name the clause mentions that has a value to show, and that value: the parameters, and for a `vow` also `prey` | `lo = 5`, `hi = 2` |
| `position` | string | who is answerable, as `file:line:column` | `main.nyan:20:7` |

The `values` are the names the clause mentions, not every argument the function was called with: the parameters it names, and `prey` for a `vow` when it names that. A `beg` that mentions only `lo` and `hi` reports those two and not `x`. A global the clause reads is not listed, since the function has no value of its own to show for it, and neither is a name that is no parameter. A `vow` that names `prey` and a global reports only `prey`:

```meow
nyan limit = 10
meow below(x int, y int) int
  vow prey < limit
{
  x
}
nya(betray(paw() { below(50, 7) }).values)    # => {prey: 50}
```

The position says whose mistake it is. A `beg` is the caller's to keep, so its position is the call that broke it, where the called function's name is written. A `vow` is the function's own promise, so its position is the function, where its `meow` begins. A `beg` is reported at the call for a call of a named function written with any number of arguments, none included, and for a call written as a pipe, `x |=| f(y)` or `x |=| f`, where the call is the name after the pipe. The calls that are not of that kind have no call to point at, and report the statement they were made from: a call through a function value (a function held in a variable, or passed to `lick`), and a partially applied function, which is completed by a call through a function value. `meow run`, `meow build` and the playground report the same position for each.

```text
main.nyan:20:7: Yowl! clamp's beg was ignored: lo <= hi, nya~
  lo = 5
  hi = 2
```

```text
math.nyan:3:1: Yowl! abs broke its vow: prey >= 0, nya~
  prey = -3
```

The wording points the same way: a `beg` was ignored (the caller's), a `vow` was broken (the function's). `Yowl!` is a different cry from `Hiss!`: a hiss is an error that nothing handled, and a yowl is a defect, which ends the program. The clause and the names are written in Meow's own words, `beg`, `vow` and `prey`, even though the checker and the compiler hold them under neutral names. A value is shown on one line. A string is quoted wherever it is, inside a litter, a basket or a kitty as well, and a newline, an escape or any other character that cannot be seen is written out (`\n`, `\x1b`), so nothing a value holds can break the report into lines of its own:

```text
main.nyan:8:5: Yowl! first_note's beg was ignored: len(tags) == 0, nya~
  tags = ["line one\nline two", "plain"]
```

A value longer than 80 characters is cut there, a string that was cut is closed with its quote, and `…` ends it. Only as much of a long value is written out as the line needs. The `values` field holds the whole value, as it is.

A clause that is itself an error (a function it called failed) is a defect: a contract clause is a condition, and an error is not one.

#### Contracts or errors

A contract states what is true of a correct program. What depends on the world outside it is not that, so it is not a contract: a number a user typed, the contents of a file, the answer of a server. A correct program meets all of those going wrong, and each one has to be a value the program can handle. Check it where it comes in, and give a `tumbled` when it is wrong, and let the contract guard what lies behind that check:

```meow
# The contract: a caller that gets this wrong has a bug.
meow clamp(x int, lo int, hi int) int
  beg lo <= hi
{
  sniff (x < lo) { lo }
  scratch sniff (x > hi) { hi }
  scratch { x }
}

# The door: the range comes from outside, so it is checked as an error.
meow clamp_input(x int, lo int, hi int) landing[int, string] {
  sniff (lo > hi) { tumbled("lo is above hi") } scratch {
    landed(clamp(x, lo, hi))
  }
}

nya(clamp_input(15, 0, 10)) # => landed(10)
nya(settle(clamp_input(1, 5, 2), -1)) # => -1
```

The rule of thumb is to ask where the value came from. A value the program computed itself, from values it has already checked, is the program's to get right: write a contract. A value that came in from a user, a file or the network is not the program's to get right: give a `tumbled`. A program is usually both, with the entrance doing the checking and the functions behind it keeping their promises:

```meow
# Inside: the program's own promises. A caller that breaks one has a bug.
meow percent(part int, whole int) int
  beg whole > 0
  beg part >= 0
  vow prey >= 0
{
  part * 100 / whole
}

# The entrance: both numbers arrive as text from outside, so every way they
# can be wrong is an error the caller can handle.
meow percent_of_text(part string, whole string) landing[int, string] {
  nyan p = chew_int(part) ? paw() { "part is not a number" }
  nyan w = chew_int(whole) ? paw() { "whole is not a number" }
  sniff (w <= 0) { tumbled("whole must be above zero") } scratch {
    sniff (p < 0) { tumbled("part must not be negative") } scratch {
      landed(percent(p, w))
    }
  }
}

nya(percent_of_text("3", "4")) # => landed(75)
nya(settle(percent_of_text("three", "4"), -1)) # => -1
nya(percent_of_text("3", "0")) # => tumbled(whole must be above zero)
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

- `meow test` tries the contract of each pure function in the source file under test (`foo.nyan` for `foo_test.nyan`) that has a `vow` and whose parameters are all annotated with a type that can be generated (`int`, `uint`, `float`, `bool`, `string`, `litter[T]` of those); a function with no parameters has nothing to generate and is not tried. It runs the function on 100 generated inputs (`-prop-count`, `-seed`), throwing away, without counting them, those that break the function's own `beg` (an input it refuses is no counter-example), and reports `PASS: contract of f (100 cases)` or `FAIL: contract of f` with the smallest input found and the seed. When 90% or more of the inputs tried fail a `beg`, the contract was not really tried, and the function is reported as `SKIP` instead.
- `meow verify` proves a contract for every input rather than the ones that were tried. See [Verify](#verify-meow-verify).

A `beg` or `vow` with no expression after it is a syntax error at the keyword, a contract on a `paw` lambda is a syntax error (a contract belongs to a name), and `prey` outside a `vow` clause is a syntax error. `meow fmt` writes each clause on its own line, indented two spaces, and the opening brace on a line of its own.

#### Verify (meow verify)

`meow verify <files...>` hands each pure function that has a contract to the [z3](https://github.com/Z3Prover/z3) solver (it must be on the `PATH`) and asks whether some input satisfies every `beg` and still breaks a `vow`. Integers are 64-bit vectors that wrap around on overflow, where the program stops with a defect, so a proof speaks of the inputs for which nothing overflows; no overflow side condition is generated yet. A `uint` is an unsigned 64-bit vector, compared, divided and taken the remainder of as one (`bvult`, `bvudiv`, `bvurem`), so it wraps at 0 and at 2^64 where an `int` wraps at the ends of its signed range. A division adds the question whether its divisor can be zero. A call of another pure function is not expanded: its `beg` is proved at the call and its `vow` is assumed of the value it returns, so each function is proved once, against its own contract. A function whose proof relies on the contract of a callee that is not itself proved (skipped, disproved, undecided, or part of a cycle of functions each relying on the other) is reported as `unknown`, not `proved`; so is a counterexample that depends on what a callee promises rather than on what it does, since the input found may make the callee do something it never does. A division in a clause is checked like one in the body, and a `peek` pattern with a number the matched type cannot hold is out of scope.

A tuple is its elements, one solver symbol each, so tuple values, tuple bindings (`nyan (a, b) = p`) and tuple patterns are translated, and a counterexample shows a tuple parameter whole: `p = (0, yarn)` is written `p = (0, true)`. A `litter` of integers, bools or litters of them is a list datatype, built from an empty list and a constructor that puts an element in front: a list pattern tests which built it and names what it takes off, a list literal is built from them, and two lists compare with `==` and `!=`. A counterexample shows a list as `xs = [3, 0]`. A `peek` that takes a list or a tuple apart covers every value, as the checker made sure, and needs no `_` arm. A function may call itself on the rest a list pattern took at least one element off one of its parameters (`[x, ..rest] => larger(x, max0(rest))`), passed in that parameter's place: the call is replaced by the function's own contract, as a call of another function is, which is a proof by induction on the length of the list. Any other recursion is out of scope, and so is a litter of tuples.

Each function is reported as:

| Report | Meaning | Exit status |
|--------|---------|-------------|
| `proved: f` | no input breaks the contract | 0 |
| `counterexample: f (x = -9223372036854775808)` | this input does | 1 |
| `unknown: f (reason)` | z3 did not decide in time (`-timeout`, default 10s per function) | 1 |
| `skipped: f (reason)` | outside what is translated: recursion other than on the rest of a list, a float, a string, a litter of tuples or a basket | 0, or 1 with `-strict` for a function with a contract |

A file with no function to verify says so and exits 0. Without `-strict` the functions to verify are the pure ones that have a contract; with it, every pure function is one. Without `z3` on the `PATH` the command says how to install it and exits 1.

`-strict` verifies every pure function, not only those with a contract. A function with no contract is proved for the divisions it makes and for the `requires` of the functions it calls, so a division by a value that may be zero is a counterexample. Nothing is shown about its result, since it has no `ensures`. A skipped function with a contract is a failure: its line is printed as before, the exit status is 1, and the command adds a note on stderr that it refused the skipped functions. A skipped function with no contract is only reported. Without `-strict` a skip changes nothing, so a file that cannot be translated still exits 0, and a function with no contract is not verified at all. Use it where a silent skip would let unchecked code through, such as a CI gate. It also checks purity strictly, as described under [Pure Functions and Effects](#pure-functions-and-effects-pounce): a pure function that calls a value of no known type is an error, and the file is not verified.

`meow guard -since <rev> [files]` compares the declarations of each file with the ones it had at a git revision, and reports each one that was loosened: a `beg` or `vow` clause removed or changed, a pure function made `pounce`, a function with a contract removed, or a `nab go` import added. It exits 1 when it reports anything. `meow check [-since <rev>] [-timeout <d>] [files]` runs `verify -strict` and, when `-since` is given, `guard` on the same files, and exits 1 if either refuses. It is the one command to put in CI or an agent hook. The [guardrails guide](guardrails.md) describes what a person reviews with them and what they do not catch yet.

### Returning a Value

A function has no return statement. It gives the value of the last expression of its body, and a lambda block, a `sniff` branch and a block `peek` arm are each worth their last expression the same way. A function with a result type (other than `unit`) returns that expression; a function with no result type, or `unit`, returns nothing.

An early exit is written by giving each path its value: `sniff (c) { a } scratch { rest }`, or a `peek`, or `?` (see [Try Expression](#try-expression)).

`bring` was the return statement and has been removed. The word stays reserved: writing it is a compile error from the parser that says what to write instead (`bring was removed: a function gives the value of the last expression of its body; ...`). `meow fmt` still reads old sources and rewrites the returns that can go without copying code: a `bring` that ends a body, one in each branch of a final `sniff`/`scratch` or `peek`, an early exit at any depth (it becomes a `scratch`), a `scratch sniff` chain, and a bare `bring` in a function that gives nothing. In a lambda it rewrites only a final `bring`, or branches whose values are all literals of one kind, because a lambda declares no type and its branches must agree. A `bring` whose removal would need the rest of a block copied into more than one branch, such as `sniff (a) { sniff (b) { bring 1 } } bring 2`, is left as written, and the compiler refuses it; rewrite those by hand.

A `landing` or a `hunt` is given like any other value: a function whose result is a `landing[T, E]` ends in `landed(v)` or `tumbled(e)`.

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
`"random"`, `"testing"`. There is no package for files, HTTP or JSON: those are
Go's, reached with `nab go` (see [Files, HTTP and JSON](#files-http-and-json)).
Writing `nab "file"`, `nab "http"` or `nab "json"` is a compile error that names
the Go package to import instead.

```meow
nab "clock"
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

nyan parsed = u.parse("https://example.com/a/b")?
nya(parsed.host)                       # => example.com
```

Go has a nil and Meow does not: what Go gives back as nothing (a function with no result, a nil pointer, interface, slice or map) arrives as the unit value `()`, and so does a JSON `null`. A `litter`, a `basket` or a Go value may be compared with `()` for that (`xs == ()`); that is the one comparison between different types that is allowed (see [Binary Expressions](#binary-expressions)). A value of any other type is never `()`, so asking is a compile error, and a result that is a `mystery` is asked `== ()` or settled first.

#### Types from Go

The compiler reads the types of the Go packages a program imports, and a call of a Go function or method is checked against them: the number of arguments, the type of each, and where `_` may stand. What the call answers takes the type Go gives it, so `strings.to_upper(5)` is a compile error (`Argument 1: expected string but got int`) rather than a defect when the program runs, and `strings.repeat("a")` is one too (`strings.repeat expects 2 arguments but got 1`). A Go type maps to a Meow type like this:

| Go | Whisker | meow |
|----|---------|------|
| `int`, `int8` … `int64`, `uint8`, `uint16`, `uint32` | `Int` | `int` |
| `uint`, `uint64`, `uintptr` | `UInt` | `uint` |
| `float32`, `float64` | `Float` | `float` |
| `string`, `[]byte` | `String` | `string` |
| `bool` | `Bool` | `bool` |
| `[]T`, `[N]T` (but not a byte slice) | `List[T]` | `litter[T]` |
| `map[string]T` | `Dict[T]` | `basket[T]` |
| `any`, `interface{}` | `Dynamic` | `mystery` |
| a trailing `error` | `Result[…, String]` | `landing[…, string]` |
| several results | a tuple | a tuple |
| a struct, a pointer to one, an interface with methods | the Go type, written `pkg.Type` | the Go type, written `pkg.Type` |

A pointer and a value of a type are the same type. A named type whose underlying type is one of the first rows is read as that: `time.Duration` is an `int`, `url.Values` a `basket[litter[string]]`, and `time.Time` a `string`. What the table does not cover — a generic function or type, a channel, a function value, a map keyed by anything but text — is a `mystery`, and is called as it always was, checked when the program runs.

- Several results from a Go function are a tuple, `(a, b)`, not a `litter`. A tuple goes where Go wants a slice, an array or an `any`, its elements converted to the element type.
- A Go array is a `litter`. Only a byte slice is a `string`.
- A parameter of Go's `uint`, `uint64` or `uintptr` takes a `uint` and nothing else: an `int` there is a compile error, so `strconv.format_uint(5, 10)` is written `strconv.format_uint(5u, 10)`. A parameter of `uint8` … `uint32` takes an `int`. A `float` parameter takes an `int` or a `float`, and not a `uint`: write `fluff(x)`.
- A `basket` goes where Go wants a struct, as it did, and `()` goes where Go has a nil (a pointer, an interface, a slice, a map). A value of a Go struct does not go where a `basket` is wanted: that is a compile error.
- A type of an imported package is written `pkg.Type`, anywhere a type may be written: `meow host_of(x u.URL) string { x.host }`, with `u` the name the package goes by (its `tag` when it has one). `url.URL` stands for `*url.URL` as well.
- A named type that is read as a number or text keeps its Go type through arithmetic, as it does in Go, so its methods are still there: `time.second * 90` is a `time.Duration`, and `(time.second * 90).string()` is `1m30s`. Meow has no untyped constants, so a plain number takes the place of Go's: `90 * time.second` and `time.second + n` are a `time.Duration` too, and so is `-time.second`. Two different named types do not meet, as in Go: `time.second + time.january` is a compile error (`Cannot add time.Duration and time.Month`). A comparison is a `bool`, as it was. A Go number is still a number where one is wanted, so `nyan n int = time.second / time.millisecond` is `1000`, and it prints as the number (`nya(time.second * 90)` shows `90000000000`). The same holds for a type read as a `uint`, a `float` or a `string`; a result that does not fit the type (an `os.FileMode` past 32 bits) is a defect, as an overflow is for an `int`.
- A Go type is converted to by writing it as a call, `time.Duration(5)`, as in Go, and the result has the type's methods: `time.Duration(90000000000).string()` is `1m30s`, `time.Month(3).string()` is `March`. The type is written as Go spells it, with its capital, so it reads the same in Meow and Whisker; the lowercase spelling every function has is a compile error that says to write `time.Duration(5)`. Only a type that is read as a number, text, a `litter` or a `basket` can be converted to, and the argument has to be what it is read as: `time.Duration(1.5)` and `time.Duration("x")` are compile errors, a `uint`-based type takes a `uint`, and another Go type with the same representation goes (`time.Month(time.second)`). A struct has nothing it is read as, so `url.URL(x)` is a compile error (`url.URL is a Go type, not a value, so it cannot be used as one`). A type narrower than an `int` is held to its range: `os.FileMode(-1)` is a defect, not a wrapped number. The playground converts to the types of the packages it has (`time.Duration`, `time.Month`, and so on).
- A member of a Go value is typed too. A field has the type Go gives it; a method is checked like a function, and a method that has no result of its own answers its receiver. A member that is read rather than called is a function of the method's signature (`nyan f = p.hostname` is a `paw() string`).
- A call that can fail answers a `landing`, and a method is no different: `p.unmarshal_binary(text)` as a statement of its own is a compile error (`this landing[url.URL, string] is never used`), as it is for any other value dropped. Take it apart with `?` or `peek`, or discard it on purpose with `nyan _ = …`.

If the types of a package cannot be read (no Go toolchain, a package that will not load), its calls are left to be answered when the program runs, and the error comes from `go build`.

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
Go's `String()` is written `.string()`. An initialism is written in lowercase
like the rest of the name: `time.rfc3339` is `time.RFC3339`, and
`json.html_escape` is `json.HTMLEscape`. The compiler reads the exported names
of the package when it builds and matches what is written against them without
regard to case, with the underscores left out; an exact spelling is preferred,
so a package with both `Foo` and `FOO` gives `Foo` for `foo`. A name that
matches several names differing only in case is a compile error listing them,
and one that matches none is a compile error naming the package. A name that
begins with a capital is Go's own spelling and is passed through as written
(`time.RFC3339`), which is also how to reach a name with an underscore of its
own, such as `os.O_RDONLY`. The playground has no Go to call, so it does not
read any package.

What comes back is read if Meow has a shape for it and held if not. A record
is a value of its Go type, which the program reads with a dot, under the names a
Meow program writes — `p.host`, and Go's own spelling `resp.StatusCode` for
`resp.status_code`. It is not indexed: `p["host"]` is a compile error that says
to write `p.host`, since the type is known and two ways of reading a field would
be one too many. (A value that is a `mystery` — what `json.unmarshal(text, _)` gives
back — is a `basket`, and is read by key as ever. `meow fmt` rewrites a Go struct's
index into a dot; see below.) A `time.Time` becomes
its text; a trailing `error` becomes the `tumbled` of a `landing[T, string]` that holds its text. A client, a connection, a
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

nyan p = u.parse("https://example.com/a/b?x=1")?
nya(p.host)                            # => example.com
nya(p.hostname())                      # => example.com

nyan d = time.ParseDuration("90m")?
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

- A Go `uint`, `uint64` or `uintptr` is a `uint`, whatever its value, so a whole
  number past what an `Int` can say — as `hash/fnv` and `strconv.ParseUint` give —
  is a number like any other (`18446744073709551615u`) and is calculated with
  (`fnv.new64a().sum64() % 1024u`). A smaller Go integer is read as an `Int`, and an `Int`
  given to a narrower unsigned parameter (`uint8` … `uint32`) is range-checked: one that does not fit is a defect.
  A `uint` and an `int` are kept apart even here, which is better than a number that has quietly turned negative.
  An untyped Go integer constant past the largest `Int` that still fits 64 unsigned bits, such as `math.MaxUint64`, is a `UInt` (`math.max_uint64 % 1024u`); one that fits neither is refused (`does not fit in an Int`).
- A record with no field to read and methods to call — a `decimal.Decimal`, a
  `netip.Addr` — is held, and shows as what it says of itself. Read, it would
  have been an empty basket, equal to every other.
- A record met a second time while it is being read is held rather than read
  again, and nothing is read more than 64 levels down. Go values point back at
  themselves — a node and its parent, a syntax tree — and reading them without
  an end would be the end of the program. What is held is still the Go value, so
  it can be called on and handed on.
- A pointer to a plain number or text (`*int`, `*uint`, `*float64`, `*string`,
  `*bool`, and a named kind such as `*time.Duration`) is a value of its own,
  not the number or text it points at. It is typed `*int`, `*uint`, `*float`,
  `*string` or `*bool`, is held as the pointer, and shows as `<*int>`
  (`nya`, `voice` and string interpolation alike). A nil one is `()`, so `p == ()`
  asks, as it does of any Go value. `p.deref()` reads what it points at now, every
  time it is called, as the type it points at (`int`, `uint`, `float`, `string` or
  `bool`); on a nil `p` it is a defect. `p + 1` and an `int`
  binding or parameter given `p` are compile errors that point at `.deref()`. Two
  pointers are compared only with `()`: `p == q` is a compile error that names
  `.deref()`, because the address of a pointer is not a value. A Go
  parameter of type `*T` takes a pointer, `()` (nil) or a value of `T`, for which a
  pointer is made; the Go type pointed at has to match, so a `*int` is not a
  `*int64` and `atomic.load_int64(p)` with `p` from `flag.int` is a compile error.
  A pointer type cannot be written (`meow f(p *int)` is a parse
  error): a function that is to take one takes a `mystery`, or `p.deref()`. A Go
  parameter of type `any` receives the pointer itself (`fmt.sprintf("%v", p)` prints
  an address); `json.marshal` writes what the pointer points at only because Go's
  `encoding/json` does so for a pointer.
  `flag.int` is used by keeping what it gave, calling `flag.parse()`, then
  `n.deref()`. A program that used the result of `flag.int(...)` as a number
  writes `.deref()` after it.

A method with nothing of its own to say gives back a fresh reading of what it
was called on, so the doing has somewhere to show; the checker knows it, and
types the call as the receiver's type. Go writes a great many such
methods — `Set`, `Add`, `Reset` — and what they do is to the thing they are
called on:

```meow
nab go "net/url" tag u

nyan q = u.ParseQuery("x=1&y=2")?
nya(q.set("z", "9"))                   # => {x: [1], y: [2], z: [9]}
nya(q)                                 # => {x: [1], y: [2]}
```

The change arrives as a new value beside the old one, which is how a language
whose values do not change says that something happened. A handle is not read,
so there is nothing to read again: the same handle comes back, and one call can
follow another.

A method with nothing to say is one with no answer, which is not the same as one
whose answer is nothing: a search that found nothing still answers `()`, and
a method that failed answers with a `tumbled` of the text of the error. A trailing
`error` is the failure rather than an answer, so a method returning only an `error`
gives the receiver when it does not fail.

A program written before the dot was the one way to read a field can be moved
by `meow fmt` (and `whisker fmt`), which writes `v["field"]` as `v.field` wherever
the checker knows `v` is a Go struct — the index is matched against the field
by the name the program reads it under, and the dot is spelled in the
dialect's own way (`raw_query` in meow, `rawQuery` in Whisker). A chain is
rewritten whole: `r["url"]["host"]` becomes `r.url.host`. A `basket`, a
`url.Values` and a `mystery` are indexed by key and are left as they are, as is
every index that is not a string literal. `fmt` needs the Go packages' types to
tell which is which, so a program with no `nab go` is never touched, and when
the packages cannot be read (no Go toolchain, a package that will not load) nothing is
rewritten. It reads them with the Go toolchain but never goes out to the network:
the Go commands it runs have `GOPROXY=off` and `GOTOOLCHAIN=local`, and `-mod=mod`
added to `GOFLAGS`, so a module that is not in the Go module cache is a package that
cannot be read (a build puts it there), and the toolchain's own messages are not
shown. Other type errors in the program do not stop it. Formatting the result
again changes nothing. `fmt -w` writes through a temporary file and a rename, so a
failed write leaves the original, keeps its permissions, follows a symbolic link to
the file it points to, and does not write a file whose formatted text is the same.

The version is the toolchain's choice unless the program makes it, which it
does with `@`:

```meow
nab go "github.com/aws/aws-sdk-go-v2/aws/arn@v1.32.0"
```

A function taking an empty interface — `fmt.Sprintf`, `json.Marshal` — gets the
plain Go value behind the Meow one: what was read out of Go arrives as the Go
value it was (a `*url.URL` as itself, so `json.Marshal` writes Go's field names
and `x509` is given a real key), and what a program wrote itself arrives as a
plain one, a litter or a tuple as a slice and a basket as a map. A tuple goes in
as a slice, and can be passed where Go wants a slice or an array, its elements
converted to the element type. A `string` goes where Go wants a `[]byte`, as its
bytes, and a `[]byte` from Go arrives as the `string` it spells.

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

Generics, channels, and functions taking functions are not reached this way.

The playground has no Go toolchain, so it reaches only the Go packages built
into it: `strings`, `strconv`, `math`, `unicode`, `unicode/utf8`, `regexp`,
`encoding/json` and `time`. They are called as above, through the same bridge
and under the same rules about effects. Any other `nab go`, a pinned one
(`@version`) included, and every `nab` of one of Meow's own packages, is
refused before the program runs, so that nothing it printed comes first; the
refusal lists the packages the playground has and the command that runs the
program with them all, `meow run file.nyan`.

#### Out-parameters: `_`

Some Go functions do not return what they find; they write it through a pointer
the caller made — `json.Unmarshal(data, &v)`. A program has no pointer to make,
so an argument written `_` stands for one: the bridge makes the target, hands
the function a pointer to it, and after the call gives the target's value back
as the result of the call.

```meow
nab go "encoding/json"

pounce meow name_of(text string) landing[string, string] {
  nyan cat = json.unmarshal(text, _)?
  landed(cat["name"])
}

nya(name_of("{\"name\": \"Tama\", \"age\": 3}"))   # => landed(Tama)
nya(name_of("{\"name\": "))                          # => tumbled(unexpected end of JSON input)
```

What gets made depends on the Go parameter `_` lands on:

- A pointer, `*T`: a `T` is made and a pointer to it passed. What comes back is
  that `T`, read the way any Go value is.
- `any`, `interface{}`: an `any` is made and a pointer to it passed, which is
  what `json.Unmarshal`, `gob` and the decoders like them want. What was
  written is read as Go's plain values are: a `map[string]any` is a `basket`, a
  `[]any` a `litter`, a `string` a `string`, a `bool` a `bool`, a `float64` a
  `float` and `nil` is `()`. A JSON number is always a `float`, as Go reads it.
- Anything else is a defect: `_ marks where a Go function writes its result, so
  the parameter has to be a pointer or any; this one is int`.

What the call answers is the out-value together with whatever the function
returns itself:

| The Go function returns | The call answers |
|-------------------------|------------------|
| nothing | the out-value |
| only an `error` | `landing[out, string]`: `landed` of the out-value, or `tumbled` of Go's error text |
| results `R...` | the tuple `(out, R...)` |
| results `R...` and an `error` | `landing[(out, R...), string]` |

With more than one `_` in a call, the out-values come back as a tuple in the
order they are written, ahead of the function's own results. The type of an
out-value is that of what the parameter points to (`*T` gives `T`), and a `mystery`
for an `any`. `_` is only an
argument of a Go call, a function of a package taken in with `nab go` or a member
of a Go value; anywhere else it is a compile error: `_ marks a Go out-parameter,
so it only goes in a call to a Go function`. A Go call is an effect, so it is
made in `pounce` code, as any other is.

A function field of a record or sum type the program declares is not a Go
function, so `_` is refused in a call of one as well, and the error names the
field and its record: `h.run(_)` where `run` is a field of `Handler` is a compile
error. The checker settles this from the receiver's type where it knows it; a
receiver whose type it does not know keeps the run-time check.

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
sum has it, and called when it holds a function; reading one that
some variant lacks is a compile error.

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

### No methods or interfaces

The language has no methods and no interfaces. Everything is a plain function:
a value's behaviour is a function that takes the value as its first argument.
Field access, `x.field`, stays, and so does calling a field that holds a
function, `h.run(x)`; a member of a value held from Go is Go's, and is called
with a dot as before.

Writing a method or an interface is a compile error that says what to write:

```text
methods are gone: write a function that takes the value as its first argument, e.g. meow area(s Shape) float, and call it as area(s) or s |=| area
interfaces are gone: use a sum type for a closed set of cases, or pass the function itself (a parameter of type paw(T) R)
```

`groom` (methods) and `pose` (interfaces) are reserved words that give those
messages; a call such as `c.show()` on a value of a type the program declares,
where `show` is not a field, gives the first. The forms to use instead:

```meow
kitty Cat { name: string, age: int }

# A function over the value, called plainly or with the pipe.
meow show(c Cat) string { c.name + " (age " + voice(c.age) + ")" }
nya(show(Cat("Nyantyu", 3)))
nya(Cat("Nyantyu", 3) |=| show)

# A sum kitty for a closed set of cases, taken apart with peek.
kitty Shape { Circle(r: float), Rect(w: float, h: float) }
meow area(s Shape) float {
  peek(s) { Circle(r) => 3.14 * r * r, Rect(w, h) => w * h }
}

# The function itself, when the cases are open.
meow describe(label paw(Cat) string, c Cat) string { label(c) }
nya(describe(show, Cat("Tama", 1)))
```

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
kitty hunt[T] {
  caught(value: T)
  missed
}

kitty landing[T, E] {
  landed(value: T)
  tumbled(error: E)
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

`landing[T, E]` is one ordinary sum, whatever `E` is, and there is no other result type. `?` works on it and on a `hunt` (see [Try Expression](#try-expression)).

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

**Names a program may declare.** The two types are held under internal names (`__Option` and `__Result`, with `__Some`, `__None`, `__Ok` and `__Err`) that a program cannot write: a name that starts with `__` is refused. They are shown as `hunt`, `caught`, `missed`, `landing`, `landed` and `tumbled` in Meow, and as `Option`, `Some`, `None`, `Result`, `Ok` and `Err` in Whisker. A program may therefore declare a type called `Option` or `Result`, or variants called `Some`, `None`, `Ok` and `Err`, without touching the built-in ones: its own `Option` and `hunt` are two different types, and `head` answers a `hunt` whatever the program declares.

#### Files, HTTP and JSON

Meow has no package of its own for files, HTTP or JSON: Go's are used, through
`nab go`, in `pounce` code. A Go function that can fail gives a
`landing[T, string]` holding the text of Go's error, and a `[]byte` is the
`string` it spells, so `os.read_file` gives the text of a file.

```meow
nab go "os"
nab go "net/http"

pounce meow first_line(path string) landing[string, string] {
  nyan text = os.read_file(path)?
  landed(settle(head(shred(text, "\n")), ""))
}

pounce meow status(url string) landing[int, string] {
  nyan resp = http.get(url)?
  nyan _ = resp.body.close()
  landed(resp.status_code)
}
```

`os.write_file(path, "text", 420)` writes a file (420 is the permission bits
`0644`), and `encoding/json` is reached the same way: `json.marshal` writes a
value as JSON text. Reading JSON text into a value takes a pointer to fill in,
which the bridge does not make, so `json.valid` is what can be asked of text.

### Expression Statement

```ebnf
ExprStmt = Expr newline .
```

Any expression can appear as a statement, but its value must not be left unused. In every block (a function body, a lambda body, the branches of a `sniff`, the arms of a `peek`, and the top level of a program) each expression statement except the block's last has to have type `unit`; the last one is the block's value (see [Function Declaration](#function-declaration)). An expression statement of any other type is a compile error that names the type and the two ways out:

```text
Hiss! this landing[int, string] is never used: use it, or write nyan _ = … to discard it, nya~
```

Use the value (bind it, pass it on with `?`, take it apart with `peek` or `settle`), or discard it on purpose with `nyan _ = …`. `_` binds nothing, so it may be written as often as is wanted in one scope, and it cannot be read. A statement `f(x)?` is judged by the type the `?` unwraps to.

The rule has these edges:

- A program has no value, so at the top level the last expression is not exempt: every top-level expression statement must be `unit`.
- A function that declares no result type, or declares `unit`, has no value either, so its last expression is checked like the others. A function that declares a result returns its last expression.
- An expression of unknown type (gradual typing) is not refused; only a known type other than `unit` is.
- Assertions (`judge`, `expect`, `refuse`), `seed` and `prowl` give `unit`, so they may stand as statements. `betray` answers with the report of a broken contract, which is a value: use it or discard it.

```meow
meow check(x int) landing[int, string] {
  sniff (x < 0) { tumbled("negative") } scratch {
    landed(x)
  }
}

pounce meow run_checks(x int) landing[int, string] {
  nyan v = check(x)? # a failure ends run_checks here
  nya("checked")
  landed(v)
}

nya(settle(run_checks(1), 0)) # prints checked, then 1
nya(settle(run_checks(-1), 0)) # => 0
```

## Built-in Functions

### I/O

| Function | Signature | Description |
|----------|-----------|-------------|
| `nya` | `nya(args...)` | Print values (space-separated) with trailing newline |
| `scram` | `scram([status])` | End the program with `status` (0–255, default 0); a status outside that range is a defect |

### Type Conversion

| Function | Signature | Description |
|----------|-----------|-------------|
| `chew_int` | `chew_int(s)` → hunt[int] | Read a string that holds a whole number: `settle(chew_int("42"), 0)`. Text that is not one gives `missed` |
| `chew_float` | `chew_float(s)` → hunt[float] | Read a string that is a plain decimal number (not `nan`, an infinity, hexadecimal or `1_0`) |
| `clip` | `clip(x)` → int | The integer part of a float, towards zero. A float with no integer to give (NaN, infinite, too large) is a defect |
| `fluff` | `fluff(v)` → float | Convert int, uint, float or string to float. A string must be a plain decimal number (not `nan`, an infinity, hexadecimal or `1_0`), and what it holds is a result |
| `sheathe` | `sheathe(n)` → hunt[uint] | An `int` as a `uint`: `caught(n)`, or `missed` when `n` is negative |
| `unsheathe` | `unsheathe(u)` → hunt[int] | A `uint` as an `int`: `caught(u)`, or `missed` when `u` is more than the largest `int`, 9223372036854775807 |
| `voice` | `voice(v)` → string | Convert any value to its string representation |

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
| `sift` | `sift(list)` → (litter, litter) | A litter of `landing`s split into the litter of every `landed` value and the litter of every `tumbled` error, each in the order it came; a defect for an element that is not a `landing` |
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

### Testing

| Function | Signature | Description |
|----------|-----------|-------------|
| `judge` | `judge(condition [, message])` → () | Assert that a condition (a `bool`) holds; a failed assertion fails the test, or ends a program with status 1 |
| `expect` | `expect(actual, expected [, message])` → () | Assert that two values are equal |
| `refuse` | `refuse(condition [, message])` → () | Assert that a condition is falsy |
| `betray` | `betray(fn)` → report | Assert that calling `fn()` breaks a contract; the report of the broken `beg` or `vow` is the value (see [Contracts](#contracts-beg-and-vow)) |
| `seed` | `seed(values...)` → () | Add one fixed input to a `fuzz_` or `prop_` function's examples; does nothing elsewhere |

A test function gives nothing back. A function of a test file whose name starts with `test_`, `prop_`, `fuzz_` or `catwalk_` fails through `judge`/`expect`/`refuse` or an error that `?` passes up, never through a value it returns, so writing a return type on it (`bool`, or even `unit`) is a compile error: `test function test_eq returns nothing: state what it checks with judge`. Without a return type, a last value that is not used is the usual "never used" error.

#### Property tests (`prop_`)

In a `*_test.nyan` file, a function named `prop_*` is a property: `meow test` runs it on generated inputs and reports the first input that makes it fail.

- Every parameter must have a type annotation, and there must be at least one parameter. A parameter's type must be one the test runner can generate: `int`, `uint`, `float`, `bool`, `string` or `litter`. A `litter[T]` is made of elements of type `T`, which may be any generable type, a `litter` included (`litter[string]`, `litter[litter[uint]]`), and a failing list is shrunk by shrinking its elements too; a `litter` with no type argument is a list of ints. A `litter` of any other element type (`basket`, a `kitty`, a tuple) cannot be generated and is refused. The generated ints include the smallest and the largest `int`, so a property that adds or multiplies them meets the overflow defect; the generated uints cover the whole range 0 to 2^64-1 and include `0u`, `1u`, the largest `int` and one past it (2^63), and the largest `uint` and one below it. A `fuzz_` function takes the same types except `litter`.
- The property passes for an input when its body returns without a failed `judge`/`expect`/`refuse` or an error that `?` passes up to it. A defect is a failure too.
- Each property is run on 100 inputs, or `-prop-count <n>` (n is 1 or more). Edge values (0, -1, 1, the smallest and largest int; the empty string; the empty list) come first, so a short run always meets them. A generated string or list has 0 to 20 elements.
- Inputs come from a seed. `-seed <n>` fixes it, so two runs with the same seed see the same inputs; without it a fresh seed is drawn, and a failure always prints the seed that reproduces it.
- A failing input is shrunk: each argument, on its own, is made smaller (integers toward 0, strings and lists shorter) while the property still fails the same way, for at most 1,000 attempts. The report shows the shrunk input, the original one and the seed.
- `seed(values...)` written as a statement directly in the body adds an example. Examples run first and are not counted in the 100.
- A seed takes one value for each parameter, of exactly that parameter's type: `int`, `uint` and `float` are never mixed, so `seed(7)` for a `uint` is an error that says to write `7u`, and `seed(7.0)` for an `int` says to write `7`. A seed may be any expression, but it is worked out before the generated inputs and before the body, so it may not use a parameter or a name the body binds at its top level; a top-level name of the file may be used. These are checked when the program is checked, so `meow test` finds them without `-fuzz`.

```meow
meow prop_order_is_symmetric(a int, b int) {
  seed(3, 4)
  judge((a < b) == (b > a))
}
```

#### Fuzz targets (`fuzz_`)

A function named `fuzz_*` is a target for `meow test -fuzz`, which hands it to Go's fuzzer.

- There must be at least one parameter, and every parameter needs a type annotation of `int`, `uint`, `float`, `string` or `bool`: the types Go's fuzzer makes. Any other type, including `litter`, is an error.
- `seed(values...)` written as a statement directly in the body adds an entry to the corpus. Because the corpus is fixed before the fuzzer starts, every value must be a literal: a number (with a leading `-` where it has one), a string, `yarn` or `hairball`. `seed(x)` and `seed(1 + 2)` are errors. Each value has exactly its parameter's type, as in a property.

```meow
meow fuzz_double(x int) {
  seed(0)
  seed(-7)
  judge(x + x == 2 * x)
}
```

## Error Model

A program meets two kinds of failure, and the language treats them differently.

An *error* is something the outside world does to a program: a missing file, text that is not a number, a server that does not answer. A correct program meets errors, so an error is a value the program can handle, and a function that can fail says so in its signature, with a `landing[T, E]` or a `hunt[T]`. A *defect* is a mistake in the program itself: a function called in a way it said it would not accept, an operation that cannot be done, or an answer that breaks the function's own promise. A correct program does not make one, so nothing in the language handles it: the program stops with a report that says whose mistake it was. `Hiss!` opens the report of an error that nothing handled, and `Yowl!` opens the report of a contract defect, which ends the program.

There is no built-in type of error. An error is a value of a type the program, or a module, names. That is what lets the type of a failure say how a call can fail, and lets `peek` check that every way is handled.

### Making errors

`tumbled(e)` makes an error from any value `e`, and `missed` says that there is nothing to give. Both are plain values: building one fails nothing until it is handled or passed on. A function fails by giving one back as its last expression, or with `?` (see [Try Expression](#try-expression)).

A type of the program's own is the usual `e`: a `kitty` with a variant for each way the call can fail, each carrying what a handler needs to know. A message is a `string`.

What comes from outside the program is a `landing` or a `hunt` as well: `chew_int` and `chew_float` give a `hunt`, and a Go function whose last result is an `error` gives a `landing[T, string]` that holds `err.Error()` (a function that returns only an `error` gives a `landing[unit, string]`, and a method that returns only an `error` gives the receiver on success). A conversion of something known to be a number, `clip(3.7)`, cannot fail and is not a `hunt`.

### Declaring errors

A function says which failures it has in its return type. The checker holds a function that declares a return type to it: a `?` in a body whose function does not return a `landing` or a `hunt` is a compile error, and so is a failure given where another error type is declared. A function with no return type, a lambda and the top level are not held to a declaration, but `?` works in them all. A failure an operation causes, such as a division by zero or an index out of range, is not an error: it is a defect.

### Handling errors

A `landing` or a `hunt` is a value like any other and is handled by what handles any sum:

- `peek` takes it apart, and has to cover every variant;
- `settle(x, fallback)` takes the value out of a `hunt` or a `landing`, or gives `fallback`;
- `x?` passes the failure on, and `x ? f` turns it into the error of the function that passes it on (see [Try Expression](#try-expression)).

There is no test of whether a value is a failure apart from handling it where it is used.

Three tools look at failures, and they differ in how many results they look at:

- `?` looks at one result and stops at the first failure: the function gives that failure back and the rest does not run.
- A `peek` of a tuple, `peek((a, b)) { ... }`, looks at a fixed number of results together, and has an arm for each combination of them.
- `sift` looks at a litter of results of any length, and gives back every `landed` value and every `tumbled` error, so no failure is lost:

```meow
meow check_age(n int) landing[int, string] {
  sniff (n < 0) { tumbled("negative age") } scratch { landed(n) }
}
nyan (ages, problems) = sift(lick([30, -1, 41, -5], check_age))
nya(ages)      # => [30, 41]
nya(problems)  # => [negative age, negative age]
```

```meow
meow divide(a int, b int) landing[int, string] {
  sniff (b == 0) { tumbled("division by zero") } scratch { landed(a / b) }
}

nya(settle(divide(10, 0), 0)) # => 0
nya(peek(divide(10, 0)) { landed(n) => voice(n), tumbled(why) => "no: " + why })
# => no: division by zero
meow twice(a int, b int) landing[int, string] {
  nyan h = divide(a, b)?
  landed(h * 2)
}
nya(settle(twice(8, 2), 0)) # => 8
nya(settle(twice(8, 0), -1)) # => -1
```

### Reporting errors

An error that nothing handles and that reaches the top of the program, through a `?` there, ends it, and is written to standard error prefixed with the position of the statement that was running, in the same `file:line:column` form the compiler's own errors use:

```text
probe.nyan:12:3: Hiss! open /no/such/file.txt: no such file or directory
```

A `tumbled` of a `string` reports the text, a `tumbled` of a value of another type reports it as it is written, with its type's name and its fields, and a `missed` reports that `?` met a `missed` with no reason to give.

### Defects

A *defect* is a mistake in the program itself, which a correct program does not make. It is not a value: nothing handles it, and it ends the program with exit status 3 and a report. There is no form that catches a defect and carries on; the test runner and the playground are the places that stop at one without ending the process. The defects are:

- a broken `beg` or `vow` (see [Contracts](#contracts-beg-and-vow)), reported with `Yowl!` and a report that says whose mistake it was;
- an operation that cannot be done: a division by zero, an integer overflow (a result that does not fit in an `int`), an index out of range (or a key of the wrong kind), recursion that is too deep, a number that has no integer to give;
- a builtin used wrongly: `len(42)`, a `sort` of mixed kinds, `replace` with an empty `old`, a call into a Go package made with the wrong kind of value or a method it does not have;
- a name read before it is bound.

A failed `judge`, `expect` or `refuse` is not a defect: it fails the test it is in, and ends a program with status 1.

What an error is and what a defect is decides how a condition is written: a condition that depends on outside input is checked and given back as a `tumbled`, and a contract guards what lies behind that check. See [Contracts or errors](#contracts-or-errors).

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
import meow_clock "github.com/135yshr/meow/runtime/clock"  // from nab "clock"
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
`()`, zero, the empty string, an empty litter or basket, and
`refuse` passes for exactly those.
