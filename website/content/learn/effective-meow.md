---
title: "Effective Meow Programming Language: Idiomatic Patterns and Conventions"
description: "Idiomatic patterns and conventions for writing clean, consistent Meow Programming Language code — naming, placeholders, and .nyan style."
weight: 2
---

Idiomatic patterns and conventions for writing clean, consistent code in the Meow Programming Language.

## Placeholder Names

Every language has its go-to stand-in names — the world at large reaches for
`foo`, `bar`, and `baz`. In Meow, we have our own cast of characters:

| Name | Role |
|------|------|
| **Nyantyu** | The first cat on the scene — your default placeholder |
| **Tyako** | The second — shows up when one name isn't enough |
| **Tyomusuke** | The third — for when the gang's all here |

Use them in examples, tests, and documentation whenever you need throwaway
names. Keeping these consistent makes `.nyan` code feel at home everywhere
in the project.

```nyan
kitty Cat {
  name: string
  age: int
}

nyan nyantyu = Cat("Nyantyu", 3)
nyan tyako = Cat("Tyako", 5)
nyan tyomusuke = Cat("Tyomusuke", 2)

nya(nyantyu)
nya(tyako)
nya(tyomusuke)
```

## Naming Conventions

All user-facing identifiers in Meow use **snake_case**. This is enforced by `meow lint` with the `snake-case` rule.

```meow
# Good
nyan max_value int = 100
meow find_max(nums litter[int]) int { ... }
meow test_basic_pipe() { ... }

# Bad — will trigger lint warning
nyan maxValue int = 100
meow findMax(nums litter[int]) int { ... }
```

- **Variables**: `snake_case` — `my_cat`, `total_count`, `is_valid`
- **Functions**: `snake_case` — `find_max`, `check_age`, `parse_input`
- **Test functions**: `test_` prefix — `test_addition`, `test_error_handling`
- **Catwalk functions**: `catwalk_` prefix — `catwalk_hello`, `catwalk_output`
- **Kitty types**: `PascalCase` — `Cat`, `Point`, `HttpResponse` (they are type names, like Go structs)
- **Keywords**: single lowercase words — `nyan`, `meow`, `sniff`, `paw`

## Type Annotations

Every parameter of a `meow` function has a type, and a function that gives a value says so. Where the signature uses only native types, the compiler writes native Go code instead of boxed `meow.Value` operations.

```meow
# Fully typed — generates native Go arithmetic
meow add(a int, b int) int {
  a + b
}

# A litter keeps the function on the boxed path, whatever else is annotated
meow first_or_zero(xs litter[int]) int {
  settle(head(xs), 0)
}
```

For variables, type annotations are recommended when the type isn't obvious from the initial value:

```meow
# Type is clear from the literal — annotation optional
nyan name = "Nyantyu"
nyan count = 0

# Type clarifies intent
nyan max_retries int = 3
nyan threshold float = 0.95
```

Use Go-style grouped types to reduce repetition:

```meow
# Instead of this
meow distance(x1 int, y1 int, x2 int, y2 int) float { ... }

# Write this
meow distance(x1, y1, x2, y2 int) float { ... }
```

## Everything Is an Expression

A function gives its last expression, so there is nothing to `return`. `sniff`/`scratch` and `peek` are expressions too: give each path its value instead of leaving early.

```meow
# Good — each path gives its value
meow sign(n int) string {
  sniff (n < 0) { "negative" } scratch sniff (n == 0) { "zero" } scratch { "positive" }
}
```

`bring`, meow's return statement, was removed: writing it is a compile error, and `meow fmt` rewrites old sources to the form above where it can. For an early exit, use `sniff`/`scratch` or `peek`, or `?`.

A value nobody uses is a compile error, so a value you compute for its own sake is discarded on purpose with `nyan _ = ...`:

```meow
pounce meow note(n int) int {
  nya("noted", n)
  n
}

nyan _ = note(1)   # run for the effect; the number it gives back is not wanted
```

