# Whisker Standard Library Reference

Whisker shares Meow's runtime, so every built-in function and package is the
same function a Meow program calls. Built-in functions are written under
Whisker's own names; packages and their members keep the names they have in
Meow. Where a description here is brief, the [Meow standard library
reference](../stdlib.md) has the whole of it under the Meow name given in each
heading.

Values print as they do in Meow: `nil` prints as `catnap`, and an error prints
its `Hiss! … nya~` message.

## Built-in Functions (no `import` required)

Built-in functions are [predeclared](spec.md#predeclared-identifiers): a
program may bind any of their names again, and the binding hides the builtin
for the rest of its scope.

### Output and errors

#### `print(args...)` — Meow `nya`

Print the values, separated by spaces, followed by a newline.

```whisker
print("Hello", 42, true)   // Hello 42 true
```

#### `fail(args...)` — Meow `hiss`

Raise an error with the given message. It fails the expression it is in, which
`recover` can catch.

```whisker
fn divide(a int, b int) int {
  if b == 0 {
    fail("division by zero")
  }
  return a / b
}
print(recover(divide(1, 0), -1))   // -1
```

#### `try(fn)` — Meow `gag`

Call a function of no arguments. If it fails, answer with the error instead of
failing.

```whisker
let result = try(fn() { divide(10, 0) })
print(is_error(result))     // true
```

#### `is_error(v)` — Meow `is_furball`

Report whether a value is an error.

#### `exit([status])` — Meow `scram`

End the program with the given status, 0 to 255; 0 when none is given. A status
outside that range is an error rather than an exit.

### Lists

| Function | Meow | Meaning |
|----------|------|---------|
| `len(v)` | `len` | Length of a list, string or dict |
| `head(list)` | `head` | First element |
| `tail(list)` | `tail` | Everything after the first element |
| `append(list, value)` | `append` | A new list with `value` added at the end |
| `map(list, fn)` | `lick` | A new list of `fn` applied to each element |
| `filter(list, fn)` | `picky` | The elements for which `fn` is true |
| `reduce(list, init, fn)` | `curl` | Fold the list into one value, from `init` |
| `sort(list)` | `sort` | A sorted copy |
| `reverse(list)` | `reverse` | A reversed copy |

```whisker
let nums = [1, 2, 3, 4, 5]
print(map(nums, fn(x) { x * 2 }))                  // [2, 4, 6, 8, 10]
print(filter(nums, fn(x) { x % 2 == 0 }))          // [2, 4]
print(reduce(nums, 0, fn(acc, x) { acc + x }))     // 15
print(nums |> map(fn(x) { x * x }) |> reverse)     // [25, 16, 9, 4, 1]
```

### Strings

| Function | Meow | Meaning |
|----------|------|---------|
| `upper(s)` / `lower(s)` | same | Change case |
| `trim(s)` | `trim` | Strip leading and trailing whitespace |
| `replace(s, old, new)` | `replace` | Replace every `old` with `new` |
| `pad(s, width)` | `pad` | Pad with spaces to `width` characters: on the right, or on the left when `width` is negative |
| `contains(s, sub)` | `whiff` | Whether `s` contains `sub` |
| `index_of(s, sub)` | `track` | Character offset of `sub` in `s`, or `-1` |
| `split(s, sep)` | `shred` | Split `s` around `sep`; `""` splits into characters |
| `join(list, sep)` | `tangle` | Join a list of strings with `sep` |
| `slice(s, start, end)` | `nibble` | Characters `start` up to `end`; negative counts from the end |

Positions count characters, not bytes.

```whisker
print(contains("hello,world", "world"))   // true
print(index_of("hello,world", "world"))   // 6
print(split("a,b,c", ","))                // [a, b, c]
print(join(["a", "b", "c"], "-"))         // a-b-c
print(slice("hello,world", -5, 11))       // world
```

### Conversions

| Function | Meaning |
|----------|---------|
| `int(v)` | An int from a number or a numeric string |
| `float(v)` | A float from a number or a numeric string |
| `string(v)` | The value as it prints; a non-empty list of bytes becomes its text again |
| `to_bytes(s)` | The bytes of a string |
| `to_runes(s)` | The characters of a string |
| `round(x, places)` | `x` rounded to `places` decimal places |

Every conversion is the target type's name, as
[the specification](spec.md#conversions) describes: `int(x)`, `float(x)`,
`string(x)`, and the sized types `uint8(x)`, `int64(x)`, `float32(x)`. A
numeric type reads a string as a number, and text that is not one is an
error, which `recover` catches.

```whisker
print(int("42") + 1)              // 43
print(recover(int("forty"), 0))   // 0
print(string(7) + " lives")       // 7 lives
let big = 300
print(uint8(big))                 // 44
```

### Tests

| Function | Meow | Meaning |
|----------|------|---------|
| `assert(cond [, msg])` | `judge` | Fails unless `cond` holds |
| `assert_eq(got, want [, msg])` | `expect` | Fails unless `got` and `want` print the same (it compares printed forms, so `assert_eq([1], "[1]")` holds) |
| `assert_not(cond [, msg])` | `refuse` | Fails if `cond` holds |
| `seed(values...)` | `seed` | One entry of a fuzz corpus, or one example of a `prop_` function |

An assertion that holds answers with `nil`; one that fails answers with an
error, which fails the enclosing test under `whisker test` and can be caught
with `recover` anywhere else.

```whisker
fn test_add() {
  assert_eq(1 + 2, 3, "one and two")
}

fn prop_add_commutative(a int, b int) {
  seed(3, 4)
  assert(a + b == b + a)
}
```

A `prop_` function is a property: it runs on 100 generated inputs, and an
unhandled error fails it. Every parameter needs a type annotation (`int`,
`float`, `bool`, `string` or `list`) and there must be at least one. A failure
prints the shrunk input, the original and the seed; `whisker test -seed <n>`
replays it, `-prop-count <n>` changes the number of inputs. A `seed(...)` example
is worked out before the body runs, so it may not use a parameter or a name the
body binds at its top level.

## Packages

A package is imported by name, and its members keep their Meow names.

```whisker
import "file"
let lines = file.stalk("data.txt")
```

| Package | Members |
|---------|---------|
| `file` | `file.snoop(path)` reads a whole file; `file.stalk(path)` reads its lines |
| `http` | `http.pounce(url)` GET, `http.toss(url, body)` POST, `http.knead(url, body)` PUT, `http.swat(url)` DELETE, `http.prowl(url)` OPTIONS, `http.chase(method, url, ...)` any method with the whole response |
| `env` | `env.hunt(name [, fallback])` reads a variable, `env.sniffed(name)` whether one is set, `env.haul()` the program's arguments, `env.prowl()` every variable's name |
| `clock` | `clock.now()` seconds, `clock.nanos()` nanoseconds, `clock.stamp()` RFC 3339 UTC, `clock.nap(ms)` pause |
| `random` | `random.roll(n)` an int in `[0, n)`, `random.drift()` a float in `[0, 1)`, `random.pick(list)` an element, `random.tuft(n)` `n` random bytes as hex |
| `json` | `json.unravel(text)` reads JSON, `json.wind(value)` writes it |
| `testing` | `testing.judge`, `testing.expect`, `testing.refuse` (the assertions above), `testing.run`, `testing.catwalk`, `testing.report` |

The options, results and failures of each member are those in the
[Meow standard library reference](../stdlib.md).

A Go package is imported with `import go "path"`, and is read as Meow reads
one: see [Importing a Go package](../spec.md#importing-a-go-package).
