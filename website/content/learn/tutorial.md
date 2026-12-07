---
title: "Meow Programming Language Tutorial: Learn .nyan Syntax from Hello World"
description: "Learn the Meow Programming Language step by step — variables, functions, pattern matching, pipes, and error handling with runnable .nyan examples."
weight: 1
---

A step-by-step guide to learning the Meow Programming Language. Each section builds on the previous one and includes runnable `.nyan` examples.

## Prerequisites

- Go 1.27+ installed
- Meow compiler installed (see [README]({{< relref "/community/contributing#clone-and-build" >}}))

Verify your installation:

```bash
meow version
```

## 1. Hello, World!

Create a file called `hello.nyan`:

```meow
nya("Hello, World!")
```

Run it:

```bash
meow run hello.nyan
```

Output:

```text
Hello, World!
```

`nya` is Meow's print function. It prints its arguments separated by spaces, followed by a newline.

You can also build a native binary:

```bash
meow build hello.nyan -o hello
./hello
```

## 2. Variables and Types

Declare variables with `nyan`:

```meow
nyan name = "Nyantyu"
nyan age = 3
nyan weight = 4.2
nyan is_cute = yarn        # true
nyan is_grumpy = hairball  # false
nyan nothing = ()          # unit
```

Meow supports optional type annotations:

```meow
nyan name string = "Nyantyu"
nyan age int = 3
nyan weight float = 4.2
nyan is_cute bool = yarn
```

Type annotations help catch errors at compile time and generate faster code. Available types: `int`, `uint` (an unsigned integer, written `42u`), `float`, `string`, `bool`, `litter`.

A `uint` is not an `int`, and the two are never mixed: `n % 1024` with a `uint` `n` is an error, and `n % 1024u` is what to write. Going past the end of either range, as `0u - 1u` does, is a defect that ends the program. Meow has seven conversions: `chew_int` and `chew_float` read text (a `hunt`), `clip` takes the integer part of a float, `fluff` makes a float, `sheathe` and `unsheathe` move between `int` and `uint` (a `hunt`, since a value may not fit), and `voice` makes text.

Print multiple values:

```meow
nyan name = "Nyantyu"
nyan age = 3
nya(name, "is", age, "years old")
# => Nyantyu is 3 years old
```

## 3. Functions

Define functions with `meow`. A function is an expression: its value is the last expression of its body, so there is nothing to `return`:

```meow
meow greet(name string) string {
  "Hello, " + name + "!"
}

nya(greet("Nyantyu")) # => Hello, Nyantyu!
nya(greet("Tyako")) # => Hello, Tyako!
```

Functions can have typed parameters and return types:

```meow
meow add(a int, b int) int {
  a + b
}

nya(add(3, 7)) # => 10
```

Go-style grouped types — parameters without a type annotation inherit from the next one:

```meow
meow multiply(a, b int) int {
  a * b
}
```

A function whose body ends in something that gives no value returns `()` (unit).

### Pure by default

A function can only compute: it cannot print, read the clock or call a Go package that does. To do one of those, mark it `pounce`, and only another `pounce` function (or the top level of the program) may call it:

```meow
pounce meow shout(name string) {
  nya(name + "!")
}

shout("Nyantyu") # => Nyantyu!
```