## Keep Functions Pure

A function can only compute until it is marked `pounce`. Keep the `pounce` functions at the edge of a program (reading input, printing, calling Go) and the logic in pure functions behind them. A pure function can be tested on generated inputs, has a contract that `meow verify` can prove, and can be called from anywhere.

```meow
# Pure: gives the same answer for the same input
meow total(prices litter[int]) int {
  curl(prices, 0, paw(acc, p) { acc + p })
}

# Effect: says so, and only another effect function can call it
pounce meow report(prices litter[int]) {
  nya("total:", total(prices))
}
```

## Immutable Data

Nothing is reassigned, so there is no counter to bump: fold with `curl`, map with `lick`, or recurse (a function whose last act is to call itself runs as a loop). To change a record, copy it with the field replaced:

```meow
kitty User {
  name: string
  age: int
}

meow birthday(u User) User {
  { u | age: u.age + 1 }
}
```

```meow
# Good — a fold, or a tail call
meow sum_to(n int, acc int) int {
  sniff (n == 0) { acc } scratch { sum_to(n - 1, acc + n) }
}
```

## Error Handling Patterns

A function that can fail says so in its signature with a `landing[T, E]` (`landed(v)` or `tumbled(e)`), or a `hunt[T]` (`caught(v)` or `missed`) when there is nothing to say about why. `landing` is the only way a function fails: there is no built-in error type and nothing to throw. A call of one is a value that holds the result or the failure. Handle it where you use it.

### Say how it can fail with a type of your own

`E` is a `string` for a message, or a `kitty` with a variant for each way the call can go wrong. A variant makes the handler's job visible, and `peek` has to cover each one:

```meow
kitty LoadError {
  BadPort(text: string)
  PortRange(port: int)
}

meow load_port(text string) landing[int, LoadError] {
  nyan port = chew_int(text) ? paw() { BadPort(text) }
  sniff (port < 1 || port > 65535) { tumbled(PortRange(port)) } scratch { landed(port) }
}
```

### `?` — Use to pass the failure on

Best when the caller is the one who can do something about it. The function stops at the first failure and gives it back:

```meow
meow load_two(a string, b string) landing[int, LoadError] {
  nyan x = load_port(a)?
  nyan y = load_port(b)?
  landed(x + y)
}
```

At the top of a program, a `?` that meets a failure ends the program with exit status 1 and says why.

There are four forms. `r?` passes a `landing` on as it is. `r ? f` maps its error with `f` (a lambda, a function name or a constructor) and passes that on: use it when the error type of `r` is not the one the function declares. `o ? f` does the same for a `hunt`, which holds no error, so `f` takes no arguments (as `chew_int(text) ? paw() { BadPort(text) }` above). `o?` on a `hunt` is for a function that itself returns a `hunt`.

### `settle` — Use for recovery with a default value

Best when you have a sensible fallback:

```meow
nyan config = settle(os.read_file("config.txt"), "default config")
nyan port = settle(chew_int(port_str), 8080)
```

### `peek` — Use when you need to inspect the error

```meow
nyan status = peek(http.get(url)) {
  landed(resp) => voice(resp.status_code),
  tumbled(err) => {
    nya("Request failed:", err)
    "{}"
  }
}
```

### Collect every error

`?` stops at the first failure. To report all of them, look at the results together: a `peek` over a tuple of results has an arm for each combination, and `sift` splits a litter of results of any length into its values and its errors:

```meow
nyan (names, problems) = sift(lick(inputs, parse_name))
```

### Go's errors

A Go function whose last result is an `error` gives a `landing[T, string]` that holds `err.Error()`. Use it like any other:

```meow
pounce meow read_config(path string) landing[string, string] {
  os.read_file(path)
}
```

What is not an error is a mistake in the program: a division by zero, an index out of range, a builtin used wrongly. Those are defects, and nothing handles them (see below).

