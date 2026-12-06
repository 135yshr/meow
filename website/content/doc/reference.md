---
title: "Meow Programming Language Quick Reference"
description: "A compact reference card for the Meow Programming Language — all keywords, operators, and .nyan syntax at a glance."
weight: 3
---

A complete reference of all keywords, operators, and syntax in the Meow Programming Language.

## Keywords

| Meow | Meaning | Example |
|------|---------|---------|
| `nyan` | Variable declaration | `nyan x = 42` |
| `meow` | Function definition | `meow add(a int, b int) int { bring a + b }` |
| `bring` | Return a value (deprecated: make the value the last expression) | `bring x + 1` |
| `sniff` | Conditional branch (if) | `sniff (x > 0) { ... }` |
| `scratch` | Else branch | `} scratch { ... }` |
| `paw` | Lambda (anonymous function) | `paw(x int) { x * 2 }` |
| `nya` | Print values | `nya("Hello!")` |
| `lick` | Transform each element in a list (map) | `lick(nums, paw(x) { x * 2 })` |
| `picky` | Select elements matching a condition (filter) | `picky(nums, paw(x) { x > 0 })` |
| `curl` | Combine a list into a single value (reduce) | `curl(nums, 0, paw(a, x) { a + x })` |
| `peek` | Branch based on a value (pattern match) | `peek(v) { 0 => "zero", _ => "other" }` |
| `hiss` | Make an error (a value; `bring hiss(...)` fails a function) | `bring hiss("something went wrong")` |
| `nab` | Import standard library package | `nab "http"` |
| `flaunt` | Export *(reserved)* | --- |
| `yarn` | True (boolean literal) | `nyan ok = yarn` |
| `hairball` | False (boolean literal) | `nyan ng = hairball` |
| `()` | The unit value (represents no value) | `nyan nothing = ()` |
| `kitty` | Struct (composite type) definition, or a sum type of variants | `kitty Cat { name: string }` |
| `breed` | Type alias (transparent) | `breed Nickname = string` |
| `collar` | Newtype (nominal wrapper) | `collar UserId = int` |
| `pose` | Interface definition | `pose Showable { meow show() string }` |
| `groom` | Add methods to a type | `groom Cat { meow show() string { ... } }` |
| `self` | Instance reference in methods | `self.name` |
| `pounce` | Effect marker: the function (or lambda, or function type) has side effects | `pounce meow show(x int) { nya(x) }` |
| `beg` | Precondition of a function (requires) | `beg x > 0` |
| `vow` | Postcondition of a function (ensures) | `vow prey >= 0` |
| `prey` | The returned value, inside a `vow` | `vow prey >= x` |

`purr`, `bolt`, `slink` and `trill` are reserved too, but only so that the parser can refuse them: a loop is a syntax error that names the functions to iterate with instead, and `trill` (which marked a pure function) says that functions are pure by default now.

## Type Keywords

Meow supports gradual static typing. Type keywords annotate variables, function
parameters, and return values.

Annotations are **optional on variables**, where the type is inferred from the
initializer, but **required on function signatures**: every parameter of a
`meow` function must have a type, and a function containing `bring` must
declare its return type. Omitting either is a compile error:

```text
Hiss! Parameter "a" of function add must have a type annotation, nya~
Hiss! Function add has bring statements but no return type annotation, nya~
```

Grouped parameters satisfy the requirement without repeating the type: in
`meow add(a, b int) int`, `a` takes the type of the next parameter that has one.

Lambdas are the exception — `paw` parameters may be left unannotated, and their
result type is inferred.

| Type | Meaning | Example |
|------|---------|---------|
| `int` | 64-bit signed integer | `nyan x int = 42` |
| `float` | 64-bit floating-point | `nyan pi float = 3.14` |
| `string` | UTF-8 string | `nyan name string = "Nyantyu"` |
| `bool` | Boolean | `nyan ok bool = yarn` |
| `unit` | What has no value: the type of `nya(...)`, of a `sniff` with no `scratch`, and of a function declared `unit` | `pounce meow log(s string) unit { nya(s) }` |
| `furball` | Error value; after a `\|` in a signature, "may fail" | `paw(err furball) { ... }`, `meow f() int \| furball` |
| `litter` | List of values | `nyan nums litter = [1, 2, 3]` |
| `basket` | Map from string keys to values | `nyan ages basket = {"nyantyu": 3}` |

