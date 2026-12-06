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
  nya(voice(down) + " endpoint(s) down")
  scram(1)
}
scram()          # the same as scram(0): finished, nothing wrong
```

A status outside 0 to 255 is refused rather than wrapped. Were it wrapped, a
shell would see only the low eight bits, and `scram(256)` would arrive as 0 — a
program asking to fail would be read as having succeeded.

On a status a process can report, nothing after `scram` runs: the program is
over.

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

Return the first element of a list as a `hunt`: `caught(first)`, or `missed`
for an empty list. `hunt` is predeclared (see the [spec](spec.md#prelude)).

```meow
nya(head([10, 20, 30]))   # => caught(10)
nya(head([]))             # => missed
nya(peek(head([10, 20])) { caught(x) => x, missed => 0 })   # => 10
```

An empty list gives `missed`; it does not panic.

### `stalk(list, fn)`

Return the first element for which `fn` answers `yarn`, as a `hunt`:
`caught(element)`, or `missed` when there is none. `fn` answers a `bool`; any other
answer is a defect, and a `fn` that may fail is a compile error.

```meow
nya(stalk([1, 3, 4, 6], paw(x) { x % 2 == 0 }))   # => caught(4)
nya(stalk([1, 3], paw(x) { x % 2 == 0 }))         # => missed
```

### `snag(basket, key)`

Return the value under `key` as a `hunt`: `caught(value)`, or `missed` when the
key is not there. Indexing a key that is not there, `m["key"]`, is a defect, so
`snag` is how a program asks.

```meow
nyan m = {"a": 1}
nya(snag(m, "a"))   # => caught(1)
nya(snag(m, "b"))   # => missed
```

### `settle(option, default)`

Return the value inside `caught(value)`, or `default` for `missed`. Anything that
is not a `hunt` is a defect. The result has the type the `hunt` holds.

```meow
nya(settle(head([10, 20]), 0))   # => 10
nya(settle(head([]), 0))         # => 0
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

### `pace(start, end)`

The integers from `start` up to, but not including, `end`. Empty when `end` is not above `start`; a defect when either is not an Int.

```meow
nya(pace(0, 4))   # => [0, 1, 2, 3]
```

### `prowl(list, fn)`

Call `fn` on every element, in order, for what it does (printing, for example). It is the one iteration builtin that has side effects, so it is called from a function marked `pounce`, the top level or a test, and it gives back `()`. `lick`, `picky`, `curl` and `knead` take the effect of the function they are given.

```meow
prowl(pace(0, 3), paw(i) { nya(i) })
```

### `knead(list, fn)`

Map, then join: `fn` must answer a list for each element, and the lists are concatenated in order. A defect when `fn` answers anything else.

```meow
nya(knead([1, 2], paw(x) { [x, x * 10] }))   # => [1, 10, 2, 20]
```

### `scent(dict)`

The keys of a `basket`, sorted, so that a walk over them gives the same order on every run.

```meow
prowl(scent({"b": 2, "a": 1}), paw(k) { nya(k) })   # a, b
```

### `chew_int(s)` / `chew_float(s)`

Read a number out of a string, ignoring surrounding space. These are the way a
number gets into a program: everything it takes from outside itself — the
environment, a file, an HTTP body — arrives as text.

- **s** (string): The text to read. `chew_int` wants a whole number; `chew_float` a plain decimal number.
- **Returns**: A `hunt`: `caught(n)` when the text spells a number, `missed` when it does not. Text that is not a plain decimal number (`"NaN"`, `"Inf"`, `"0x1p3"`) is `missed` for `chew_float`.
- Anything but a string is refused when the program is checked.

```meow
nya(chew_int("42"))                    # => caught(42)
nya(settle(chew_int("forty two"), 0))   # => 0
nya(chew_float("3.5"))                 # => caught(3.5)

nab "env"
nyan budget = settle(chew_int(env.hunt("BUDGET_MS", "15000")), 15000)
```

Text that does not spell a number is `missed` rather than a wrong answer: take
it apart with `peek`, take the value with `settle`, or pass it on with `?`
(`chew_int(s) ? paw() { reason }` in a function that returns a `landing`,
`chew_int(s)?` in one that returns a `hunt`).

### `clip(x)`

The integer part of a float: the fraction is dropped, towards zero.

- **x** (float): The number to clip.
- **Returns**: An `int`. A float with no integer to give (NaN, infinite, too large) is a defect.

```meow
nya(clip(3.7))      # => 3
nya(clip(-2.7))     # => -2
```

Rounding to the nearest whole number is Go's: `nab go "math"`, then
`math.round(x)`.

### `fluff(v)`

Convert a value to a float.