## Pipe Operator Idioms

The pipe `|=|` makes data transformation chains readable. Use it to express left-to-right data flow:

### List processing chains

```meow
nyan result = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
  |=| picky(paw(x) { x % 2 == 0 })
  |=| lick(paw(x) { x * x })
  |=| curl(0, paw(acc, x) { acc + x })

nya(result)   # => 220 (sum of squares of even numbers)
```

### File processing with pipe

```meow
nab go "os"

shred(os.read_file("input.txt")?, "\n")
  |=| picky(paw(line) { len(line) > 0 })
  |=| lick(paw(line) { "=> " + line })
  |=| nya
```

### Print with pipe

`nya` works naturally at the end of a pipe:

```meow
[1, 2, 3] |=| lick(paw(x) { x * 2 }) |=| nya
# => [2, 4, 6]
```

## Pattern Matching Best Practices

### Always include a wildcard

Every `peek` has to cover every value it is given, so one over an `int` or a `string` needs a `_` wildcard arm as the last case:

```meow
# Good
nyan label = peek(score) {
  0 => "zero",
  1..50 => "low",
  51..100 => "high",
  _ => "unknown"
}

# Does not compile — peek does not cover every int; add a _ arm
nyan label = peek(score) {
  0 => "zero",
  1..50 => "low"
}
```

### Use ranges for numeric classification

```meow
meow grade(score int) string {
  peek(score) {
    0..59 => "F",
    60..69 => "D",
    70..79 => "C",
    80..89 => "B",
    90..100 => "A",
    _ => "invalid"
  }
}
```

## Kitty Design Patterns

### Use typed fields

Always annotate kitty fields with types:

```meow
kitty Cat {
  name: string
  age: int
}
```

### Constructor pattern

Kitty types get an automatic constructor. Pass field values in order:

```meow
nyan nyantyu = Cat("Nyantyu", 3)
```

### Using kitty with functions

```meow
kitty Rectangle {
  width: float
  height: float
}

meow area(rect Rectangle) float {
  fluff(rect.width) * fluff(rect.height)
}

pounce meow describe(rect Rectangle) {
  nya(voice(rect.width) + "x" + voice(rect.height) + " = " + voice(area(rect)))
}

nyan r = Rectangle(4.0, 5.0)
describe(r) # => 4x5 = 20
```

## Type Alias and Newtype Patterns

### Use `breed` for domain vocabulary

`breed` makes code self-documenting without runtime cost. Use it to name domain concepts:

```meow
breed Meters = float
breed Seconds = float
breed MetersPerSecond = float

meow speed(distance Meters, time Seconds) MetersPerSecond {
  distance / time
}
```

Since `breed` is transparent, you can still pass plain `float` values where `Meters` is expected.

### Use `collar` to prevent mix-ups

When two values share the same underlying type but must never be confused, use `collar`:

```meow
collar UserId = int
collar ProductId = int

meow fetch_user(id UserId) { ... }

nyan user_id = UserId(42)
nyan product_id = ProductId(99)

fetch_user(user_id)       # correct
# fetch_user(product_id)  # type error — ProductId is not UserId
```

### Naming conventions for type declarations

- **breed/collar names**: `PascalCase` — `UserId`, `Nickname`, `Temperature` (like `kitty` types)
- **breed** for readable aliases: `breed Meters = float`
- **collar** for type-safe wrappers: `collar UserId = int`

### Unwrapping collar values

Access the inner value with `.value`:

```meow
collar Email = string
nyan email = Email("nyantyu@meow.cat")

# Use .value when you need the raw value
nya("Contact: " + email.value)
```

## Contracts

### Say what a function needs and promises

When a function has a rule worth stating once, put it between the signature and the body: `beg` for what the caller must give, `vow` for what the function guarantees. Inside a `vow`, `prey` is the value returned.