### Type Annotation Syntax

Variables:

```meow
nyan x int = 42
nyan name string = "Nyantyu"
```

Function parameters and return type:

```meow
meow add(a int, b int) int {
  a + b
}
```

A function that can fail says so with `| furball` after its return type. The
right of `|` is `furball` and nothing else: the kind of a failure is not part of
the type (`int | ParseError` is a compile error that points at `int | furball`).
`furball` written alone is a function that returns no value and may fail:

```meow
meow divide(a int, b int) int | furball {
  sniff (b == 0) { hiss("division by zero") } scratch {
    a / b
  }
}

meow validate(x int) furball {
  sniff (x < 0) { bring hiss("negative") }
}
```

A call of a function that may fail is a value that holds either its result or the
failure. Handle it where it is used: `divide(10, 2)?` passes a failure on to the
caller, and `divide(10, 0) ~> 0` turns it into a value. A function with a
declared return type that makes an error with `hiss`, or passes one on with `?`,
must itself be declared `| furball`. See the [spec](spec.md#result-types).

`landing[T, furball]` is the same type as `T | furball`, and can stand where `| furball` cannot (a parameter, a binding, a field):

```meow
meow show(r landing[int, furball]) string {
  peek(r) {
    landed(v) => voice(v),
    tumbled(e) => "failed"
  }
}
```

Function types — `paw(param types) return type`, the way a lambda's head is written:

```meow
meow twice(f paw(int) int, x int) int {
  f(f(x))
}

meow adder(n int) paw(int) int {
  paw(x int) { x + n }
}

nya(twice(adder(3), 1)) # => 7
breed Pred = paw(int) bool
```

Type arguments go in brackets: `litter[int]`, `basket[string]`, `hunt[int]`,
`litter[hunt[int]]`. Written bare, `litter` and `basket` hold values of no known type:

```meow
nyan xs litter[int] = [1, 2, 3]
meow total(xs litter[int]) int {
  curl(xs, 0, paw(acc, x) { acc + x })
}
```

Go-style grouped parameter types — parameters without a type receive the type of the next parameter with a type:

```meow
meow add(a, b int) int {
  a + b
}
# a and b are both int
```

## Operators

### Arithmetic

| Operator | Meaning | Example |
|----------|---------|---------|
| `+` | Addition / string concatenation | `1 + 2`, `"a" + "b"` |
| `-` | Subtraction / unary negation | `5 - 3`, `-x` |
| `*` | Multiplication | `2 * 3` |
| `/` | Division | `10 / 2` |
| `%` | Modulo | `10 % 3` |

### Comparison

| Operator | Meaning | Example |
|----------|---------|---------|
| `==` | Equal | `x == 0` |
| `!=` | Not equal | `x != 0` |
| `<` | Less than | `x < 10` |
| `>` | Greater than | `x > 0` |
| `<=` | Less than or equal | `x <= 100` |
| `>=` | Greater than or equal | `x >= 1` |

### Logical

| Operator | Meaning | Example |
|----------|---------|---------|
| `&&` | Logical AND (short-circuit) | `x > 0 && x < 10` |
| `\|\|` | Logical OR (short-circuit) | `x == 0 \|\| x == 1` |
| `!` | Logical NOT | `!ok` |

### Special

| Operator | Meaning | Example |
|----------|---------|---------|
| `\|=\|` | Pipe (chain operations) | `nums \|=\| lick(double)` |
| `>>` `<<` | Compose functions: `f >> g` is `paw(x) { g(f(x)) }`, `f << g` is `paw(x) { f(g(x)) }` | `inc >> double` |
| `{ v \| f: x }` | Record update: a copy of the kitty `v` with field `f` replaced | `{ u \| age: 21 }` |
| `~>` | Error recovery (catch) | `divide(10, 0) ~> 0`, `divide(10, 0) ~> err { 0 }` |
| `?` | Pass a failure on to the caller (postfix) | `divide(a, b)?` |
| `.` | Member access | `cat.name`, `file.snoop("x")` |
| `..` | Range (inclusive) | `1..10` |
| `=>` | Match arm separator | `0 => "zero"` |
| `=` | Bind a name (bindings are immutable) | `nyan x = 1` |

### Operator Precedence

From lowest to highest:

| Precedence | Operators | Description |
|-----------|-----------|-------------|
| 1 (lowest) | `~>` | Error recovery |
| 2 | `\|\|` | Logical OR |
| 3 | `&&` | Logical AND |
| 4 | `==` `!=` | Equality |
| 5 | `<` `>` `<=` `>=` | Comparison |
| 6 | `>>` `<<` | Function composition |
| 7 | `\|=\|` | Pipe |
| 8 | `+` `-` | Addition, subtraction |
| 9 | `*` `/` `%` | Multiplication, division, modulo |
| 10 | `!` `-` (unary) | Unary operators |
| 11 (highest) | `()` `[]` `.` `?` | Call, index, member access, pass a failure on |

## Literals

| Type | Example | Description |
|------|---------|-------------|
| Integer | `42` | Decimal integer, 64-bit signed; an operation that overflows is a defect |
| Float | `3.14` | Floating-point number |
| String | `"Hello, world!"` | Double-quoted. Escapes: `\"` `\\` `\n` `\t` `\r` |
| List | `[1, 2, 3]` | Ordered collection |
| Map | `{"key": "value"}` | String-keyed dictionary |

## Delimiters

| Symbol | Meaning | Example |
|--------|---------|---------|
| `(` `)` | Function call / grouping | `add(1, 2)` |
| `{` `}` | Block / map literal | `meow f() { ... }` |
| `[` `]` | List / index access | `[1, 2, 3]`, `nums[0]` |
| `,` | Separator | `add(a, b)` |
| `:` | Type annotation / map key-value | `name: string`, `{"k": v}` |
| `\|` | Separates a return type from `furball`, which says it may fail | `int \| furball` |

## Comments

```meow
# Line comment

-~ Block comment
   can span multiple lines ~-
```

## Syntax Examples

### Variable Declaration

```meow
nyan x = 42
nyan greeting = "Hello!"
nyan pi float = 3.14
nyan cats_are_great = yarn
nyan nothing = ()
```

The `nyan` keyword may be omitted, in which case `x = 42` declares `x` just as
`nyan x = 42` does.

**Bindings are immutable.** There is no assignment: a name is bound once, and
`x = ...` against a name already bound in an enclosing scope is a compile error
rather than a reassignment.

```meow
nyan total = 0
total = total + 1   # Hiss! Variable total is already bound and cannot be
                    # reassigned — bindings are immutable, nya~
```

Accumulate with `curl` instead of updating a variable step by step:

```meow
nyan total = curl([1, 2, 3, 4, 5], 0, paw(acc, x) { acc + x })
nya(total)   # => 15
```

An explicit `nyan` inside an inner scope still shadows deliberately, since that
declares a new, separate binding.

### Function Definition

```meow
meow add(a int, b int) int {
  a + b
}

nya(add(1, 2)) # => 3
```

### Pure Functions and Effects (Pounce)

A function is pure by default. Its body may only call other pure functions and
builtins with no side effects, and a call of anything else is a compile error.
A function that has side effects is marked with `pounce`:

```meow
meow add(a int, b int) int {
  a + b
}

pounce meow show(label string, n int) {
  nya(label, n)
}
```

What counts as an effect:

- `nya`, `scram`, `prowl`, `seed`, and the assertions `judge`, `expect`,
  `refuse` and `betray`. Every other builtin is pure; `hiss` makes a value and
  is pure too, so a pure function may be declared to fail.
- Every member of a Go package (`nab go "..."`), and of Meow's own `file`,
  `http`, `clock`, `random`, `env` and testing packages. `json` is pure.
- A call of a function, method or lambda whose type has the marker.

The top level of a program and the test functions (`test_`, `prop_`, `fuzz_`,
`catwalk_`) are effect contexts: they may call whatever they like. A contract
clause (`beg`, `vow`) is a pure place: it may call any function without effects
and nothing else.

```text
Hiss! function noisy is pure, so it cannot call nya, which has side effects; declare it as pounce meow to let it have side effects, nya~
```

A lambda is not marked; what it does decides. A `paw` that prints has effects,
and the error is raised where it flows into something pure. The marker is part
of a function type (`pounce paw(int) int`): a pure function fits a type that has
the marker, but a function with effects does not fit one that does not.

`lick`, `picky`, `curl` and `knead` take the effect of the function they are
given: with a pure one the call is pure, and with one that has effects the call
has effects too, so it is an error in a pure body and fine in an effect
context. Calling a value of unknown type is not checked.

### Contracts (Beg and Vow)

A named function or method may say what it needs (`beg`) and what it promises (`vow`) between its signature and its body. Inside a `vow`, `prey` is the value returned.

```meow
meow abs(x int) int
  beg x > -9223372036854775807
  vow prey >= 0
{
  sniff (x < 0) { bring -x }
  bring x
}
```

Every clause is checked each time the function runs. A clause that does not hold is a *defect*, not an error: `~>` does not catch it, and the program stops with a report and exit status 3. The report names the `kind` (`beg` or `vow`), the `function`, the `clause`, the `values` of the names in it, and the `position` of whoever is answerable: the call for a `beg`, the function for a `vow`.

```text
main.nyan:20:7: Yowl! clamp's beg was ignored: lo <= hi, nya~
  lo = 5
  hi = 2
math.nyan:3:1: Yowl! abs broke its vow: prey >= 0, nya~
  prey = -3
```

`Yowl!` is the cry of a defect where `Hiss!` is the cry of an error. A condition that depends on input from outside is not a contract: check it and make an error with `hiss` where it comes in, and guard what is inside with the contract. A test looks at a violation with `betray(paw() { ... })`, which passes when the call breaks a contract and returns the report.

`meow test` also tries each pure function's `vow` in the file under test on generated inputs, and `meow verify` proves it with z3. See the [spec](spec.md#contracts-beg-and-vow).

### Struct (Kitty) Definition

```meow
kitty Cat {
  name: string
  age: int
}

nyan nyantyu = Cat("Nyantyu", 3)
nya(nyantyu)            # => Cat{name: Nyantyu, age: 3}
nya(nyantyu.name)       # => Nyantyu
nya(nyantyu.age)        # => 3
```

Fields are defined with `name: type` syntax. Instances are created by calling the type name as a constructor. Fields are accessed with `.` notation.

### Sum Kitty (Variants)

```meow
kitty Option {
  Some(value)
  None
}

meow safe_div(a int, b int) Option {
  sniff (b == 0) { None } scratch {
    Some(a / b)
  }
}

nya(safe_div(10, 2)) # => Some(5)
nya(safe_div(1, 0)) # => None
```

A kitty that lists variants instead of `name: type` fields is a sum type: a
value is exactly one of the variants. Each variant is its own constructor
(`Some(5)`); one without fields is a value (`None`). The kitty's name
(`Option`) is the type. Take a variant apart with a constructor pattern in
`peek`, which must cover every variant.

### hunt and landing (predeclared)

`hunt[T]` and `landing[T, E]` are declared for every program, as if it began with

```meow
kitty hunt[T] { caught(value: T), missed }
kitty landing[T, E] { landed(value: T), tumbled(error: E) }
```

`head(list)` and `stalk(list, fn)` give a `hunt`, and `settle(option, default)`
takes the value out of one:

```meow
nya(head([4, 5]))                                          # => caught(4)
nya(settle(stalk([1, 3], paw(x) { x % 2 == 0 }), 0))     # => 0
```

A program that declares a type of the same name (`Option`, `Result`), or a variant named `Some`,
`None`, `Ok` or `Err` in a type of its own, uses its own instead. With `furball`
as the error type, `landing[T, furball]` is the type `T | furball`: `bring landed(v)`
returns `v`, `bring tumbled(e)` fails with `e`, and `peek` takes a result apart with
`landed(v)` and `tumbled(e)`. With any other error type it is an ordinary sum kitty, and
`?` does not apply to it. See the [spec](spec.md#prelude).

### Type Alias (Breed)

```meow
breed Nickname = string
breed Score = int

nyan name Nickname = "Nyantyu"
nya(name + " chan")   # => Nyantyu chan — fully compatible with string
```

`breed` creates a transparent alias. The alias and the original type are interchangeable in all contexts including arithmetic, comparisons, and function calls. `breed` is erased at compile time — no runtime cost.

### Generics

Type parameters go in brackets after the name of a `meow`, a `kitty` or a `breed`.
They are inferred at each call (`f[int](x)` is not syntax) and erased at run time.

```meow
meow id[T](x T) T { x }
meow max_of[T ordered](a T, b T) T { sniff (a > b) { a } scratch { b } }
meow same[T comparable](a T, b T) bool { a == b }

kitty Option[T] {
  Some(value: T)
  None
}
kitty Pair[A, B] { first: A, second: B }
breed Pred[T] = paw(T) bool

meow map_option[A, B](o Option[A], f paw(A) B) Option[B] {
  peek(o) {
    Some(x) => Some(f(x)),
    None => None
  }
}

nya(map_option(Some(1), paw(x) { x + 1 }))   # => Some(2)
```

A type parameter has no operators unless it is `comparable` (`==`, `!=`) or
`ordered` (also `<`, `>`, `<=`, `>=`; `int` and `float`). `comparable` and
`ordered` mean this only after a type parameter's name. A method of a generic
`kitty` names its parameters after the type, `groom Option[T] { ... }`, and cannot
declare any of its own. See the [spec](spec.md#generics).

### Newtype (Collar)

```meow
collar UserId = int
collar Email = string

nyan id = UserId(42)
nyan email = Email("nyantyu@meow.cat")

nya(id)           # => UserId{value: 42}
nya(id.value)     # => 42
nya(email.value)  # => nyantyu@meow.cat
```

`collar` creates a distinct wrapper type. Values are constructed with `TypeName(value)` and unwrapped with `.value`. Different collar types with the same underlying type are **not** interchangeable:

```meow
collar Celsius = int
collar Fahrenheit = int

nyan c = Celsius(100)
nyan f = Fahrenheit(212)
# c != f — different collar types are never equal
```

### Conditionals

```meow
sniff (x > 0) {
  nya("positive")
} scratch sniff (x == 0) {
  nya("zero")
} scratch {
  nya("negative")
}
```

A condition is a `bool`: there is no truthiness, so `sniff (n)` for an `int` is an error, and the same goes for the guard of a `peek` arm and the operands of `!`, `&&` and `||`. Write the comparison (`n != 0`).

`sniff` is also an expression: it is the value of the branch it takes, and a block is worth its last expression. Both branches are needed when a value is wanted; a `sniff` with no `scratch` has no value (its type is `unit`).

```meow
nyan size = sniff (n > 10) { "big" } scratch { "small" }

meow classify(n int) string {
  sniff (n % 15 == 0) { "FizzBuzz" }
  scratch sniff (n % 3 == 0) { "Fizz" }
  scratch { voice(n) }
}
```

A function that declares a result type returns the last expression of its body, so `bring` may be left out; a path that ends in `bring` still returns.

```meow
pounce meow shout(name string) string {
  nya("shouting at", name)
  upper(name) + "!"
}
```

### Iteration

There are no loops. A function is called on each element of a list with `prowl`, and `pace` makes the list of integers from a start up to, but not including, an end:

```meow
prowl(pace(0, 10), paw(i) { nya(i) })
# prints 0, 1, 2, ..., 9
```

```meow
prowl(pace(1, 21), paw(i) { nya(i) })
# prints 1, 2, 3, ..., 20
```

Element form: call a function on each element of a list:

```meow
prowl(["a", "b"], paw(w) { nya(w) })   # a, b
```

Index form: `pace` over the length of the list gives the index:

```meow
nyan ws = ["a", "b"]
prowl(pace(0, len(ws)), paw(i) { nya(i) })   # 0, 1
```

Basket form: `scent` gives the keys of a `basket`, sorted, and the value is read by its key:

```meow
nyan m = {"a": 1}
prowl(scent(m), paw(k) { nya(k + voice(m[k])) })   # a1
```

Repeating while a condition holds is a function that calls itself:

```meow
pounce meow countdown(n int) {
  sniff (n > 0) {
    nya(n)
    countdown(n - 1)
  }
}

countdown(3)   # 3, 2, 1
```

### Error Handling

Use `hiss` to make an error. It is a value, and `bring hiss(...)` is how a
function fails. The error message is prefixed with `Hiss!` automatically.

```meow
meow divide(a int, b int) int | furball {
  sniff (b == 0) {
    hiss("division by zero")
  } scratch {
    a / b
  }
}
```

Multiple arguments are joined with spaces:

```meow
meow check(x int) int | furball {
  sniff (x < 0) { hiss("unexpected value:", x) } scratch {
    x
  }
}
```

A call of a function that may fail is a value that holds its result or the
failure, and nothing happens until it is handled. `?` passes the failure on: the
enclosing function returns it to its caller. At the top of a program, a failure
that `?` meets ends the program with exit status 1:

```meow
meow twice(a int, b int) int | furball {
  divide(a, b)? * 2
}

nya(twice(8, 2) ~> 0) # => 8
nya(twice(8, 0)?) # nothing handles it, so the program ends with
# main.nyan:3:5: Hiss! division by zero
```

### Error Recovery with `~>`

The `~>` (cat tail arrow) operator provides concise error recovery.
If the left-hand call failed, the fallback on the right is used instead.
The `~` resembles a cat's tail, and `>` points to the fallback.

```meow
nyan val = divide(10, 0) ~> 0
nya(val)   # => 0
```

When no error occurs, the original result is returned:

```meow
nyan val = divide(10, 2) ~> 0
nya(val)   # => 5
```

To use the error, write a handler block: a name and a block. The name is bound
to the error, and the value of the block is the result:

```meow
nyan val = divide(10, 0) ~> err { 42 }
nya(val)   # => 42
```

`~>` is only for something that can fail: `~>` on an expression that cannot is a
compile error. A function after `~>` is a value, not a handler: `x ~> handler`
yields the function `handler` itself and does not call it. Write
`x ~> err { handler(err) }` to call it. (The old form `x ~> paw(err) { ... }` is
a compile error; `meow fmt` rewrites it.)

A mistake in the program itself is not an error: a division by zero, an integer
overflow, an index out of range, a builtin used wrongly. It is a defect, which `~>` does not take; the
program ends with exit status 3 (see the [spec](spec.md#defects)).

`hiss` takes a value of a type you defined as well as a message. An error that
carries one is taken apart by kind with `peek`; a message-only error, and any
error the runtime makes, falls to `_`:

```meow
kitty ParseError {
  Empty
  BadDigit(ch: string)
}

meow parse(s string) int | furball {
  sniff (s == "") { hiss(Empty) } scratch {
    sniff (s == "x") { hiss(BadDigit(s)) } scratch {
      len(s)
    }
  }
}

nyan kind = parse("x") ~> err {
  peek(err) {
    BadDigit(c) => 1,
    Empty => 2,
    _ => 3
  }
}
nya(kind) # => 1
```

### Lambdas

```meow
nyan double = paw(x int) { x * 2 }
nya(double(5))   # => 10
```

A lambda body may also be a block of statements, so control flow is available
inside `paw`. A trailing expression is the result, just as in the
single-expression form, and `bring` returns from the lambda:

```meow
nyan classify = paw(n) {
  sniff (n > 10) { bring "big" } scratch { bring "small" }
}
nya(classify(50))   # => big

nyan area = paw(w, h) {
  nyan a = w * h
  a + 1
}
nya(area(3, 4))     # => 13
```

### List Operations

```meow
nyan nums = [1, 2, 3, 4, 5]

lick(nums, paw(x) { x * 2 })           # => [2, 4, 6, 8, 10]
picky(nums, paw(x) { x % 2 == 0 })     # => [2, 4]
curl(nums, 0, paw(acc, x) { acc + x })  # => 15
```

### Map Literals

```meow
nyan headers = {
  "Content-Type": "application/json",
  "Authorization": "Bearer token123"
}
```

### Pipe

```meow
nyan double = paw(x) { x * 2 }
nums |=| lick(double)
```

The pipe operator passes the left value as the first argument of the right expression:

```meow
[1, 2, 3] |=| lick(paw(x) { x * 2 }) |=| nya
# => [2, 4, 6]
```

A chain can be written down the page: a line that begins with `|=|` continues
the expression on the line above rather than starting a statement of its own.

```meow
[1, 2, 3, 4, 5, 6]
  |=| picky(paw(x) { x % 2 == 0 })
  |=| lick(paw(x) { x * x })
  |=| nya
# => [4, 16, 36]
```

The break has to come immediately before the `|=|`. A blank line or a comment
between two stages ends the statement, and the `|=|` after it has nothing on
its left.

### Composition and Record Update

```meow
nyan incThenDouble = inc >> double      # paw(x) { double(inc(x)) }
nyan doubleThenInc = inc << double      # paw(x) { inc(double(x)) }

nyan u2 = { u | age: 21 }               # a copy of u with age replaced; u is unchanged
nyan u3 = { u | age: u.age + 1, name: "mike" }
```

### Pattern Matching

```meow
nyan result = peek(score) {
  0 => "zero",
  1..10 => "low",
  11..100 => "high",
  _ => "off the charts"
}
```

Patterns can be:
- **Literal** — match a specific value (`0`, `"hello"`, `yarn`, `missed`)
- **Range** — match an inclusive range (`1..10`)
- **Wildcard** — match anything (`_`)
- **Constructor** — take a variant, kitty or collar apart (`caught(x)`, `Rect(w, _)`); a lower-case name inside binds the field
- **List** — take a litter apart by length and elements: `[]`, `[a, b]`, `[a, ..rest]` (at least one element; `rest` is the litter of the others), `[a, .._]` (the rest ignored). The rest goes last; the elements are any patterns

A guard written with `sniff` after a pattern is tested once it matches:

```meow
nyan label = peek(found) {
  caught(n) sniff (n > 10) => "big",
  caught(n) => "small",
  missed => "nothing"
}
```

Every `peek` must cover what it is given, or it does not compile: a sum kitty
needs an arm for every variant, a `bool` needs `yarn` and `hairball`, and anything
else (an `int`, a `string`, a value of no known type) needs a `_` arm. A litter
needs list patterns that take every length between them, such as `[]` and
`[_, .._]`. A guarded arm covers nothing for certain. `meow lint` reports an arm written
after the arms that already cover everything (`unreachable-arm`).

```meow
peek(n) { 0 => "zero", 1 => "one" }   # Hiss! peek does not cover every int; add a _ arm
```

An arm's body is an expression, or a block worth its last expression. A `{`
after `=>` opens a block, unless it starts a basket literal (`{}` or `{ "key": ... }`):

```meow
nyan v = peek(found) {
  caught(x) => {
    nyan y = x + 1
    y * 2
  },
  missed => 0
}
```

A `peek` that ends a function is in tail position: a call an arm ends in to the
function itself is a loop, however many turns it takes.

```meow
meow count(n int, acc int) int {
  peek(n) {
    0 => acc,
    _ => count(n - 1, acc + 1)
  }
}
```

### Import (Nab)

Use `nab` to import a standard library package:

```meow
nab "file"
nab "http"
nab "env"
nab "clock"
nab "json"
nab "random"
nab "testing"
```

After importing, call package functions with `package.function()` syntax:

```meow
nab "file"
nyan content = file.snoop("data.txt")
nya(content)
```

Available packages: `clock`, `env`, `file`, `http`, `json`, `random`, `testing`. See [stdlib.md](stdlib.md) for details.

With `go`, the string is a Go import path rather than one of Meow's own
packages, and any Go package can be reached without a wrapper written for it:

```meow
nab go "strings"
nab go "net/url" tag u                              # name it yourself
nab go "github.com/Masterminds/semver/v3@v3.3.1"    # pin a version

nya(strings.to_upper("nyan"))
nyan parsed = u.parse("https://example.com/a/b")
nya(parsed["host"])
```

The package is called by the last element of its path, or by `tag` when that
is not a name a program can write. A major-version element is not that name: it
belongs to the module, so `github.com/Masterminds/semver/v3` is `semver`. Only
`v2` and up are version elements — a module at v0 or v1 carries no suffix, which
is why `k8s.io/api/core/v1` really is called `v1`. Go names are spelled the way Meow writes
names — `strings.to_upper` is `strings.ToUpper` — and a name holding an
initialism is written as Go writes it, `strings.ToValidUTF8`. Without `@` the
version is the toolchain's choice. See [spec.md](spec.md#importing-a-go-package)
for what comes back and how it is read.

### Member Access

The `.` operator accesses fields on `kitty` instances, calls methods defined by `groom`, and calls functions on imported packages:

```meow
# Kitty field access
nyan nyantyu = Cat("Nyantyu", 3)
nya(nyantyu.name)   # => Nyantyu

# Method call (defined by groom)
nya(nyantyu.show())  # => Nyantyu (age 3)

# Package function call
nab "http"
http.pounce("https://example.com") |=| nya
```

A member may be named after a keyword, since nothing but a member can follow a
dot — a Go method named `String` is written `.string()`.

A member read rather than called is a value of its own. A field is what it
holds; a method is that method bound to what it was reached through, which is a
function like any other:

```meow
nyan tell = nyantyu.show      # not called: the method, bound to nyantyu
nya(tell())                   # => Nyantyu (age 3)
```

What it was reached through is already settled, so a bound method's arguments
are the ones the method itself declares — not the thing it is called on. A
method taking one argument therefore pipes and maps on that argument:

```meow
groom Cat {
  meow greets(who string) string { self.name + " greets " + who }
}

nya("Kuro" |=| nyantyu.greets) # => Nyantyu greets Kuro
nya(lick(["Tama", "Mike"], nyantyu.greets)) # => [Nyantyu greets Tama, Nyantyu greets Mike]
```

The same holds for a named function, which can be kept, piped into, or mapped
over a list:

```meow
meow double(n int) int { n * 2 }

nyan twice = double
nya(twice(21)) # => 42
nya(3 |=| double) # => 6
nya(lick([1, 2, 3], double)) # => [2, 4, 6]
```

A binding takes a name over for as long as it is in scope, whether the name is
read or called, so a local of the same name is the one that is reached.

### Interface (Pose)

Define an interface with `pose` — a named set of method signatures:

```meow
pose Showable {
    meow show() string
}
```

A type structurally satisfies a `pose` if it has all required methods with matching signatures. No explicit declaration is needed (structural typing).

### Methods (Groom)

Add methods to a `kitty` or `collar` type with `groom`:

```meow
kitty Cat {
  name: string,
  age: int
}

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
nya(c.is_kitten()) # => false
```

`self` refers to the instance the method is called on. For `kitty` types, use `self.field` to access fields. For `collar` types, use `self.value` to access the wrapped value:

```meow
collar Label = string

groom Label {
  meow display() string {
    "[ " + self.value + " ]"
  }
}

nyan tag = Label("important")
nya(tag.display()) # => [ important ]
```

### Testing

Test functions use the `test_` prefix and `catwalk_` prefix:

```meow
nab "testing"

meow test_addition() {
  expect(1 + 1, 2, "basic addition")
}

meow test_string() {
  judge("hello" == "hello")
}
```

Run tests with `meow test`:

```bash
meow test my_test.nyan
```

Functions with the `prop_` prefix are properties, run on generated inputs; `meow test -seed <n> -prop-count <n>` fixes the inputs and their number:

```meow
meow prop_order_is_symmetric(a int, b int) {
  judge((a < b) == (b > a))
}
```

The contracts of pure functions in the source under test are tried on generated inputs as well, with no property to write.

```bash
meow test -seed 42 -prop-count 500 my_test.nyan
meow verify abs.nyan                # prove contracts with z3
meow verify -timeout 30s ./...
meow export lean abs.nyan           # write pure functions and contracts as Lean 4
meow export lean abs.nyan -o Abs.lean
```

`meow export lean` writes each pure function as a Lean `def`, ordered after the functions it calls, and each `vow` as a `theorem` with the `beg` clauses as hypotheses and the proof left as `sorry`. A function that cannot be written is reported on standard error as `skipped: f (reason)`, a function marked `pounce` as `skipped: f (has side effects)`, and a method (in a `groom` block) as `skipped: T.m (a method)`, in the order they appear in the file. None of them changes the exit status; the command fails when nothing can be written. See [Proving with Lean](proving-with-lean.md).

See [stdlib.md](stdlib.md) for `judge`, `expect`, `refuse`, `betray`, and other testing functions.