- `float` → returns as-is
- `int` → widens to float
- `uint` → widens to float (a `uint` past 2^53 is rounded to the nearest float)
- `string` → reads a decimal number out of it, ignoring surrounding space; a `hunt[float]`, as for `chew_int`
- Other types → a defect

```meow
nya(fluff(42))       # => 42
nya(fluff("3.5"))   # => caught(3.5)
```

As with `chew_int`, unreadable text is `missed`. So is text that is not a plain decimal number (`"NaN"`, `"Inf"`, `"0x1p3"`).

### `sheathe(n)` / `unsheathe(u)`

Move a whole number between `int` and `uint`, which are different types and are never mixed in an operation. Neither is a guess: a number that does not fit the other type is `missed`.

- **n** (int): `sheathe` reads it as a `uint`. **u** (uint): `unsheathe` reads it as an `int`.
- **Returns**: A `hunt`. `sheathe` gives `caught(n)` as a `uint`, and `missed` when `n` is negative. `unsheathe` gives `caught(u)` as an `int`, and `missed` when `u` is more than the largest `int`, 9223372036854775807.
- Anything but an `int` for `sheathe`, or a `uint` for `unsheathe`, is refused when the program is checked.

```meow
nya(sheathe(5))                          # => caught(5)
nya(sheathe(0 - 1))                      # => missed
nya(unsheathe(1024u))                    # => caught(1024)
nya(unsheathe(18446744073709551615u))    # => missed
nya(settle(sheathe(7), 0u) + 1u)         # => 8
```

Whisker spells them `toUInt` and `toInt`.

### `voice(v)`

Convert any value to its string representation.

```meow
nya(voice(42))          # => 42
nya(voice(1024u))       # => 1024
nya(voice([1, 2, 3]))   # => [1, 2, 3]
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

### `sift(list)`

Split a litter of `landing`s into a tuple of two litters: the values of every `landed`, and the errors of every `tumbled`, each in the order they came in. `litter[landing[T, E]]` gives `(litter[T], litter[E])`. It is the way to keep every failure of a list of results, where `?` stops at the first. A defect when an element is not a `landing`.

```meow
nyan (oks, errs) = sift([landed(1), tumbled("a"), landed(2)])
nya(oks)    # => [1, 2]
nya(errs)   # => [a]
```

### `reverse(list)`

Return a litter with its elements in the opposite order. The litter passed in is
left alone.

```meow
nya(reverse([1, 2, 3]))   # => [3, 2, 1]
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

## Decoders

A value of no known type, such as what `json.unmarshal(text, _)` gives back (a
`mystery`), is read by a **decoder**: a value of type `palate[T]` that says which
parts to read, and as what. Nothing is read until `taste` applies one, and the
answer is a `landing[T, string]`: `landed` of what was read, or `tumbled` with
where the value was not what the decoder wanted. Every decoder is pure.

```meow
nab go "encoding/json"

kitty User { name: string, age: int, email: hunt[string] }

nyan user = taste_map3(paw(n, a, e) { User(n, a, e) }, sniff_out("name", taste_string), sniff_out("age", taste_int), sniff_maybe("email", taste_string))

pounce meow load(text string) landing[User, string] {
  nyan v = json.unmarshal(text, _)?
  taste(user, v)
}

nya(load("{\"name\": \"Tama\", \"age\": 3}"))       # => landed(User{name: Tama, age: 3, email: missed})
nya(load("{\"name\": \"Tama\", \"age\": \"3\"}"))     # => tumbled(at .age: expected int, found string)
```

A failure names where it happened, from the value that was decoded: `.name` for
a field, `[i]` for a list element counted from 0, and `the top` for the value
itself, as in `at .users[2].age: expected int, found string`. A value that is
missing is `at .name: missing field`, a JSON `null` is written `null`, and a
value of the wrong kind to be read as a field or a list is `expected basket,
found litter`.

### The decoders for a type

`taste_int`, `taste_float`, `taste_string` and `taste_bool` are decoders, not
functions: they are written without parentheses, and calling one is a compile
error.

| Decoder | Type | Reads |
|---------|------|-------|
| `taste_int` | `palate[int]` | an `int`; a `float` too, when it is a whole number an `int` can hold (JSON numbers are floats). `NaN`, infinity and out-of-range numbers fail |
| `taste_float` | `palate[float]` | a `float`, or an `int` as a `float` |
| `taste_string` | `palate[string]` | a `string` |
| `taste_bool` | `palate[bool]` | a `bool` |

### Reading a litter, a basket and a field