```meow
meow clamp(x int, lo int, hi int) int
  beg lo <= hi
  vow prey >= lo
  vow prey <= hi
{
  sniff (x < lo) { lo } scratch sniff (x > hi) { hi } scratch { x }
}
```

Every clause is checked each time the function runs, and a violation is a defect, not an error: nothing handles it, and the program stops with a report and exit status 3, `Yowl! clamp's beg was ignored: lo <= hi, nya~`, after the position of the call that broke it. (`Yowl!` is the cry of a defect where `Hiss!` is the cry of an error.) Write one clause per rule, so the message names the rule that broke.

### Let the tools use the contract

| You want | Run | What it does |
|----------|-----|--------------|
| A check on every call | `meow run` | A clause that does not hold ends the program with a report and status 3 |
| A check on many inputs | `meow test` | Tries the `vow` of each pure function (one not marked `pounce`) in the file under test that has at least one parameter, all of types that can be generated, on generated inputs, with no property to write. Other functions are skipped without a message |
| A proof for all inputs | `meow verify` | z3 shows that no input satisfies every `beg` and still breaks a `vow` (integers and bools; a function it cannot read is `skipped`) |
| A proof by hand | `meow export lean` | Writes the function and each `vow` as a Lean theorem, to prove in Lean. A function Lean cannot say, such as one that uses a `litter`, a list pattern or a tuple, is skipped, and so is one marked `pounce`, each reported on standard error |

A contract is only tried and proved on a pure function, which is any function not marked `pounce`. A clause is a pure place: it may call any function that has no side effects, and nothing that has them, whether it names the function or reaches it through a variable whose type says it has effects.

### Check outside input with an error, not a contract

A contract is for what is true of a correct program. What a user typed, a file held or a server answered can be wrong in a correct program, and nothing can catch a broken contract, so it must not be left to one. Check it where it comes in, as an error, and let the contract guard what is behind the check:

```meow
meow clamp_input(x int, lo int, hi int) landing[int, string] {
  sniff (lo > hi) { tumbled("lo is above hi") } scratch {
    landed(clamp(x, lo, hi)) # clamp has beg lo <= hi
  }
}
```

A test looks at a violation with `betray(paw() { clamp(1, 5, 2) })`, which passes when the call breaks a contract and returns the report.

### Keep a contract smaller than the body

