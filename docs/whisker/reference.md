# Whisker Language Reference

A quick reference of Whisker's words, operators, types and syntax. The
specification is [spec.md](spec.md); the builtins, the tests and the Go
packages are in [stdlib.md](stdlib.md).

## Reserved Words

These eleven words cannot be used as names.

| Word | Meaning | Example |
|------|---------|---------|
| `let` | Reserved, but binds nothing: write `x := 42` | `x := 42` |
| `fn` | Function, method or lambda | `fn add(a int, b int) int { a + b }` |
| `return` | Return a value | `return x + 1` |
| `if` | Conditional branch | `if x > 0 { ... }` |
| `else` | Else branch | `} else { ... }` |
| `match` | Branch on a value (pattern match) | `match v { 0 => "zero", _ => "other" }` |
| `type` | Declare a type | `type Point struct { x int, y int }` |
| `import` | Import a Go package | `import go "net/http"` |

`for`, `break` and `continue` are reserved too, but only so that the compiler can refuse them: a loop is a compile error that names `map`, `filter`, `fold`, `each` and recursion instead.

## Contextual Keywords

Ordinary names everywhere except where this table says.

| Word | Meaning there | Example |
|------|---------------|---------|
| `struct` | After `type Name`: a struct or sum type | `type User struct { name string }` |
| `interface` | After `type Name`: an interface | `type Showable interface { show() string }` |
| `effect` | Before `fn`: a function that has side effects | `effect fn show(x int) { print(x) }` |
| `catch` | After an operand: catch its failure | `parse(s) catch 0`, `parse(s) catch err { 0 }` |
| `go` | After `import`: a Go package | `import go "strings"` |
| `comparable`, `ordered` | After a type parameter's name: its constraint | `fn max_of[T ordered](a T, b T) T { ... }` |

## Predeclared Names

Bound before the program starts, and bindable again.