| Function | Type | Reads |
|----------|------|-------|
| `taste_litter(d)` | `palate[T] -> palate[litter[T]]` | a litter, each element with `d` |
| `taste_basket(d)` | `palate[T] -> palate[basket[T]]` | a basket, each value with `d`; keys are visited in sorted order, so the failure reported is always the same |
| `sniff_out(name, d)` | `string, palate[T] -> palate[T]` | the field `name` of a basket, with `d`; a missing field fails |
| `sniff_maybe(name, d)` | `string, palate[T] -> palate[hunt[T]]` | the field `name`, as `caught(x)`, or `missed` when it is missing or `null`; a field that is there and of the wrong type fails |

### Applying and combining

| Function | Type | Meaning |
|----------|------|---------|
| `taste(d, v)` | `palate[T], mystery -> landing[T, string]` | apply `d` to `v` |
| `taste_map(f, d)` | `(A -> T), palate[A] -> palate[T]` | read with `d`, then make a `T` with `f` |
| `taste_map2(f, a, b)` .. `taste_map8(f, a, ..., h)` | `(A, B, ... -> T), palate[A], palate[B], ... -> palate[T]` | read the same value with each decoder, and call `f` on what was read, in order. The leftmost failure is the one reported. The function comes first so a pipe can end in the decoders |
| `taste_then(f, d)` | `(A -> palate[T]), palate[A] -> palate[T]` | read with `d`, then read the same value, at the same place, with the decoder `f` makes |
| `taste_serve(x)` | `T -> palate[T]` | read nothing and give `x` |
| `taste_spit(msg)` | `string -> palate[T]` | always fail, with `msg` and the place |
| `taste_any(ds)` | `litter[palate[T]] -> palate[T]` | the first decoder that reads; when none does, every failure, in order |

When `taste_any` finds no decoder to read a value, its message lists each
failure: `none of 2 decoders matched: (1) at .id: expected int, found string;
(2) at .id: expected string, found float`. An empty litter gives `none of 0
decoders matched`.

Handing a builtin the wrong kind of value, such as `taste(1, v)` or a function
for `taste_then` that does not make a decoder, is a defect, as it is for any
builtin.

---

## Files, HTTP and JSON

