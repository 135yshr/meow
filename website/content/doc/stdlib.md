---
title: "Meow Programming Language Standard Library"
description: "Reference for built-in functions and standard library packages in the Meow Programming Language — file I/O, HTTP, conversions, and more."
weight: 2
---

This document describes all built-in functions and standard library packages available in the Meow Programming Language.

## Built-in Functions (no `nab` required)

These functions are available globally in every `.nyan` program.

### `nya(args...)`

Print values to standard output, separated by spaces, followed by a newline.

```meow
nya("Hello", "World")   # => Hello World
nya(42)                  # => 42
nya([1, 2, 3])           # => [1, 2, 3]
```

Returns `()`.

### `hiss(args...)`

Make an error. Arguments are joined with spaces and prefixed with `"Hiss! "`. It makes the error and gives it back as a value; it does not fail anything by itself, so `bring hiss(...)` is how a function fails.

```meow
meow check(x int) int | furball {
  sniff (x < 0) { hiss("bad value:", x) } scratch {
    x
  }
}

nya(check(-3) ~> err { to_string(err) })
# => Hiss! bad value: -3
```

Calling `hiss` alone as a statement is a compile error, since its result would be thrown away. A function that declares a return type and makes an error must declare `| furball` after it (see [Error Model](spec.md#error-model)).

With exactly one argument whose value is of a type the program defined (a variant of a sum kitty, a kitty, or a collar), `hiss(V)` makes an error that carries `V`, and `peek` takes it apart with constructor patterns. The error prints as `Hiss! ` followed by `V` written out with its type's name and its fields, a string in quotes: `BadDigit("x")` for a variant, `P{line: 3, col: 7}` for a kitty, `Code(404)` for a collar. With two or more arguments, or arguments that are only strings, numbers and the like, it is a message as above, and `peek` sends it to the `_` arm.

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

nya(parse("x") ~> err {
  peek(err) { BadDigit(c) => len(c), _ => 0 }
}) # => 1
nya(parse("x") ~> err { to_string(err) }) # => Hiss! BadDigit("x")
```

To pass an error on, write `?` after the call that made it (see [Try Expression](spec.md#try-expression)); to turn it into a value, write `~>` (see [Catch Expression](spec.md#catch-expression)). `err.mew()` gives the text of an error, as `to_string(err)` does.

### `scram([status])`

End the program with the given status.

- **status** (int, optional): 0 to 255. Omitted means 0.
- **Never returns** when given a status a process can report.
- **A defect**: If `status` is not an int, or is outside 0 to 255. There is nothing to end on such a status, and a program that asked for one has made a mistake, so it ends with exit status 3 and a report that names the status (see [Defects](spec.md#defects)).

A status is how a program tells the shell, cron job or CI step that started it
what it found. Without one, a check that saw an endpoint go down could only say
so in words that nothing downstream reads.

```meow
sniff (down > 0) {
  nya(to_string(down) + " endpoint(s) down")
  scram(1)
}
scram()          # the same as scram(0): finished, nothing wrong
```

A status outside 0 to 255 is refused rather than wrapped. Were it wrapped, a
shell would see only the low eight bits, and `scram(256)` would arrive as 0 — a
program asking to fail would be read as having succeeded.

On a status a process can report, nothing after `scram` runs: the program is
over. As with `hiss`, a typed function that ends in `scram` still needs a
`bring` after it, since the checker reads the function as having a path with no
return.

In the playground there is no process to end, so the run simply stops where
`scram` was called and keeps whatever it printed on the way.

### `len(v)`

Return the length of a string (byte count), litter (element count) or basket
(entry count).

```meow
nya(len("hello"))            # => 5
nya(len([1, 2, 3]))          # => 3
nya(len({"a": 1, "b": 2}))   # => 2
```

Anything else is a defect.

### `head(list)`

Return the first element of a list as an `Option`: `Some(first)`, or `None`
for an empty list. `Option` is predeclared (see the [spec](spec.md#prelude)).

```meow
nya(head([10, 20, 30]))   # => Some(10)
nya(head([]))             # => None
nya(peek(head([10, 20])) { Some(x) => x, None => 0 })   # => 10
```

An empty list gives `None`; it does not panic.

### `find(list, fn)`

Return the first element for which `fn` answers `yarn`, as an `Option`:
`Some(element)`, or `None` when there is none. `fn` answers a `bool`; any other
answer is a defect, and a `fn` that may fail is a compile error.

```meow
nya(find([1, 3, 4, 6], paw(x) { x % 2 == 0 }))   # => Some(4)
nya(find([1, 3], paw(x) { x % 2 == 0 }))         # => None
```

### `get(basket, key)`

Return the value under `key` as an `Option`: `Some(value)`, or `None` when the
key is not there. Indexing a key that is not there, `m["key"]`, is a defect, so
`get` is how a program asks.

```meow
nyan m = {"a": 1}
nya(get(m, "a"))   # => Some(1)
nya(get(m, "b"))   # => None
```

### `unwrap_or(option, default)`

Return the value inside `Some(value)`, or `default` for `None`. Anything that
is not an `Option` is a defect. The result has the type the `Option` holds.

```meow
nya(unwrap_or(head([10, 20]), 0))   # => 10
nya(unwrap_or(head([]), 0))         # => 0
```

### `tail(list)`

Return a new list containing all elements except the first.

```meow
nya(tail([10, 20, 30]))   # => [20, 30]
nya(tail([]))             # => []
```

A list with one element or none gives `[]`; it does not panic.

### `append(list, value)`

Return a new list with `value` appended to the end.

```meow
nyan nums = [1, 2, 3]
nya(append(nums, 4))   # => [1, 2, 3, 4]
```

### `lick(list, fn)`

Map: apply `fn` to each element and return a new list of results.

```meow
nyan doubled = lick([1, 2, 3], paw(x) { x * 2 })
nya(doubled)   # => [2, 4, 6]
```

### `picky(list, fn)`

Filter: return a new list containing only elements where `fn` returns `yarn`. `fn` answers a `bool`; any other answer is a defect.

```meow
nyan evens = picky([1, 2, 3, 4, 5], paw(x) { x % 2 == 0 })
nya(evens)   # => [2, 4]
```

### `curl(list, init, fn)`

Reduce: fold the list into a single value using an accumulator.

```meow
nyan sum = curl([1, 2, 3, 4, 5], 0, paw(acc, x) { acc + x })
nya(sum)   # => 15
```

`fn` receives two arguments: the accumulator and the current element.

### `range(start, end)`

The integers from `start` up to, but not including, `end`. Empty when `end` is not above `start`; a defect when either is not an Int.

```meow
nya(range(0, 4))   # => [0, 1, 2, 3]
```

### `each(list, fn)`

Call `fn` on every element, in order, for what it does (printing, for example). It is the one iteration builtin that has side effects, so it is called from a function marked `pounce`, the top level or a test, and it gives back `()`. `lick`, `picky`, `curl` and `flat_map` take the effect of the function they are given.

```meow
each(range(0, 3), paw(i) { nya(i) })
```

### `flat_map(list, fn)`

Map, then join: `fn` must answer a list for each element, and the lists are concatenated in order. A defect when `fn` answers anything else.

```meow
nya(flat_map([1, 2], paw(x) { [x, x * 10] }))   # => [1, 10, 2, 20]
```

### `keys(dict)`

The keys of a `basket`, sorted, so that a walk over them gives the same order on every run.

```meow
each(keys({"b": 2, "a": 1}), paw(k) { nya(k) })   # a, b
```

### `to_int(v)`

Convert a value to an integer.

- `int` → returns as-is
- `float` → truncates to int
- `bool` → `yarn` is `1`, `hairball` is `0`
- `string` → reads a whole number out of it, ignoring surrounding space; this is a result, since the text may not be one (see below)
- Other types → a defect

```meow
nya(to_int(3.7))      # => 3
nya(to_int(yarn))     # => 1
nya(to_int("42")?)    # => 42
```

Everything a program takes from outside itself — the environment, a file, an
HTTP body — arrives as text, so reading a string is how a number gets in:

```meow
nab "env"
nyan budget = to_int(env.hunt("BUDGET_MS", "15000"))?
```

Text that does not spell a number is a failure rather than a wrong answer, so
a conversion of text is a result: pass it on with `?` or turn it into a value
with `~>`. A conversion of something known to be a number, `to_int(3.7)`, cannot
fail and is not a result.

```meow
nya(to_int("forty two") ~> 0)   # => 0
```

### `to_float(v)`

Convert a value to a float.

- `float` → returns as-is
- `int` → widens to float
- `string` → reads a decimal number out of it, ignoring surrounding space; a result, as for `to_int`
- Other types → a defect

```meow
nya(to_float(42))       # => 42
nya(to_float("3.5")?)   # => 3.5
```

As with `to_int`, unreadable text is a failure to handle. So is text that is not a plain decimal number (`"NaN"`, `"Inf"`, `"0x1p3"`).

### `to_string(v)`

Convert any value to its string representation.

A non-empty list made by `to_bytes` (or read from a Go `[]byte`) is reassembled
into the original string, so `to_string` inverts `to_bytes`. Any other list
yields its display form, and an empty list is ambiguous rather than empty text,
so `to_string(to_bytes(""))` is `"[]"` rather than `""`.

```meow
nya(to_string(42))          # => 42
nya(to_string([1, 2, 3]))   # => [1, 2, 3]

nya(to_string(to_bytes("hello")))   # => hello
```

### `to_bytes(s)`

Convert a string to a list of its UTF-8 bytes.

- **s** (string): The string to convert.
- **Returns**: A list of ints from 0 to 255.
- **A defect**: If the argument is not a string.

The elements are plain ints: there is no byte type. The list itself remembers
that it was made from bytes, which is what lets `to_string` reassemble it, so a
list you write out yourself, such as `[65]`, prints as `[65]` while
`to_bytes("A")` round-trips back to `"A"`. A list made from it by another
function (`tail`, `lick`, ...) is an ordinary list of ints.

```meow
nya(to_bytes("ABC"))    # => [65, 66, 67]
nya(to_bytes("あ"))     # => [227, 129, 130]
nya(to_bytes(""))       # => []
```

### `to_runes(s)`

Convert a string to a list of single-character strings, split on characters
rather than bytes.

- **s** (string): The string to convert.
- **Returns**: A list of one-character strings.
- **A defect**: If the argument is not a string.

To go back the other way, join the list with `tangle(runes, "")`.

```meow
nya(to_runes("ABC"))              # => [A, B, C]
nya(to_runes("にゃん"))            # => [に, ゃ, ん]
nya(tangle(to_runes("にゃん"), ""))  # => にゃん
```

### `upper(s)` / `lower(s)`

Return the string with every letter in upper or lower case.

```meow
nya(upper("cat"))   # => CAT
nya(lower("CAT"))   # => cat
```

### `trim(s)`

Return the string without leading or trailing whitespace.

A line read from a file, or an environment variable, carries surrounding space,
and comparing against it without trimming answers no for a reason nothing in
the source shows.

```meow
nya("[" + trim("  cat  ") + "]")   # => [cat]
```

### `replace(s, old, new)`

Return the string with **every** occurrence of `old` replaced by `new`.

An empty `old` is a defect: it would insert the replacement between every
character, which is never the intent.

```meow
nya(replace("a-b-c", "-", "+"))   # => a+b+c
```

### `pad(s, width)`

Return the string widened to `width` characters with spaces.

A positive width pads on the right, lining a column up on its left edge; a
negative one pads on the left, which is what a column of numbers wants. A
string already that wide is returned whole rather than cut — losing text to make
a table line up is the worse trade. Width is counted in characters, as `nibble`
and `track` are.

```meow
nya("[" + pad("ab", 5) + "]")       # => [ab   ]
nya("[" + pad("ab", 0 - 5) + "]")   # => [   ab]
```

### `sort(list)`

Return a litter with its elements in ascending order. The litter passed in is
left alone.

A litter holding more than one kind of value is a defect rather than an
arbitrary order: there is no answer to "is `1` before `"a"`", and inventing one
would put a program's output at the mercy of which happened to come first.

```meow
nya(sort([3, 1, 2]))              # => [1, 2, 3]
nya(sort(["pear", "apple"]))      # => [apple, pear]
```

### `reverse(list)`

Return a litter with its elements in the opposite order. The litter passed in is
left alone.

```meow
nya(reverse([1, 2, 3]))   # => [3, 2, 1]
```

### `round(x, places)`

Return the number rounded to the given number of decimal places, 0 to 15.

Rounding is half away from zero, the arithmetic convention, rather than Go's
half-to-even — a reader expects `2.5` to print as `3`. An `int` is already
rounded and comes back as one, so it does not start printing as `42.0`.

```meow
nya(round(3.14159, 2))   # => 3.14
nya(round(2.5, 0))       # => 3
```

### `whiff(s, sub)`

Report whether `s` contains `sub`.

- **Returns**: `yarn` or `hairball`.
- **A defect**: If either argument is not a string.

```meow
nya(whiff("hello,world", "world"))   # => true
nya(whiff("hello,world", "dog"))     # => false
```

### `track(s, sub)`

Find the character offset of the first occurrence of `sub` in `s`. Offsets count
characters (Unicode code points), not bytes, so they line up with `nibble`.

- **Returns**: The offset, or `-1` when `sub` does not occur.
- **A defect**: If either argument is not a string.

```meow
nya(track("hello,world", "world"))   # => 6
nya(track("hello,world", "dog"))     # => -1
nya(track("にゃんこ", "こ"))          # => 3
```

### `shred(s, sep)`

Split `s` around each occurrence of `sep`.

- **Returns**: A litter of strings. An empty `sep` splits `s` into its
  individual characters.
- **A defect**: If either argument is not a string.

```meow
nya(shred("a,b,c", ","))    # => [a, b, c]
nya(shred("abc", ""))       # => [a, b, c]
nya(shred("abc", ","))      # => [abc]
```

### `tangle(list, sep)`

Join a litter of strings into one, separated by `sep`. The inverse of `shred`.

- **Returns**: The joined string.
- **A defect**: If `list` is not a litter, or holds a non-string.

```meow
nya(tangle(["a", "b", "c"], ","))       # => a,b,c
nya(tangle(shred("a,b,c", ","), " / "))  # => a / b / c
```

### `nibble(s, start, end)`

Take the piece of `s` from `start` up to but not including `end`.

Positions count characters, not bytes, so multi-byte text behaves the way it
reads. A negative position counts back from the end, positions are clamped to
the bounds of `s`, and an inverted range yields `""`.

- **Returns**: The substring.
- **A defect**: If `s` is not a string, or a position is not an int.

```meow
nya(nibble("hello,world", 0, 5))    # => hello
nya(nibble("hello,world", -5, 11))  # => world
nya(nibble("hello", 0, 99))         # => hello
nya(nibble("hello", 4, 2))          # =>
nya(nibble("にゃんこ", 1, 3))         # => ゃん
```

---

## file Package

Import with `nab "file"`. Provides file I/O operations.

### `file.snoop(path)`

Read the entire contents of a file as a string. Trailing `\r\n` is stripped.

- **path** (string): File path to read.
- **Returns**: String with file contents, as a result (see [Result Types](spec.md#result-types)): a failure if the file cannot be read, to handle with `?` or `~>`.
- **A defect**: If `path` is not a string.

```meow
nab "file"

nyan content = file.snoop("data.txt") ~> "(no such file)"
nya(content)
```

### `file.stalk(path)`

Read a file line by line and return a list of strings.

- **path** (string): File path to read.
- **Returns**: List of strings, one per line, as a result: a failure if the file cannot be read, or if a line is longer than 1 MiB.
- **A defect**: If `path` is not a string.

```meow
nab "file"

nyan lines = file.stalk("data.txt") ~> []
lines |=| lick(paw(line) { "=> " + line }) |=| nya
```

Maximum line length: 1 MiB.

---

## http Package

Import with `nab "http"`. Provides HTTP client operations.

The functions named after a verb — `pounce`, `toss`, `knead`, `swat`, `prowl` —
return the response body as a string, and fail with an **error naming the status**
when the response is 4xx or 5xx. Every call of `http` is a result (see [Result
Types](spec.md#result-types)): handle it with `?` or `~>`, so a failed request
is never mistaken for a successful one. A call made wrongly (the wrong number
of arguments, a body or options of the wrong kind, an unknown option) is a
defect, not a failure to handle.

To read a status code instead of failing on it, use
[`http.chase`](#httpchasemethod-url--body--options), which returns the whole
response.

**Default settings:**
- Timeout: 10 seconds
- Max response body: 1 MiB
- User-Agent: `meow-http-client/2.0`

### Options Map

GET/DELETE/OPTIONS functions accept an optional `options` map as the last argument. POST/PUT functions accept it as the third argument.

```meow
nyan opts = {
  "maxBodyBytes": 2097152,
  "headers": {
    "Authorization": "Bearer my_token",
    "Accept": "application/json"
  }
}
```

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `"maxBodyBytes"` | int | 1048576 (1 MiB) | Maximum response body size |
| `"headers"` | map | (none) | Custom HTTP headers |

### `http.pounce(url [, options])`

HTTP GET request.

- **url** (string): Request URL.
- **options** (map, optional): Options map.
- **Returns**: Response body as string.

```meow
nab "http"

nyan body = http.pounce("https://httpbin.org/get")?
nya(body)
```

With custom headers:

```meow
nyan body = http.pounce("https://api.example.com/data", {
  "headers": { "Authorization": "Bearer token123" }
})?
```

### `http.toss(url, body [, options])`

HTTP POST request.

- **url** (string): Request URL.
- **body** (string or map): Request body. Maps are automatically serialized to JSON with `Content-Type: application/json`.
- **options** (map, optional): Options map.
- **Returns**: Response body as string.

```meow
nab "http"

# POST with JSON body (map → auto-JSON)
http.toss("https://httpbin.org/post", {"name": "Nyantyu", "age": 3})?

# POST with raw string body
http.toss("https://httpbin.org/post", "raw data")?
```

### `http.knead(url, body [, options])`

HTTP PUT request. Same arguments as `toss`.

```meow
nab "http"
http.knead("https://httpbin.org/put", {"name": "Tyako"})?
```

### `http.swat(url [, options])`

HTTP DELETE request.

- **url** (string): Request URL.
- **options** (map, optional): Options map.
- **Returns**: Response body as string.

```meow
nab "http"
http.swat("https://httpbin.org/delete")?
```

### `http.prowl(url [, options])`

HTTP OPTIONS request.

- **url** (string): Request URL.
- **options** (map, optional): Options map.
- **Returns**: Response body as string.

```meow
nab "http"
http.prowl("https://httpbin.org/get")?
```

### `http.chase(method, url [, body [, options]])`

Perform a request with any method and return the whole response, rather than
just its body. This is how to inspect a status code: the verb functions answer
"give me the body, and fail if it did not work", while `chase` answers "tell me
what happened" — which is what a reachability or health check needs.

- **method** (string): HTTP method, case-insensitive.
- **url** (string): Request URL.
- **body** (map, string or `()`, optional): A map is sent as JSON with
  `Content-Type: application/json`; a string is sent as-is. Pass `()` to
  send no body. The body is positional rather than trailing so it can never be
  confused with the options map.
- **options** (map, optional): Options map.
- **Returns**: A map describing the response.

| Key | Type | Description |
|-----|------|-------------|
| `"status"` | int | HTTP status code |
| `"ok"` | bool | `yarn` when the status is 2xx |
| `"body"` | string | Response body |
| `"headers"` | map | Response headers |

A non-2xx status is reported in the map rather than as an error; an error is
still the result when the request itself could not be made.

```meow
nab "http"

nyan resp = http.chase("GET", "https://httpbin.org/status/401")?
nya(resp["status"])   # => 401
nya(resp["ok"])       # => false

# With a JSON body
http.chase("POST", "https://httpbin.org/post", {"name": "Nyantyu"})?

# With no body, but custom headers
http.chase("GET", "https://httpbin.org/get", (), {
  "headers": {"Authorization": "Bearer my_token"}
})?
```

---

## env Package

Import with `nab "env"`. Reads the process environment, so that values which
should not be written down — tokens, endpoints that differ per deployment — can
reach a program without being staged in a plain-text file first.

### `env.hunt(name [, fallback])`

Read an environment variable.

- **name** (string): Variable name.
- **fallback** (any, optional): Returned when the variable is unset.
- **Returns**: The value as a string, or `()` when unset and no fallback was
  given.
- **A defect**: If `name` is not a non-empty string.

An unset variable reads as `()` rather than `""`, so it can be told apart
from one set to the empty string.

```meow
nab "env"

pounce meow need_token() string | furball {
  nyan token = env.hunt("API_TOKEN")
  sniff (token == ()) { hiss("API_TOKEN is not set") } scratch {
    token
  }
}

nyan level = env.hunt("LOG_LEVEL", "info")
```

### `env.sniffed(name)`

Report whether an environment variable is set, including when it is set to the
empty string.

- **Returns**: `yarn` or `hairball`.

```meow
nab "env"
nya(env.sniffed("HOME"))   # => true
```

### `env.haul()`

Read the arguments the program was started with.

- **Returns**: A litter of strings, in the order they were given.
- **A defect**: If called with any arguments.

The program's own name is left out — a program wants what it was asked to do,
not the path it happens to be installed at. A program started with no arguments
gets an empty litter, so `len` answers without a special case for "none".

```meow
nab "env"

nyan given = env.haul()
sniff (len(given) == 0) {
  nya("usage: check <targets file>")
  scram(2)
}
nyan targets = unwrap_or(head(given), "")
```

Everything typed after the `.nyan` file belongs to the program, so
`meow run check.nyan -v` hands `-v` to the program rather than reading it as
meow's own flag. Running the built binary the same way gives the same answer.

### `env.prowl()`

List the names of every environment variable, sorted.

- **Returns**: A litter of strings.

Only names are returned — listing values would make it far too easy to print a
secret by accident. Use `env.hunt` to read one deliberately.

```meow
nab "env"
nya(len(env.prowl()))
```

---

## clock Package

Import with `nab "clock"`. Reads the wall clock and pauses execution.

Times are reported as plain integers and strings rather than as an opaque
timestamp type, so they can be printed, compared and written out with the
operators the language already has.

### `clock.now()`

The current time as whole seconds since the Unix epoch.

- **Returns**: An int.

```meow
nab "clock"
nya(clock.now())   # => 1755266400
```

### `clock.nanos()`

The current time as nanoseconds since the Unix epoch. Wire formats that carry
timestamps — OpenTelemetry among them — ask for nanoseconds.

- **Returns**: An int.

```meow
nab "clock"
nya(clock.nanos())   # => 1755266400500000000
```

### `clock.stamp()`

The current UTC time as an RFC 3339 string. Always UTC, so two machines in
different zones agree.

- **Returns**: A string.

```meow
nab "clock"
nya(clock.stamp())   # => 2025-08-15T14:00:00Z
```

### `clock.nap(milliseconds)`

Pause for the given number of milliseconds.

- **milliseconds** (int): How long to pause. Zero is allowed.
- **Returns**: `()`.
- **A defect**: If the argument is not a non-negative int. A negative
  delay is refused rather than treated as zero, since it almost always means
  the caller computed it wrongly.

```meow
nab "clock"
clock.nap(250)
```

---

## random Package

Import with `nab "random"`. Produces random values.

`roll`, `drift` and `pick` draw from `math/rand/v2`, which suits sampling and
jitter. `tuft` draws from a cryptographic source instead, because it exists to
label things — a marker that collides, or that an observer can predict, defeats
the purpose of having one.

### `random.roll(n)`

A random int in `[0, n)`.

- **n** (int): Exclusive upper bound; must be positive.
- **A defect**: If `n` is not a positive int.

```meow
nab "random"
nya(random.roll(6))   # => 0..5
```

### `random.drift()`

A random float in `[0, 1)`.

```meow
nab "random"
nya(random.drift())   # => 0.5772156649
```

### `random.pick(list)`

A random element of a litter.

- **A defect**: If the argument is not a litter, or is empty.

```meow
nab "random"
nya(random.pick(["Nyantyu", "Tyako", "Mikan"]))
```

### `random.tuft(n)`

`n` random bytes as a lowercase hex string, so the result is `2n` characters
long. Drawn from a cryptographic source, which makes it suitable for the
markers and correlation IDs it is meant for.

- **n** (int): Number of bytes, 1 to 1024.
- **A defect**: If `n` is outside that range, or the source fails.

```meow
nab "random"
nya(random.tuft(8))   # => 3f9a1c04b7e25d68
```

---

## Talking to AWS

There is no `aws` package. Meow reaches the AWS SDK the way it reaches any Go
library, with [`nab go`](reference.md#import-nab):

```meow
nab go "github.com/aws/aws-sdk-go-v2/config" tag cfg
nab go "github.com/aws/aws-sdk-go-v2/service/sts"

nyan conf = cfg.load_default_config()
nyan client = sts.new_from_config(conf)

# A failure from the SDK is a result: `?` ends the program here, with the
# SDK's own words and exit status 1, when there are no credentials.
nyan me = client.get_caller_identity({})?
nya(me["account"])
nya(me["arn"])
```

Credentials and region are resolved by the SDK's own default chain —
environment variables, shared config and credentials files, SSO, container and
instance metadata — so a Meow program authenticates exactly the way the AWS CLI
does on the same machine, and never has to be handed a secret directly.

`examples/aws_sts.nyan` is that program in full.

### What became of `nab "aws"`

It was a package of Go wrappers, written by hand, one function at a time.
`nab go` makes the SDK reachable directly, so the wrappers were work that the
bridge now does — and doing it by hand meant only the three calls someone had
written were available, out of the SDK's thousands.

| Was | Now |
|-----|-----|
| `aws.whoami()` | `sts.new_from_config(conf)`, then `client.get_caller_identity({})` |
| `aws.region()` | `cfg.load_default_config()`, then `conf["region"]` |
| `aws.dig(group, opts)` | `logs.new_from_config(conf)`, then `client.filter_log_events({...})` |

Two things `aws.dig` did for you, you now write yourself, because they are the
program's business rather than the language's:

**Paging.** CloudWatch applies `"limit"` per page and may hand back a partial —
or empty — page while more results remain, so one call is not enough. Follow
`next_token` until it is empty:

```meow
nab go "github.com/aws/aws-sdk-go-v2/config" tag cfg
nab go "github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs" tag logs

nyan conf = cfg.load_default_config()
nyan client = logs.new_from_config(conf)

# The API takes at most 10000 events per page, so a larger want is asked for
# across several pages rather than in one request it would refuse.
meow page_size(want int) int {
  sniff (want > 10000) {
    10000
  } scratch {
    want
  }
}

meow ask_for(group string, pattern string, want int, token string) basket {
  sniff (token == "") {
    {
      "log_group_name": group,
      "filter_pattern": pattern,
      "limit": page_size(want)
    }
  } scratch {
    {
      "log_group_name": group,
      "filter_pattern": pattern,
      "limit": page_size(want),
      "next_token": token
    }
  }
}

meow as_event(e basket) basket {
  {
    "timestamp": e["timestamp"],
    "message": e["message"],
    "stream": e["log_stream_name"]
  }
}

# An empty page is still a page. CloudWatch can hand back nothing at all and
# still supply a token, and a Go slice that is nil arrives as () rather
# than as an empty litter — which curl will not read.
meow events_of(page basket) litter {
  nyan events = page["events"]
  sniff (events == ()) {
    []
  } scratch {
    events
  }
}

# Only as many as were asked for. "limit" is what the API takes per page, not a
# total, so a page can hold more than is left to take.
meow take_events(events litter, found litter, room int) litter {
  sniff (room <= 0 || len(events) == 0) {
    found
  } scratch {
    take_events(tail(events), append(found, as_event(unwrap_or(head(events), {}))), room - 1)
  }
}

# pages bounds the walk. The token is the server's to hand out, and a run of
# empty pages leaves want where it was, so nothing else here has to end.
meow read_page(group string, pattern string, want int, token string, found litter, pages int) litter | furball {
  sniff (want <= 0) {
    found
  } scratch {
    # Running out of pages is not the same as running out of events. There is a
    # token still outstanding here, so handing back what arrived would be the
    # partial answer the failure below refuses to give.
    sniff (pages <= 0) {
      hiss("gave up with pages still unread in", group)
    } scratch {
      # The failure is the answer. Handing back the pages that did arrive would
      # say "these are the events" when the truth is "some of them, maybe" — and
      # for a check asking whether a marker arrived, that reads as a confident no.
      # `?` passes the failure on to the caller instead.
      nyan page = client.filter_log_events(ask_for(group, pattern, want, token))?
      nyan more = take_events(events_of(page), found, want)
      nyan next = to_string(page["next_token"])
      sniff (next == "()" || next == "") {
        more
      } scratch {
        read_page(group, pattern, want - (len(more) - len(found)), next, more, pages - 1)
      }
    }
  }
}
```

Bindings are immutable, so this is written as recursion, passing the accumulator on from one page
to the next. Three things in it are worth keeping in a program of your
own, all of which `aws.dig` did for you:

- **A failure is passed on, not swallowed.** `?` hands it to the caller, so the
  pages that did arrive are never mistaken for the whole answer, and whatever
  reads the exit status sees the failure.
- **An empty page is still a page.** CloudWatch can hand back nothing and still
  supply a token, and a nil Go slice arrives as `()` rather than an empty
  litter, which `curl` will not read.
- **The walk is bounded, and running out of pages is a failure.** The token is
  the server's to hand out, and a run of empty pages leaves `want` where it
  was, so nothing else here has to end. Reaching that bound means a token is
  still outstanding, so it fails rather than handing back what arrived —
  giving up is not the same as finishing.
- **Only as many as were asked for.** `"limit"` is per page rather than a
  total, so a page can hold more than is left to take; asking for 2 has to
  give 2 even when the page holds 3.

**Names.** `aws.dig` renamed the SDK's fields; the bridge gives them to you as
the SDK writes them, in Meow's spelling. Where the old shape is wanted, a small
`meow` function converts it.

| `aws.dig` | the SDK |
|-----------|---------|
| `group` (argument) | `log_group_name` |
| `"pattern"` | `"filter_pattern"` |
| `"start"` | `"start_time"` |
| `"end"` | `"end_time"` |
| `"limit"` | `"limit"`, per page rather than in total |
| `"stream"` (result) | `"log_stream_name"` |

`"start_time"` and `"end_time"` are milliseconds since the Unix epoch, as they
were, so `clock.now() * 1000` still lines up with them. `"limit"` is what the
API takes per page — at most 10000 — rather than the total `aws.dig` gathered,
which is why the program above asks for it a page at a time.

**A timeout.** Each bridged call is bounded by 30 seconds, as `nab "aws"` was.

---

---

## json Package

Import with `nab "json"`. Reads JSON text into Meow values and writes it back.

A program that talks to an HTTP API can otherwise only match replies as text,
and deciding "did the record arrive" by searching a body for a word answers yes
when the word appears somewhere else in the payload.

### `json.unravel(text)`

Read JSON text.

- **text** (string): The document to read.
- **Returns**: An object as a `basket`, an array as a `litter`, `null` as
  `()`, and strings, numbers and booleans as themselves.
- Text that is not JSON is a failure, so `json.unravel` of text from outside is something to handle with `?` or `~>`.

```meow
nab "json"

nyan doc = json.unravel("{\"hits\": [{\"marker\": \"m1\"}], \"count\": 1}")
nya(doc["count"])            # => 1
nya(len(doc["hits"]))        # => 1
each(doc["hits"], paw(hit) { nya(hit["marker"]) })   # => m1

nya(json.unravel("<html>") ~> "not json")   # => not json
```

JSON has one number type and Meow has two, so a whole value comes back as an
`int` and anything else as a `float` — an id or a count does not arrive
reading `42.0`. Whole values are read exactly, including ones past 2^53 that a
float could not hold; past `int64` there is nothing exact left to offer, so
those read as floats rather than being refused.

### `json.wind(value)`

Write a value as JSON text.

- **value**: A `basket`, `litter`, string, number, boolean or `()` (written as `null`).
- **Returns**: The JSON text as a string.
- A value JSON has no shape for — a failure, a `kitty`, a function — is a
  **defect**, rather than text that would read back as something else.

```meow
nya(json.wind({"a": 1, "b": [1, 2, 3]}))   # => {"a":1,"b":[1,2,3]}
```

A round trip keeps what JSON has a shape for, but two things do not survive it.
Keys lose the order they were written in — a `basket` has no order, so they come
back sorted, while a `litter` keeps its order, being a sequence. And a whole
`float` comes back an `int`: JSON has no way to write "the float one", so `1.0`
is written `1` and read as a whole value, by the rule above.

```meow
nya(json.wind(1.0))                  # => 1
nya(json.unravel(json.wind(1.0)))    # => 1, an int now
```

---

## testing Package

Import with `nab "testing"`. Provides test assertions and test execution.

### Test Function Conventions

- Functions named `test_*` are automatically wrapped with `run()` and `report()`.
- Functions named `catwalk_*` are output verification tests — they capture stdout and compare it to an expected string.
- Functions named `prop_*` are property tests: `meow test` runs each on 100 generated inputs (`-prop-count <n>` changes that) and shrinks a failing input to a small one. Every parameter needs a type annotation (`int`, `float`, `bool`, `string` or `litter`), and the report names the seed (`-seed <n>` replays it).
- `test_*` and `catwalk_*` functions must take no parameters; a `prop_*` function must take at least one.
- A pure function with a `vow` in the source file under test (`foo.nyan` for `foo_test.nyan`) is tried on generated inputs with no property to write, and reported as `contract of <name>`; see the contracts section of the [spec](spec.md).

`judge`, `expect`, `refuse` and `betray` are builtins: they need no `nab` and work
anywhere a program is written, not only under `meow test`. An assertion that
holds answers with `()` (`betray` answers with the report, below). One that fails is not an error a program handles: it
fails the enclosing test under `meow test`, and ends any other program with its message and exit status 1; nothing catches it. After `nab "testing"`,
the same four are also written `testing.judge`, `testing.expect`,
`testing.refuse` and `testing.betray`; the headings below use that form.

A test that ends at a broken contract (a defect, which nothing catches) fails, and is reported with the report of the violation; the tests after it still run, and the run ends with status 1 like any run with a failed test.

```meow
nya(judge(1 == 1, "one is one"))              # => ()
judge(1 == 2, "nope")                         # ends the program here: nope, status 1
```

### `testing.judge(condition [, message])`

Assert that a condition holds. The condition must be a `bool`.

- **condition**: Value to check for truthiness.
- **message** (string, optional): Custom failure message.
- **Returns**: `()` if the condition is `yarn`. Otherwise the assertion fails with the message.

```meow
judge(1 + 1 == 2)
judge(len("hello") == 5, "string length should be 5")
```

### `testing.expect(actual, expected [, message])`

Assert that two values are equal (compared by string representation).

- **actual**: The value to check.
- **expected**: The expected value.
- **message** (string, optional): Custom failure message.
- **Returns**: `()` if the values are equal. Otherwise the assertion fails with the message.

```meow
expect(1 + 1, 2, "basic addition")
expect(to_string(42), "42")
```

### `testing.refuse(condition [, message])`

Assert that a condition is falsy.

- **condition**: Value to check for falsiness.
- **message** (string, optional): Custom failure message.
- **Returns**: `()` if the condition is falsy. Otherwise the assertion fails with the message.

```meow
refuse(1 == 2)
refuse(len("meow") == 5, "meow has four letters")
```

### `testing.betray(fn)`

Assert that calling `fn()` breaks a contract (a `beg` or a `vow`). This is the one place a program looks at a defect: a broken contract is not an error, so `~>` does not catch it, and a test of a contract needs to see it happen.

- **fn**: A function of no arguments, usually `paw() { ... }`.
- **Returns**: the report of the violation, if `fn` broke a contract. The value has five fields: `kind` (`"beg"` or `"vow"`), `function`, `clause` and `position` as strings, and `values`, a basket from each name in the clause to the whole value it held. Otherwise the assertion fails with a message: `fn` ran to the end, or it failed with an ordinary error, which is not what was asked for.

```meow
meow test_clamp_rejects_inverted_range() {
  nyan v = betray(paw() { clamp(1, 5, 2) })
  expect(v.kind, "beg")
  expect(v.clause, "lo <= hi")
  expect(v.values["lo"], 5)
}
```

### `seed(values...)`

A builtin for fuzz tests, needing no `nab`. Inside a `fuzz_` function, each
`seed(...)` call written as a statement of its own directly in the function
body adds one fixed input to the corpus that `meow test -fuzz` runs the
function with. In a `prop_` function it adds one example, run before the generated inputs and not counted among them. A call nested inside a `sniff` or other block, or used
inside another expression (`nyan r = seed(7)`), is not collected. Its arguments
are passed to the function's parameters in order. In a `fuzz_` function each
must be a literal: an int, float, string or bool, optionally with a leading `-`
on a number; any other expression, such as `seed(1 + 2)`, is read as `0`. In a
`prop_` function an argument may be any expression (`seed([1, 2, 3])`), worked
out before the generated inputs are tried, and so before the body runs: it may
not use a parameter or a name the body binds at its top level (a name bound
only inside a nested block is not in scope there, so the seed means the
top-level one). Anywhere else (`meow test` without `-fuzz`,
`meow run`, a built program) `seed` adds nothing to any corpus: its arguments
are still evaluated, and it answers with `()`.

```meow
meow fuzz_add_commutative(a int, b int) {
  seed(1, 2)
  seed(0, 0)
  expect(a + b, b + a)
}
```

Run with `meow test -fuzz`.

### Property tests

```meow
meow prop_length_is_not_negative(xs litter) {
  seed([1, 2, 3])
  judge(len(xs) >= 0)
}

meow prop_small(x int) {
  judge(x < 10)
}
```

Run on a file that holds both, the second fails and the report names the smallest input found:

```
$ meow test -seed 42 -prop-count 500 math_test.nyan
  PASS: prop_length_is_not_negative (500 cases)
  FAIL: prop_small - falsified after 6 cases
    x = 10
    original: x = 98765
    seed: 42
```

### `testing.run(name, fn)`

Execute a named test function. Records the result; a failed assertion in it fails the test, and the tests after it still run.

- **name** (string): Test name.
- **fn** (function): Zero-argument function to execute.
- **Returns**: `yarn` if passed, `hairball` if failed.

```meow
nab "testing"
testing.run("my test", paw() {
  judge(1 + 1 == 2)
})
```

Usually you don't call `run` directly — the `test_` prefix handles it automatically.

### `testing.catwalk(name, fn, expected)`

Execute a function, capture its stdout output, and compare with expected output. This is the Meow equivalent of Go's `Example` tests.

- **name** (string): Test name.
- **fn** (function): Zero-argument function to execute.
- **expected** (string): Expected stdout output.
- **Returns**: `yarn` if passed, `hairball` if failed.

```meow
nab "testing"
testing.catwalk("hello output", paw() {
  nya("Hello, World!")
}, "Hello, World!\n")
```

Usually you don't call `catwalk` directly — the `catwalk_` prefix handles it automatically.

### `testing.report()`

Print the test summary and exit with code 1 if any tests failed.

Output format:
```text
  PASS: test_name
  FAIL: test_name - error message

All 5 tests passed, nya~!
```

Or on failure:
```text
3 passed, 2 failed, nya~
```

### Complete Test Example

```meow
nab "testing"

meow test_arithmetic() {
  expect(1 + 1, 2, "addition")
  expect(10 - 3, 7, "subtraction")
  expect(3 * 4, 12, "multiplication")
}

meow test_string_ops() {
  judge("hello" + " " + "world" == "hello world")
  expect(len("meow"), 4)
}

meow broken() int | furball {
  hiss("test error")
}

meow test_error_handling() {
  nyan result = broken() ~> err { to_string(err) }
  expect(result, "Hiss! test error")
}
```

Run with:

```bash
meow test my_test.nyan
```

### Catwalk (Output Test) Example

In `_test.nyan` files, functions with the `catwalk_` prefix are paired with a `# Output:` comment block. The block goes inside the function body, as the last lines before the closing `}`:

```meow
meow catwalk_greeting() {
  nya("Hello, Nyantyu!")
  # Output:
  # Hello, Nyantyu!
}
```

The compiler extracts the expected output from the `# Output:` block and verifies that the function's actual stdout matches. A `# Output:` comment placed after the closing `}` is not read, so compiling the test fails with `catwalk function <name> has no # Output: block`.
