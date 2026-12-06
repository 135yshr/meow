---
title: "Meow Programming Language Tutorial: Learn .nyan Syntax from Hello World"
description: "Learn the Meow Programming Language step by step — variables, functions, pattern matching, pipes, and error handling with runnable .nyan examples."
weight: 1
---

A step-by-step guide to learning the Meow Programming Language. Each section builds on the previous one and includes runnable `.nyan` examples.

## Prerequisites

- Go 1.27+ installed
- Meow compiler installed (see [Installation]({{< relref "/community/contributing#clone-and-build" >}}))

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

Type annotations help catch errors at compile time and generate faster code. Available types: `int`, `float`, `string`, `bool`, `litter`.

Print multiple values:

```meow
nyan name = "Nyantyu"
nyan age = 3
nya(name, "is", age, "years old")
# => Nyantyu is 3 years old
```

## 3. Functions

Define functions with `meow` and return values with `bring`:

```meow
meow greet(name string) string {
  bring "Hello, " + name + "!"
}

nya(greet("Nyantyu"))   # => Hello, Nyantyu!
nya(greet("Tyako"))     # => Hello, Tyako!
```

Functions can have typed parameters and return types:

```meow
meow add(a int, b int) int {
  bring a + b
}

nya(add(3, 7))   # => 10
```

Go-style grouped types — parameters without a type annotation inherit from the next one:

```meow
meow multiply(a, b int) int {
  bring a * b
}
```

Functions that don't `bring` a value return `()` (unit) implicitly.

## 4. Control Flow

### Conditionals

Use `sniff` for if, `scratch` for else:

```meow
meow check_age(age int) string {
  sniff (age < 1) {
    bring "kitten"
  } scratch sniff (age < 7) {
    bring "adult"
  } scratch {
    bring "senior"
  }
}

nya(check_age(0))    # => kitten
nya(check_age(3))    # => adult
nya(check_age(10))   # => senior
```

### Iteration

Meow has no loops. `each` calls a function on each element of a list, and `range` makes a list of integers from a start up to, but not including, an end:

```meow
prowl(pace(0, 5), paw(i) { nya(i) })
# Output: 0, 1, 2, 3, 4
```

```meow
prowl(pace(1, 6), paw(i) { nya(i) })
# Output: 1, 2, 3, 4, 5
```

**FizzBuzz example:**

```meow
meow fizzbuzz(n int) string {
  sniff (n % 15 == 0) {
    bring "FizzBuzz"
  } scratch sniff (n % 3 == 0) {
    bring "Fizz"
  } scratch sniff (n % 5 == 0) {
    bring "Buzz"
  } scratch {
    bring voice(n)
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
nya(head(nums))     # => Some(1)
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
  bring peek(n) {
    0 => "zero",
    1..10 => "low",
    11..100 => "medium",
    _ => "high"
  }
}

nya(describe(0))     # => zero
nya(describe(5))     # => low
nya(describe(50))    # => medium
nya(describe(999))   # => high
```

Patterns:
- **Literal**: `0`, `"hello"`, `yarn`
- **Range**: `1..10` (inclusive)
- **Wildcard**: `_` (matches anything)
- **List**: `[]`, `[a, b]`, `[a, ..rest]` (a litter taken apart by length; `rest` is the litter of the other elements)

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

There is no built-in error type. Writing `furball`, or `int | furball`, is a compile error that tells you what to write instead.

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

`r ? f` does the same for a `landing` whose error is another type: `half(a, b) ? NotNumber` makes the `tumbled` of the `string` into a `ParseError`. A function that returns a `hunt` uses a plain `?`: a `missed` is passed on as `missed`. The [spec](spec.md#try-expression) lists the forms.

An error from a module has a type of its own, available once you `nab` the module: `file.snoop` gives a `landing[string, FileError]`, and `peek` can tell `NotFound(path)` from `PermissionDenied(path)` and `Failed(path, message)`.

### Mistakes are not errors: `beg` and `vow`

A function can also state what it needs (`beg`) and what it promises (`vow`). A call that breaks one is not an error to handle but a mistake in the program, so nothing catches it: the program stops with a report, in a `Yowl!` rather than a `Hiss!`, and ends with exit status 3.

```meow
meow clamp(x int, lo int, hi int) int
  beg lo <= hi
{
  sniff (x < lo) { bring lo }
  sniff (x > hi) { bring hi }
  bring x
}

nya(clamp(15, 0, 10))   # => 10
nya(clamp(1, 5, 2))
# main.nyan:10:5: Yowl! clamp's beg was ignored: lo <= hi, nya~
#   lo = 5
#   hi = 2
```

The report points at the call, because a `beg` is the caller's to keep. When a value comes from outside, such as a number a user typed, check it and give a `tumbled` where it comes in and let the contract guard what is behind that check. The [spec](spec.md#contracts-or-errors) has a worked example.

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

Use kitty types in functions:

```meow
pounce meow introduce(cat Cat) {
  nya(cat.name + " is " + voice(cat.age) + " years old")
}

introduce(nyantyu)   # => Nyantyu is 3 years old
introduce(tyako)     # => Tyako is 5 years old
```

## 10. Standard Library

### File I/O

```meow
nab "file"

# Read entire file
nyan content = file.snoop("data.txt")?
nya(content)

# Read file line by line
nyan lines = file.stalk("data.txt")?
lines |=| lick(paw(line) { "=> " + line }) |=| nya
```

### HTTP Client

```meow
nab "http"

# GET request
http.pounce("https://httpbin.org/get") |=| nya

# POST with JSON body
http.toss("https://httpbin.org/post", {
  "name": "Nyantyu",
  "age": 3
}) |=| nya

# PUT
http.knead("https://httpbin.org/put", {"name": "Tyako"}) |=| nya

# DELETE
http.swat("https://httpbin.org/delete") |=| nya
```

With custom headers:

```meow
nab "http"
nyan response = http.pounce("https://api.example.com/data", {
  "headers": {
    "Authorization": "Bearer my_token"
  }
})
nya(response)
```

See [Standard Library]({{< relref "/doc/stdlib" >}}) for the full API reference.

## 11. Testing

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
  nyan result = settle(to_int("ten"), -1)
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

- `judge(condition)` — assert truthy
- `expect(actual, expected)` — assert equal
- `refuse(condition)` — assert falsy

See [Standard Library]({{< relref "/doc/stdlib" >}}) for details.

## 12. Build and Tools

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
- [Meow vs Go]({{< relref "/learn/go-comparison" >}}) — For Go developers learning Meow