Meow has no package of its own for files, HTTP or JSON. Go's are used, through
`nab go` (see [Importing a Go package](spec.md#importing-a-go-package)), in
`pounce` code, since every member of a Go package has effects. Writing
`nab "file"`, `nab "http"` or `nab "json"` is a compile error that names the Go
package to use.

The compiler reads the types of those packages, so a call is checked before the
program runs: the number and the types of the arguments, and what comes back,
which has the type Go gives it (see [Types from Go](spec.md#types-from-go)). A
Go function that can fail gives a `landing[T, string]` holding the text of
Go's error, to be handled with `peek`, `settle` or `?`. A `string` goes where
Go wants a `[]byte`, as its bytes, and a `[]byte` that Go hands back is the
`string` it spells. Go names are spelled the way Meow writes names:
`os.ReadFile` is `os.read_file`. A field of what comes back is read with a dot
(`resp.status_code`), not with brackets.

| Was | Now |
|-----|-----|
| `file.snoop(path)` | `os.read_file(path)` |
| `file.stalk(path)` | `os.read_file(path)`, then `shred(trim(text), "\n")` |
| `http.pounce(url)` | `http.get(url)`, then `resp.status_code`, and `io.read_all(resp.body)` for the body |
| `http.toss(url, body)` | `http.post(url, "application/json", strings.new_reader(body))` |
| `json.wind(value)` | `json.marshal(value)` from `encoding/json` |
| `json.unravel(text)` | `json.unmarshal(text, _)`, which gives the basket or litter the text spells (see [JSON](#json)) |

### Files

```meow
nab go "os"

pounce meow save(path string, text string) landing[unit, string] {
  os.write_file(path, text, 420)     # 420 is 0644, the permission bits
}

nya(settle(os.read_file("data.txt"), "(no such file)"))
```

`os.read_file` of a file that is not there is a `tumbled` holding
`open data.txt: no such file or directory`.

### HTTP

```meow
nab go "net/http"
nab go "io"

pounce meow fetch(url string) landing[string, string] {
  nyan resp = http.get(url)?
  nyan body = io.read_all(resp.body)?
  nyan _ = resp.body.close()
  landed(body)
}
```

Go's `http.get` reports a 404 or a 503 as a response, not as a failure: read
`resp.status_code` to tell them apart. A `tumbled` means the request could not
be made. `examples/healthcheck.nyan` is a complete program.

### JSON

```meow
nab go "encoding/json" tag j

pounce meow body(name string) landing[string, string] {
  j.marshal({"name": name, "paws": 4})
}
```

Reading JSON is `json.unmarshal(text, _)`. Go's `Unmarshal` writes what it
reads into a place the caller made, and the `_` has the bridge make that place
and hand back what was written (see
[Out-parameters](spec.md#out-parameters-_)). An object is a `basket`, an array a
`litter`, and every number is a `float`, as Go reads them. A basket is read with
brackets, `cat["name"]`. Text that is not JSON is a `tumbled` holding Go's
message. What it reads is a `mystery`, the type of a value that is not known
until the program runs; to read it into a `kitty` and be told where it does not
fit, use a [decoder](#decoders).

```meow
nab go "encoding/json"

pounce meow tag_count(text string) landing[int, string] {
  nyan cat = json.unmarshal(text, _)?
  landed(len(cat["tags"]))
}

nya(tag_count("{\"name\": \"Tama\", \"tags\": [\"calico\", \"loaf\"]}"))   # => landed(2)
nya(tag_count("{\"name\": "))                                              # => tumbled(unexpected end of JSON input)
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

pounce meow need_token() landing[string, string] {
  nyan token = env.hunt("API_TOKEN")
  sniff (token == ()) { tumbled("API_TOKEN is not set") } scratch {
    landed(token)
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
nyan targets = settle(head(given), "")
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

nyan conf = cfg.load_default_config()?
nyan client = sts.new_from_config(conf)

# A failure from the SDK is a `landing`: `?` ends the program here, with the
# SDK's own words and exit status 1, when there are no credentials.
nyan me = client.get_caller_identity({})?
nya(me.account)
nya(me.arn)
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
| `aws.region()` | `cfg.load_default_config()`, then `conf.region` |
| `aws.dig(group, opts)` | `logs.new_from_config(conf)`, then `client.filter_log_events({...})` |

Two things `aws.dig` did for you, you now write yourself, because they are the
program's business rather than the language's:

**Paging.** CloudWatch applies `"limit"` per page and may hand back a partial —
or empty — page while more results remain, so one call is not enough. Follow
`next_token` until it is empty:

```meow
nab go "github.com/aws/aws-sdk-go-v2/config" tag cfg
nab go "github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs" tag logs

nyan conf = cfg.load_default_config()?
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
meow events_of(page logs.FilterLogEventsOutput) litter {
  nyan events = page.events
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
    take_events(tail(events), append(found, as_event(settle(head(events), {}))), room - 1)
  }
}

# pages bounds the walk. The token is the server's to hand out, and a run of
# empty pages leaves want where it was, so nothing else here has to end.
meow read_page(group string, pattern string, want int, token string, found litter, pages int) landing[litter, string] {
  sniff (want <= 0) {
    landed(found)
  } scratch {
    # Running out of pages is not the same as running out of events. There is a
    # token still outstanding here, so handing back what arrived would be the
    # partial answer the failure below refuses to give.
    sniff (pages <= 0) {
      tumbled("gave up with pages still unread in " + group)
    } scratch {
      # The failure is the answer. Handing back the pages that did arrive would
      # say "these are the events" when the truth is "some of them, maybe" — and
      # for a check asking whether a marker arrived, that reads as a confident no.
      # `?` passes the failure on to the caller instead.
      nyan page = client.filter_log_events(ask_for(group, pattern, want, token))?
      nyan more = take_events(events_of(page), found, want)
      nyan next = voice(page.next_token)
      sniff (next == "()" || next == "") {
        landed(more)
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

## testing Package

Import with `nab "testing"`. Provides test assertions and test execution.

### Test Function Conventions

- Functions named `test_*` are automatically wrapped with `run()` and `report()`.
- Functions named `catwalk_*` are output verification tests — they capture stdout and compare it to an expected string.
- Functions named `prop_*` are property tests: `meow test` runs each on 100 generated inputs (`-prop-count <n>` changes that) and shrinks a failing input to a small one. Every parameter needs a type annotation (`int`, `uint`, `float`, `bool`, `string` or `litter`), and the report names the seed (`-seed <n>` replays it).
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
expect(voice(42), "42")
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

Assert that calling `fn()` breaks a contract (a `beg` or a `vow`). This is the one place a program looks at a defect: a broken contract is not an error, so nothing catches it, and a test of a contract needs to see it happen.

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
must be a literal: an int, uint (`7u`), float, string or bool, optionally with a leading `-`
on a signed int or a float (never on a uint: there is no `-1u`); any other expression, such as `seed(1 + 2)`, is read as `0`. In a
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

meow broken() landing[int, string] {
  tumbled("test error")
}

meow test_error_handling() {
  nyan result = peek(broken()) { landed(n) => "fine", tumbled(why) => why }
  expect(result, "test error")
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