A `vow` that repeats the body proves nothing: `vow prey == x + 1` on a function that returns `x + 1` cannot fail. State what is true of the result whichever way it was worked out (`prey >= 0`, `len(prey) == len(xs)`), and keep `beg` for what the function really cannot do without. See [`examples/contract.nyan`](https://github.com/135yshr/meow/blob/main/examples/contract.nyan).

## Testing Patterns

### `test_` vs `catwalk_`

Use `test_` for logic assertions, `catwalk_` for output verification:

```meow
# test_ — checks return values and conditions
meow test_addition() {
  expect(1 + 1, 2)
  judge(10 > 5)
}

# catwalk_ — checks printed output
meow catwalk_greeting() {
  nya("Hello, World!")
  # Output:
  # Hello, World!
}
```

### Test organization

Group related assertions in a single test function:

```meow
meow test_string_operations() {
  expect(len("hello"), 5, "length")
  expect("a" + "b", "ab", "concatenation")
  judge("hello" == "hello", "equality")
  refuse("hello" == "world", "inequality")
}
```

### Testing error conditions

A failure is a value, so a test takes it apart like any other:

```meow
meow test_division_by_zero() {
  nyan why = peek(divide(10, 0)) { landed(n) => "no failure", tumbled(e) => e }
  expect(why, "division by zero", "should be a failure")
}
```

### `test_`, `prop_` or `fuzz_`?

| Use | When | Run by |
|-----|------|--------|
| `test_` | You know the input and the answer: one example, one edge case. | `meow test` |
| `prop_` | You know a rule that holds for every input (`(a < b) == (b > a)`, `len(reverse(xs)) == len(xs)`). The runner finds an input that breaks it and shrinks it to a small one. | `meow test` |
| `fuzz_` | You want Go's coverage-guided fuzzer to hunt for a crash on a long run. | `meow test -fuzz <file>` (with no file it runs only the files named `fuzz_*.nyan`) |

Start with `test_` for the cases you can name, add a `prop_` for each rule, and keep `fuzz_` for a function that parses something. A `prop_` run is fast and repeatable (`-seed`), so it belongs in every run of the tests.

```meow
meow prop_order_is_symmetric(a int, b int) {
  judge((a < b) == (b > a))
}
```

Every parameter needs a type annotation: `int`, `uint`, `float`, `bool`, `string` or `litter[T]`, where `T` is any of these (a `litter` of `basket`s or tuples cannot be generated). A test function states no return type, not even `unit`: that is a compile error, and the test says what it checks with `judge`. `seed(...)` written first in the body adds an example that runs before the generated ones: one value per parameter, of exactly that parameter's type (`seed(3, 4)` for two `int`s; a `uint` takes `7u`, a `float` takes `7.0`, and they are never mixed).

```meow
meow prop_order_is_symmetric(a int, b int) {
  seed(3, 4)
  judge((a < b) == (b > a))
}
```

Run it with `meow test`; a failure prints the smallest input found, the original, and a seed to replay with: add `-seed 42` to the same `meow test` command, keeping the test file or pattern you gave it.

### Fuzz testing

Functions with `fuzz_` prefix are run by `meow test -fuzz` on generated inputs. Every parameter is an `int`, `uint`, `float`, `string` or `bool` (no `litter`). `seed(...)` adds fixed inputs to that run, and does nothing outside it. A fuzz seed must be a literal (`seed(0)`, `seed(-7)`, not `seed(1 + 2)`), and has exactly its parameter's type:

```meow
meow fuzz_addition(a int, b int) {
  seed(0, 0)
  nyan result = a + b
  judge(result - a == b, "addition identity")
}
```

Run with: `meow test -fuzz fuzz_file.nyan`

## Code Organization

### One concept per file

Keep `.nyan` files focused on a single module or concept:

```mermaid
flowchart LR
    subgraph project["project/"]
        main["main.nyan — Entry point"]
        math["math.nyan — Math utilities"]
        math_test["math_test.nyan — Tests for math"]
        http_client["http_client.nyan — HTTP operations"]
    end
```

### Use `nab` for packages, and `nab go` for Go's

Declare imports at the top of the file:

```meow
nab "env"
nab go "os"
nab go "net/http"

# ... rest of code
```

### Keep functions small

Prefer many small, focused functions over large monolithic ones. Use descriptive names:

```meow
# Good
meow is_even(n int) bool { n % 2 == 0 }
meow square(n int) int { n * n }

nyan result = [1, 2, 3, 4, 5]
  |=| picky(is_even)
  |=| lick(square)

# Less readable
nyan evens = picky([1, 2, 3, 4, 5], paw(x) { x % 2 == 0 })
nyan squares = lick(evens, paw(x) { x * x })
```

## Formatting

Use `meow fmt` to auto-format your code:

```bash
meow fmt my_file.nyan
meow fmt .        # format all .nyan files in current directory
```

## Linting

Use `meow lint` to check for style issues:

```bash
meow lint my_file.nyan
meow lint .       # lint all .nyan files
```

Current lint rules:
- `snake-case` — identifiers must be snake_case
- `unused-var` — a binding that is declared and never read
- `unreachable-arm` — an arm of a `peek` that the arms before it already cover
- `empty-block` — a function or `sniff` body with nothing in it
- `shadows-builtin` — a binding or parameter that takes a
  builtin's name, or the name of a `kitty` or `collar` constructor. Doing so is
  legal and silent — the name reaches the binding from then on — so the warning
  is where the name is taken