The checker enforces this, and it is what lets Meow run a pure function on generated inputs in a test (see [Testing](#13-testing)) or prove a contract about it.

### Discarding a value

A value nobody uses is a mistake the compiler reports: in a body, every expression but the last has to be unit. To drop a value on purpose, bind it to `_`:

```meow
meow double(n int) int {
  n * 2
}

nyan _ = double(4)   # computed, and deliberately thrown away
```

### Composing functions

`>>` and `<<` join two functions into one. `f >> g` runs `f` first, then `g`; `f << g` runs `g` first:

```meow
meow inc(x int) int { x + 1 }
meow dbl(x int) int { x * 2 }

nyan inc_then_dbl = inc >> dbl
nyan dbl_then_inc = inc << dbl

nya(inc_then_dbl(3), dbl_then_inc(3)) # => 8 7
nya(lick([1, 2, 3], inc >> dbl))      # => [4, 6, 8]
```

## 4. Control Flow

### Conditionals

Use `sniff` for if, `scratch` for else:

```meow
meow check_age(age int) string {
  sniff (age < 1) {
    "kitten"
  } scratch sniff (age < 7) {
    "adult"
  } scratch {
    "senior"
  }
}

nya(check_age(0)) # => kitten
nya(check_age(3)) # => adult
nya(check_age(10)) # => senior
```

### Iteration

Meow has no loops and nothing can be reassigned: a binding keeps its value. `prowl` calls a function on each element of a list, and `pace` makes a list of integers from a start up to, but not including, an end:

```meow
prowl(pace(0, 5), paw(i) { nya(i) })
# Output: 0, 1, 2, 3, 4
```

```meow
prowl(pace(1, 6), paw(i) { nya(i) })
# Output: 1, 2, 3, 4, 5
```

To compute something over a range, fold it with `curl` (see below), or have a function call itself. A function whose last act is to call itself runs as a loop, in constant stack space, however many times it goes round:

```meow
meow count(n int, acc int) int {
  sniff (n == 0) { acc } scratch { count(n - 1, acc + 1) }
}

nya(count(1000000, 0)) # => 1000000
```

**FizzBuzz example:**

```meow
meow fizzbuzz(n int) string {
  sniff (n % 15 == 0) {
    "FizzBuzz"
  } scratch sniff (n % 3 == 0) {
    "Fizz"
  } scratch sniff (n % 5 == 0) {
    "Buzz"
  } scratch {
    voice(n)
  }
}

prowl(pace(1, 21), paw(i) { nya(fizzbuzz(i)) })
```

## 5. Lists and Functional Operations

Create lists with square brackets:

```meow
nyan nums = [1, 2, 3, 4, 5]
nya(nums)           # => [1, 2, 3, 4, 5]
nya(len(nums))      # => 5
nya(nums[0])        # => 1
nya(head(nums))     # => caught(1)
nya(tail(nums))     # => [2, 3, 4, 5]
```

### Map with `lick`

Apply a function to every element:

```meow
nyan nums = [1, 2, 3, 4, 5]
nyan doubled = lick(nums, paw(x) { x * 2 })
nya(doubled)   # => [2, 4, 6, 8, 10]
```

### Filter with `picky`

Keep elements matching a predicate:

```meow
nyan nums = [1, 2, 3, 4, 5]
nyan evens = picky(nums, paw(x) { x % 2 == 0 })
nya(evens)   # => [2, 4]
```

### Reduce with `curl`

Fold a list into a single value:

```meow
nyan nums = [1, 2, 3, 4, 5]
nyan sum = curl(nums, 0, paw(acc, x) { acc + x })
nya(sum)   # => 15
```

### Building lists

```meow
nyan cats = ["Nyantyu", "Tyako"]
nyan more_cats = append(cats, "Tyomusuke")
nya(more_cats)   # => [Nyantyu, Tyako, Tyomusuke]
```

## 6. Lambdas and Pipes

### Lambdas

Anonymous functions are created with `paw`:

```meow
nyan double = paw(x int) { x * 2 }
nya(double(5))    # => 10

nyan greet = paw(name string) { "Hello, " + name }
nya(greet("Nyantyu"))   # => Hello, Nyantyu
```

Lambdas have a single expression as their body.

### Pipe Operator

The `|=|` operator chains operations by passing the left value as the first argument to the right:

```meow
nyan nums = [1, 2, 3, 4, 5]

# Without pipe
nya(lick(nums, paw(x) { x * 2 }))

# With pipe — same result, more readable
nums |=| lick(paw(x) { x * 2 }) |=| nya
```

Chain multiple operations:

```meow
[1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
  |=| picky(paw(x) { x % 2 == 0 })
  |=| lick(paw(x) { x * x })
  |=| nya
# => [4, 16, 36, 64, 100]
```

A line that begins with `|=|` carries on the expression above it, so a chain
too long for one line can be written down the page. The break has to come right
before the `|=|`: a blank line or a comment line between two stages ends the
statement, and the `|=|` after it has nothing on its left.

## 7. Pattern Matching

Use `peek` to match a value against patterns:

```meow
meow describe(n int) string {
  peek(n) {
    0 => "zero",
    1..10 => "low",
    11..100 => "medium",
    _ => "high"
  }
}

nya(describe(0)) # => zero
nya(describe(5)) # => low
nya(describe(50)) # => medium
nya(describe(999)) # => high
```

Patterns:
- **Literal**: `0`, `"hello"`, `yarn`
- **Range**: `1..10` (inclusive)
- **Wildcard**: `_` (matches anything)
- **List**: `[]`, `[a, b]`, `[a, ..rest]` (a litter taken apart by length; `rest` is the litter of the other elements)

A tuple is taken apart by a tuple pattern, and the patterns inside it can be any of the above, including constructors and lists:

```meow
meow classify(p (int, int)) string {
  peek(p) {
    (0, 0) => "origin",
    (0, _) => "on the y axis",
    (_, 0) => "on the x axis",
    (a, b) sniff (a == b) => "diagonal",
    (_, _) => "elsewhere"
  }
}

nya(classify((0, 5))) # => on the y axis
nya(classify((3, 3))) # => diagonal
```

A list is taken apart the same way, and a function that calls itself from an arm runs as a loop:

```meow
meow total(xs litter[int], acc int) int {
  peek(xs) {
    [] => acc,
    [x, ..rest] => total(rest, acc + x)
  }
}

nya(total(pace(0, 101), 0)) # => 5050
```

Every `peek` has to cover every value it is given, or it does not compile: a `peek` over an `int` or a `string` needs a wildcard `_` arm, a `bool` needs `yarn` and `hairball`, and a sum kitty needs an arm for each variant. An arm's body may also be a block, `{ ... }`, worth its last expression.

## 8. Error Handling

### A function says how it can fail

A function that can fail returns a `landing[T, E]`: `landed(v)` when it works and `tumbled(e)` when it does not. The `E` is up to you: a `string` for a message, or a `kitty` of your own with a variant for each way the call can go wrong. A function that may have nothing to give returns a `hunt[T]`: `caught(v)` or `missed`.

```meow
meow divide(a int, b int) landing[int, string] {
  sniff (b == 0) {
    tumbled("division by zero")
  } scratch {
    landed(a / b)
  }
}
```

There is no built-in error type, and no way to throw one: `landing` is the only way a function fails. Writing `furball`, or `int | furball`, is a compile error that tells you what to write instead.

### A failure is a value

A call of a function that can fail is an ordinary value. Nothing has failed until you handle it where you use it, so it can be kept in a variable or a list first:

```meow
nyan r = divide(10, 0)         # r holds a tumbled; nothing has happened yet
nyan results = [divide(6, 3), divide(1, 0)]
nya(len(results))              # => 2
```

`peek` takes it apart (and has to cover both variants), and `settle` takes the value out or gives a fallback:

```meow
nya(peek(divide(10, 0)) { landed(n) => voice(n), tumbled(why) => "no: " + why })   # => no: division by zero
nya(settle(divide(10, 0), 0))   # => 0
```

### Passing it on with `?`

Write `?` after a call to pass a failure on to your own caller. The function stops there and gives the failure back:

```meow
meow half(a int, b int) landing[int, string] {
  nyan q = divide(a, b)?
  landed(q / 2)
}

nya(settle(half(10, 2), 0)) # => 2
nya(settle(half(10, 0), 0)) # => 0
```

At the top of a program, a failure that `?` meets ends the program with exit status 1 and says why.

### Giving a reason with `? f`

Reading text as a number gives a `hunt`: it either is a number or it is not. To use it in a function that returns a `landing`, say what the error is with `? f`, where `f` is a lambda, a function name or a constructor:

```meow
kitty ParseError {
  NotNumber(text: string)
}

meow read(s string) landing[int, ParseError] {
  nyan n = chew_int(s) ? paw() { NotNumber(s) }
  landed(n)
}
```

`r ? f` does the same for a `landing` whose error is another type: `half(a, b) ? NotNumber` makes the `tumbled` of the `string` into a `ParseError`. A function that returns a `hunt` uses a plain `?`: a `missed` is passed on as `missed`. The [spec]({{< relref "/doc/spec#try-expression" >}}) lists the forms.

An error from a Go function is a `string`: `os.read_file` gives a `landing[string, string]` whose `tumbled` holds Go's own message (see [Files, HTTP and JSON](#files-http-and-json) below).

### Several results at once: tuples and `sift`

`?` stops at the first failure. When every failure should be reported, look at the results together. A `peek` over a tuple of results has an arm for each combination, and `sift` splits a whole litter of results into its values and its errors:

```meow
meow check_age(n int) landing[int, string] {
  sniff (n < 0) { tumbled("negative age") } scratch { landed(n) }
}

nyan (ages, problems) = sift(lick([30, -1, 41, -5], check_age))
nya(ages)      # => [30, 41]
nya(problems)  # => [negative age, negative age]
```

A tuple is written `(a, b)`, compares by value, and is taken apart by a binding such as `nyan (q, r) = divmod(17, 5)` or by a `peek`.

### Mistakes are not errors: `beg` and `vow`

A function can also state what it needs (`beg`) and what it promises (`vow`). A call that breaks one is not an error to handle but a mistake in the program, so nothing catches it: the program stops with a report, in a `Yowl!` rather than a `Hiss!`, and ends with exit status 3.

```meow
meow clamp(x int, lo int, hi int) int
  beg lo <= hi
{
  sniff (x < lo) { lo } scratch sniff (x > hi) { hi } scratch { x }
}

nya(clamp(15, 0, 10))   # => 10
nya(clamp(1, 5, 2))
# main.nyan:10:5: Yowl! clamp's beg was ignored: lo <= hi, nya~
#   lo = 5
#   hi = 2
```

The report points at the call, because a `beg` is the caller's to keep. When a value comes from outside, such as a number a user typed, check it and give a `tumbled` where it comes in and let the contract guard what is behind that check. The [spec]({{< relref "/doc/spec#contracts-or-errors" >}}) has a worked example.

## 9. Structs (Kitty)

Define composite types with `kitty`:

```meow
kitty Cat {
  name: string
  age: int
}

nyan nyantyu = Cat("Nyantyu", 3)
nyan tyako = Cat("Tyako", 5)

nya(nyantyu)         # => Cat{name: Nyantyu, age: 3}
nya(nyantyu.name)    # => Nyantyu
nya(nyantyu.age)     # => 3
```

A kitty is immutable. To change a field, make a copy with the field replaced; the original stays as it was:

```meow
nyan older = { nyantyu | age: nyantyu.age + 1 }
nya(older.age)     # => 4
nya(nyantyu.age)   # => 3
```

Use kitty types in functions:

```meow
pounce meow introduce(cat Cat) {
  nya(cat.name + " is " + voice(cat.age) + " years old")
}

introduce(nyantyu)   # => Nyantyu is 3 years old
introduce(tyako)     # => Tyako is 5 years old
```

## 10. Type Aliases and Newtypes

### Type Alias with `breed`

`breed` creates a transparent alias — a new name for an existing type. The alias is fully interchangeable with the original:

```meow
breed Nickname = string
breed Score = int

nyan name Nickname = "Nyantyu"
nyan score Score = 42

# Aliases work exactly like their original types
nya(name + " chan")              # => Nyantyu chan
nya(score + 8)                   # => 50
```

Use `breed` to make your code more readable without adding runtime cost:

```meow
breed Meters = float
breed Seconds = float

meow speed(distance Meters, time Seconds) float {
  distance / time
}

nya(speed(100.0, 9.58)) # => 10.438...
```

### Newtype with `collar`

`collar` creates a distinct wrapper type. Unlike `breed`, different `collar` types are **not** interchangeable, even if they wrap the same underlying type:

```meow
collar UserId = int
collar Email = string

nyan id = UserId(42)
nyan email = Email("nyantyu@meow.cat")

nya(id)           # => UserId{value: 42}
nya(email)        # => Email{value: nyantyu@meow.cat}
```

Use `.value` to access the wrapped inner value:

```meow
nya(id.value)     # => 42
nya(email.value)  # => nyantyu@meow.cat
```

The key advantage of `collar` is type safety — it prevents mixing up values that happen to have the same underlying type:

```meow
collar Temperature = int
collar Humidity = int

nyan temp = Temperature(72)
nyan humid = Humidity(72)
# temp != humid — the compiler treats them as different types
```

### When to use which?

| Use | When |
|-----|------|
| `breed` | You want a readable alias with zero cost (documentation only) |
| `collar` | You want the compiler to prevent accidental mixing of similar types |

## 11. No Methods or Interfaces

There are no methods and no interfaces: everything is a plain function that
takes the value as its first argument. Writing `groom` (a method) or `pose` (an
interface) is a compile error that says what to write instead.

### A function over the value

```meow
kitty Cat {
  name: string,
  age: int
}

meow show(c Cat) string {
  c.name + " (age " + voice(c.age) + ")"
}
meow is_kitten(c Cat) bool {
  c.age < 1
}

nyan nyantyu = Cat("Nyantyu", 3)
nyan tyako = Cat("Tyako", 0)

nya(show(nyantyu)) # => Nyantyu (age 3)
nya(tyako |=| is_kitten) # => true
```

A `collar` is read with `.value`:

```meow
collar Label = string

meow display(l Label) string {
  "[ " + l.value + " ]"
}

nya(display(Label("important"))) # => [ important ]
```

### A sum kitty for a closed set of cases

Where you would have reached for an interface with a few known implementations,
declare the cases as a sum kitty and take it apart with `peek`:

```meow
kitty Pet {
  Tabby(name: string)
  Hound(name: string)
}

meow speak(p Pet) string {
  peek(p) {
    Tabby(n) => n + " says meow",
    Hound(n) => n + " says woof"
  }
}
```

### The function itself

Where the behaviour is the caller's to choose, take the function as a
parameter:

```meow
meow introduce(c Cat, label paw(Cat) string) string {
  "Meet " + label(c)
}

nya(introduce(nyantyu, show)) # => Meet Nyantyu (age 3)
```

## 12. Standard Library

### Files, HTTP and JSON

Meow has no package of its own for these: Go's are used, with `nab go`, in
`pounce` code. A Go function that can fail gives a `landing[T, string]`, a
`string` goes where Go wants bytes, and the bytes Go hands back are the `string`
they spell.

```meow
nab go "os"
nab go "strings"
nab go "net/http"

# Read a file, and print its lines with a prefix
nyan content = os.read_file("data.txt")?
nya(content)
nyan lines = strings.split(trim(content), "\n")
lines |=| lick(paw(line) { "=> " + line }) |=| nya

# Write one (420 is 0644, the permission bits)
os.write_file("out.txt", "Tama\n", 420)?

# An HTTP GET: a 404 is a response, not a failure
nyan response = http.get("https://httpbin.org/get")?
nya(response.status_code)
```

See [stdlib.md]({{< relref "/doc/stdlib" >}}) for the full API reference.

## 13. Testing

Create a test file with the `_test.nyan` suffix:

```meow
# math_test.nyan
nab "testing"

meow test_addition() {
  expect(1 + 1, 2, "basic addition")
  expect(10 + 20, 30, "larger addition")
}

meow test_division() {
  expect(10 / 2, 5, "basic division")
  nyan result = settle(chew_int("ten"), -1)
  expect(result, -1, "text that is not a number is missed")
}
```

Run tests:

```bash
meow test math_test.nyan
```

Output:

```text
  PASS: test_addition
  PASS: test_division

All 2 tests passed, nya~!
```

### Output Verification Tests

Use the `catwalk_` prefix with `# Output:` blocks:

```meow
meow catwalk_hello() {
  nya("Hello, World!")
}
# Output:
# Hello, World!
```

### Assertions

- `judge(condition)` — assert that a `bool` condition holds
- `expect(actual, expected)` — assert equal
- `refuse(condition)` — assert falsy

See [stdlib.md]({{< relref "/doc/stdlib" >}}) for details.

## 14. Build and Tools

### CLI Commands

```bash
meow run file.nyan              # Run a .nyan file
meow build file.nyan [-o name]  # Build a native binary
meow transpile file.nyan        # Show generated Go code
meow test [files...]            # Run test files
meow fmt [files...]             # Format .nyan files
meow lint [files...]            # Check for style issues
meow version                    # Show version info
meow help [command]             # Show help
```

### Viewing Generated Go Code

Use `transpile` to see what Go code Meow generates:

```bash
meow transpile hello.nyan
```

This is useful for understanding how Meow features map to Go.

## Next Steps

- [Language Reference]({{< relref "/doc/reference" >}}) — Complete keyword and operator reference
- [Language Specification]({{< relref "/doc/spec" >}}) — Formal grammar and semantics
- [Standard Library]({{< relref "/doc/stdlib" >}}) — Full API documentation
- [Effective Meow]({{< relref "/learn/effective-meow" >}}) — Idiomatic patterns and best practices
- [Cookbook]({{< relref "/cookbook" >}}) — Task-based recipes
- [Go Comparison]({{< relref "/learn/go-comparison" >}}) — For Go developers learning Meow