| Name | Meaning |
|------|---------|
| `true`, `false` | Booleans |
| `()` | The unit value: no value to give |
| `print`, `err`, `map`, `filter`, `fold`, ... | [Built-in functions](stdlib.md) |
| `int`, `float`, `string`, `list`, ... | [Types](#types) |
| `Option`, `Result` and their variants `Some`, `None`, `Ok`, `Err` | The [prelude](#prelude) types, declared for every program |

## Types

| Type | Meaning | Example |
|------|---------|---------|
| `int` | 64-bit signed integer, the only integer type | `x int := 42` |
| `float` | 64-bit floating point, the only floating-point type | `pi float := 3.14` |
| `string` | UTF-8 string | `name string := "Hoge"` |
| `bool` | Boolean | `ok bool := true` |
| `unit` | What has no value: the type of `print(...)`, of an `if` with no `else`, and of a function declared `unit` | `effect fn log(s string) unit { print(s) }` |
| `error` | Error value; after a `\|` in a signature, "may fail" | `fn(err error) { ... }`, `fn f() int \| error` |
| `list`, `list[T]` | List of values, optionally of one type | `nums list[int] := [1, 2, 3]` |
| `dict`, `dict[V]` | Map from string keys to values | `ages dict[int] := {"hoge": 3}` |
| `Name[T, ...]` | A generic type with its type arguments | `o Option[int] := Some(1)` |
| `Option[T]` | A value that may be missing: `Some(value)` or `None`; predeclared | `o Option[int] := head(xs)` |
| `Result[T, E]` | `Ok(value)` or `Err(error)`; predeclared. `Result[T, error]` is `T \| error` | `r Result[int, string] := Ok(1)` |
| `fn(T, ...) R` | Function | `f fn(int) int := fn(x) { x * 2 }` |

Annotations are optional on bindings and lambda parameters. A named function's
parameters need a type, and so does its result when it returns a value.
`fn add(a, b int)` gives both parameters `int`. A function with a result type
whose body is one expression returns it without `return`.

A function that can fail says so with `| error` after its result type. The
right of `|` is `error` and nothing else: the kind of a failure is not part of
the type (`int | ParseError` is a compile error that points at `int | error`).
`error` written alone is a function that returns no value and may fail:

```whisker
fn divide(a int, b int) int | error {
  if b == 0 { return err("division by zero") }
  return a / b
}

fn validate(x int) error {
  if x < 0 { return err("negative") }
}
```

A call of a function that may fail is a value that holds either its result or
the failure. Handle it where it is used: `divide(10, 2)?` passes a failure on to
the caller, and `divide(10, 0) catch 0` turns it into a value. A function with a
result type that makes an error with `err`, or passes one on with `?`, must
itself be declared `| error`. See the [spec](spec.md#result-types).

`Result[T, error]` is the same type as `T | error`, and can stand where `| error` cannot (a parameter, a binding, a field). `return Ok(v)` returns `v` and `return Err(e)` fails with `e`, and `match` takes a result apart with `Ok(v)` and `Err(e)`:

```whisker
fn show(r Result[int, error]) string {
  match r {
    Ok(v) => string(v),
    Err(e) => "failed",
  }
}
```

### Integers

```whisker
x := 9223372036854775807
print(x - 1)            // 9223372036854775806
print(x + 1)            // ends here: Integer overflow, status 3
```

An integer is 64 bits and does not wrap around: a result that does not fit in
an `int` is a defect, like division by zero, and ends the program with status
3. A literal that does not fit an `int` is a compile error. There are no
`int8`, `uint8`, `byte`, `rune`, `float32` or the like: writing one says to
write `int` (or `float`).

### Conversions

A conversion is the target type's name, called with the value:

```whisker
print(string(42) + "!")   // 42!
print(int("42")? + 1)     // 43
print(float(2))           // 2
print(int(3.9))           // 3
print(int("cat") catch 0) // 0 — text that is not a number is an error to handle
```

## Operators

| Operator | Meaning |
|----------|---------|
| `+` `-` `*` `/` `%` | Arithmetic (`+` also joins strings) |
| `==` `!=` `<` `>` `<=` `>=` | Comparison |
| `&&` `\|\|` `!` | Logic |
| `\|>` | Pipe: `x \|> f(y)` is `f(x, y)` |
| `>>` `<<` | Compose functions: `f >> g` is `fn(x) { g(f(x)) }`, `f << g` is `fn(x) { f(g(x)) }` |
| `{ v \| f: x }` | Record update: a copy of the struct `v` with field `f` replaced: `{ u \| age: 21 }` |
| `..` | Inclusive range in patterns |
| `=>` | Match arm |
| `.` | Member access |
| `?` | Pass a failure on to the caller (postfix): `divide(a, b)?` |
| `\|` | Separates a result type from `error`, which says it may fail: `int \| error` |

Precedence, loosest first: `||`, `&&`, `==` `!=`, `<` `>` `<=` `>=`,
`>>` `<<`, `|>`, `+` `-`, `*` `/` `%`, unary `!` `-`, then calls, indexes, members and `?`.

A record update in a `match` arm is written in parentheses, `=> ({ u | age: 2 })`,
since a `{` after `=>` opens a block.

## Comments

```whisker
// A line comment
/* A block comment,
   which may span lines */
```

## Syntax Examples

### Bindings

```whisker
x := 42
name string := "Hoge"
```

A binding cannot be rebound; `:=` in an inner scope makes a new one. `let` is
reserved, but it no longer binds anything.

### Functions and Lambdas

```whisker
fn greet(name string) string {
  return "Hello, " + name + "!"
}
fn square(x int) int { x * x }            // one expression: return may be left out

double := fn(x) { x * 2 }
add := fn(a int, b int) { a + b }
add5 := add(5)                         // partial application
print(add5(3), double(4))                 // 8 8
```

### Conditionals

```whisker
n := 9
if n % 15 == 0 {
  print("FizzBuzz")
} else if n % 3 == 0 {
  print("Fizz")           // printed: 9 is a multiple of 3
} else {
  print(n)
}
```

`if` is also an expression: it is the value of the branch it takes, and a block is worth its last expression. Both branches are needed when a value is wanted; an `if` with no `else` has no value (its type is `unit`).

```whisker
size := if n > 10 { "big" } else { "small" }

fn classify(n int) string {
  if n % 15 == 0 { "FizzBuzz" }
  else if n % 3 == 0 { "Fizz" }
  else { string(n) }
}
```

A function that declares a result type returns the last expression of its body, so `return` may be left out; a path that ends in `return` still returns.

```whisker
effect fn shout(name string) string {
  print("shouting at", name)
  upper(name) + "!"
}
```

### Iteration

Whisker has no loops. `each` calls a function on each element of a list, and `range` makes the list of integers from a start up to, but not including, an end:

```whisker
each(range(0, 5), fn(i) { print(i) })     // 0, 1, 2, 3, 4
each(range(1, 6), fn(i) { print(i) })     // 1 to 5
each(["a", "b"], fn(w) { print(w) })      // each element
ws := ["a", "b"]
each(range(0, len(ws)), fn(i) { print(i, ws[i]) })   // index and element
d := {"a": 1}
each(keys(d), fn(k) { print(k, d[k]) })   // key and value
```

Repeating while a condition holds is a function that calls itself:

```whisker
effect fn countdown(n int) {
  if n > 0 {
    print(n)
    countdown(n - 1)
  }
}

countdown(3)   // 3, 2, 1
```

### Pattern Matching

```whisker
size := fn(n) {
  match n {
    0 => "zero",
    1..9 => "small",
    _ if n < 0 => "negative",
    _ => "large"
  }
}
print(size(5), size(-3), size(42))   // small negative large
```

Every `match` must cover what it is given, or it does not compile: a sum type
needs an arm for every variant, a `bool` needs `true` and `false`, and anything
else (an `int`, a `string`, a list, a value of no known type) needs a `_` arm.
A guarded arm covers nothing for certain. `whisker lint` reports an arm written
after the arms that already cover everything (`unreachable-arm`).

An arm's body is an expression, or a block worth its last expression. A `{`
after `=>` opens a block, unless it starts a dict literal (`{}` or
`{ "key": ... }`):

```whisker
v := match found {
  Some(x) => {
    y := x + 1
    y * 2
  },
  None => 0
}
```

A `match` that ends a function is in tail position: a call an arm ends in to
the function itself is a loop, however many turns it takes.

A condition is a `bool`: there is no truthiness, so `if n { ... }` for an `int`
is an error, and the same goes for a guard and the operands of `!`, `&&` and
`||`. Write the comparison (`n != 0`).

### Error Handling

A call of a function that may fail is a value that holds its result or the
failure, and nothing happens until it is handled. `x?` passes the failure on:
the enclosing function returns it to its caller, and at the top of a program it
ends the program with exit status 1. `x catch fallback` is `x`, or `fallback`
when `x` fails. A function after `catch` is a value and is not called.
`x catch err { ... }` runs the block with the error in `err`, and the block's
value is the result. `catch` takes everything on its left.

```whisker
fn divide(a int, b int) int | error {
  if b == 0 {
    return err("division by zero")
  }
  return a / b
}

fn twice(a int, b int) int | error {
  return divide(a, b)? * 2
}

safe := divide(10, 0) catch 0                    // 0
handled := divide(10, 0) catch err { 42 }        // 42
piped := (divide(10, 0) catch 0) |> string()     // 0
print(twice(8, 2) catch -1)                      // 8
print(twice(8, 0) catch -1)                      // -1
```

A mistake in the program itself is not an error: a division by zero, an index
out of range, a builtin used wrongly. It is a defect, which `catch` does not
take; the program ends with exit status 3 (see the [spec](spec.md#defects)).

`err` takes a value of a type you defined as well as a message. An error that
carries one is taken apart by kind with `match`; a message-only error, and any
error the runtime makes, falls to `_`:

```whisker
type ParseError struct {
  Empty
  BadDigit(ch string)
}

fn parse(s string) int | error {
  if s == "" { return err(Empty) }
  if s == "x" { return err(BadDigit(s)) }
  return len(s)
}

kind := parse("x") catch err {
  match err {
    BadDigit(c) => 1,
    Empty => 2,
    _ => 3
  }
}
print(kind)   // 1
```

### Lists and the Pipe

```whisker
nums := [1, 2, 3, 4]
total := nums
  |> filter(fn(x) { x % 2 == 0 })
  |> map(fn(x) { x * x })
  |> fold(0, fn(acc, x) { acc + x })
print(total)   // 20
```

### Composition and Record Update

```whisker
incThenDouble := inc >> double      // fn(x) { double(inc(x)) }
doubleThenInc := inc << double      // fn(x) { inc(double(x)) }

u2 := { u | age: 21 }               // a copy of u with age replaced; u is unchanged
u3 := { u | age: u.age + 1, name: "mike" }
```

### Types

```whisker
type Nickname = string            // alias: the same type as string
type UserId int                   // new type: distinct from int
id := UserId(42)
print(id.value)                   // 42

type Point struct {
  x int
  y int
}
p := Point(3, 4)
print(p.x)                        // 3

type Shape struct {               // a sum type: one of the variants
  Circle(radius float)
  Rect(w float, h float)
  Dot
}

type Showable interface {
  show() string
}
```

### Generics

```whisker
fn id[T](x T) T { x }                           // T is inferred at each call
fn max_of[T ordered](a T, b T) T { if a > b { a } else { b } }
fn same[T comparable](a T, b T) bool { a == b }

type Option[T] struct {                         // a generic sum type
  Some(value T)
  None
}
type Pair[A, B] struct { first A, second B }
type Pred[T] = fn(T) bool                       // a generic alias

fn map_option[A, B](o Option[A], f fn(A) B) Option[B] {
  match o {
    Some(x) => Some(f(x)),
    None => None,
  }
}

print(map_option(Some(1), fn(x) { x + 1 }))     // Some(2)
```

Type arguments are always inferred (`f[int](x)` is not syntax). A type parameter
has no operators unless it is `comparable` (`==`, `!=`) or `ordered` (also `<`,
`>`, `<=`, `>=`; `int` and `float`). A method of a generic type names the
parameters in its receiver, `fn (o Option[T]) or(d T) T`, and cannot declare any
of its own. See the [spec](spec.md#generics).

### Prelude

`Option[T]` and `Result[T, E]` are declared for every program, as if it began
with these two types. A program that declares a type of the same name (or a
variant of one of the names `Some` `None` `Ok` `Err`) uses its own instead.

```whisker
type Option[T] struct { Some(value T), None }
type Result[T, E] struct { Ok(value T), Err(error E) }

print(head([4, 5]))                       // Some(4)
print(unwrap_or(find([1, 3], fn(x) { x % 2 == 0 }), 0))   // 0
```

`head(list)` and `find(list, fn)` give an `Option`, and `unwrap_or(opt, default)`
takes the value out of one. With an error type other than `error`, `Result` is
an ordinary sum that `match` takes apart; `?` does not apply to it. See the
[spec](spec.md#prelude).

### Methods

```whisker
type User struct { name string, age int }

fn (u User) show() string { u.name + " (age " + string(u.age) + ")" }

print(User("Hoge", 3).show())
```

### Imports

```whisker
import go "strings"               // a Go package
import go "net/http"              // reached as http
import go yml "gopkg.in/yaml.v3"  // renamed
```

### Contracts

A named function or method may say what it needs (`requires`) and what it
promises (`ensures`) between its signature and its body. Inside an `ensures`,
`result` is the value returned. Every clause is checked each time the function
runs. A clause that does not hold is a *defect*, not an error: `catch`
does not take it, and the program stops with a report and exit status 3:

```whisker
fn abs(x int) int
  requires x > -9223372036854775807
  ensures result >= 0
{
  if x < 0 { return -x }
  return x
}
```

```text
main.wsk:20:7: contract violated: clamp requires lo <= hi
  lo = 5
  hi = 2
```

The report names the `kind` (`requires` or `ensures`), the `function`, the
`clause`, the `values` of the names in it, and the `position` of whoever is
answerable: the call for a `requires`, the function for an `ensures`. A
condition that depends on input from outside is not a contract: check it and make an error with
`err` where it comes in, and guard what is inside with the contract. A test
looks at a violation with `assert_violates(fn() { ... })`, which passes when the
call breaks a contract and returns the report.

`whisker test` tries the contract of each pure function in the file under test on
generated inputs, and `whisker verify` proves it with z3. `whisker export lean`
writes the pure functions as Lean definitions and each `ensures` as a theorem
with `sorry` for its proof, to be proved there (see the
[specification](spec.md#contracts)).
A function marked `effect` is reported on standard error as
`skipped: f (has side effects)`, and a method as `skipped: T.m (a method)`, along with
any pure function that cannot be written, in the order they appear in the file; none
of them changes the exit status.

### Tests

A file named `foo_test.wsk` is run by `whisker test`, with `foo.wsk` read
alongside it. Functions named `test_*` are tests; `example_*` functions
compare what they print with the `// Output:` comment at their end.
Functions named `prop_*` are properties: `whisker test` runs each on 100
generated inputs (`-prop-count <n>`; `-seed <n>` fixes the inputs) and shrinks
a failing input. Their parameters need type annotations: `int`, `float`,
`bool`, `string` or `list`.

```whisker
fn test_add() {
  assert_eq(add(1, 2), 3)
}

fn example_hello() {
  print("Hello!")
  // Output:
  // Hello!
}
```

## Command Line

| Command | Meaning |
|---------|---------|
| `whisker run <file.wsk> [args...]` | Run a program |
| `whisker build <file.wsk> [-o name]` | Build a binary |
| `whisker transpile <file.wsk>` | Show the generated Go |
| `whisker test [files...]` | Run `_test.wsk` files |
| `whisker fmt [-w] <files...>` | Format source |
| `whisker lint [files/patterns...]` | Static analysis |
| `whisker verify [-timeout d] [files/patterns...]` | Prove the contracts of pure functions with z3 |
| `whisker export lean <file> [-o out.lean]` | Write pure functions and their contracts as Lean 4 |
| `whisker version` | Version |
| `whisker <file.wsk>` | Same as `whisker run` |
