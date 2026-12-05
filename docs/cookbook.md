# Meow Cookbook

Task-based recipes for common programming patterns in Meow. Each recipe is a complete, runnable `.nyan` program.

## 1. Read a File and Process Each Line

```meow
nab "file"

nyan lines = file.stalk("input.txt")?
lines |=| lick(paw(line) {
  ">> " + line
}) |=| nya
```

With filtering (skip empty lines):

```meow
nab "file"

file.stalk("input.txt")?
  |=| picky(paw(line) { len(line) > 0 })
  |=| lick(paw(line) { ">> " + line })
  |=| nya
```

## 2. HTTP GET Request with Error Handling

```meow
nab "http"

nyan response = http.pounce("https://httpbin.org/get") ~> err {
  nya("Request failed:", err)
  "{}"
}
nya(response)
```

With custom headers:

```meow
nab "http"

nyan response = http.pounce("https://api.example.com/data", {
  "headers": {
    "Authorization": "Bearer token123",
    "Accept": "application/json"
  }
})
nya(response)
```

## 3. POST JSON Data

```meow
nab "http"

nyan data = {
  "name": "Nyantyu",
  "age": 3,
  "color": "orange"
}

nyan response = http.toss("https://httpbin.org/post", data) ~> err {
  nya("POST failed:", err)
  "{}"
}
nya(response)
```

Maps are automatically serialized to JSON with `Content-Type: application/json`.

## 4. Filter and Transform a List

Get the squares of even numbers:

```meow
nyan nums = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]

nyan result = nums
  |=| picky(paw(x) { x % 2 == 0 })
  |=| lick(paw(x) { x * x })

nya(result)   # => [4, 16, 36, 64, 100]
```

Sum of the transformed list:

```meow
nyan nums = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]

nyan total = nums
  |=| picky(paw(x) { x % 2 == 0 })
  |=| lick(paw(x) { x * x })
  |=| curl(0, paw(acc, x) { acc + x })

nya(total)   # => 220
```

## 5. Build Data Structures with Kitty

```meow
kitty Cat {
  name: string
  age: int
}

nyan cats = [
  Cat("Nyantyu", 3),
  Cat("Tyako", 5),
  Cat("Tyomusuke", 2)
]

# Print all cat names
each(cats, paw(c) { nya(c.name + " is " + to_string(c.age) + " years old") })
```

Output:

```text
Nyantyu is 3 years old
Tyako is 5 years old
Tyomusuke is 2 years old
```

## 6. Recursive Fibonacci

```meow
meow fib(n int) int {
  sniff (n <= 1) {
    bring n
  }
  bring fib(n - 1) + fib(n - 2)
}

each(range(0, 10), paw(i) { nya(fib(i)) })
```

Output:

```text
0
1
1
2
3
5
8
13
21
34
```

## 7. Classify Values with Pattern Matching

```meow
meow classify_temp(celsius int) string {
  bring peek(celsius) {
    -50..0 => "freezing",
    1..15 => "cold",
    16..25 => "pleasant",
    26..35 => "warm",
    36..50 => "hot",
    _ => "extreme"
  }
}

nyan temps = [-10, 5, 20, 30, 42, 100]
each(temps, paw(t) { nya(to_string(t) + " C => " + classify_temp(t)) })
```

Output:

```text
-10 C => freezing
5 C => cold
20 C => pleasant
30 C => warm
42 C => hot
100 C => extreme
```

## 8. Chain Operations with Pipes

Process data through a pipeline:

```meow
meow double(x int) int { bring x * 2 }
meow add_one(x int) int { bring x + 1 }

# Build a pipeline
[1, 2, 3]
  |=| lick(double)
  |=| lick(add_one)
  |=| nya
# => [3, 5, 7]
```

Read a file, process it, and display:

```meow
nab "file"

file.stalk("names.txt")?
  |=| picky(paw(name) { len(name) > 0 })
  |=| lick(paw(name) { "Hello, " + name + "!" })
  |=| nya
```

## 9. Write Tests

### Basic test file (`math_test.nyan`)

```meow
nab "testing"

meow add(a int, b int) int {
  bring a + b
}

meow test_add() {
  expect(add(1, 2), 3, "1 + 2 = 3")
  expect(add(-1, 1), 0, "-1 + 1 = 0")
  expect(add(0, 0), 0, "0 + 0 = 0")
}

meow test_negative() {
  judge(add(-5, -3) == -8, "negative addition")
}
```

Run:

```bash
meow test math_test.nyan
```

### Output verification test

```meow
meow catwalk_greeting() {
  nya("Hello, Nyantyu!")
  nya("Welcome to Meow!")
  # Output:
  # Hello, Nyantyu!
  # Welcome to Meow!
}
```

### Testing error conditions

```meow
nab "testing"

meow safe_divide(a int, b int) int | furball {
  sniff (b == 0) {
    bring hiss("division by zero")
  }
  bring a / b
}

meow test_division_error() {
  nyan result = safe_divide(10, 0) ~> err { to_string(err) }
  expect(result, "Hiss! division by zero", "division by zero is a failure")
}

meow test_division_success() {
  expect(safe_divide(10, 2) ~> -1, 5, "10 / 2 = 5")
}
```

## 10. Type-Safe IDs with Collar

Prevent accidentally mixing different kinds of IDs:

```meow
collar UserId = int
collar ProductId = int

nyan user = UserId(1001)
nyan product = ProductId(2042)

nya(user)             # => UserId{value: 1001}
nya(product)          # => ProductId{value: 2042}
nya(user != product)  # => true — different collar types are never equal

# Extract the raw value when needed
nya("User #" + to_string(user.value))   # => User #1001
```

Combine with kitty for rich domain models:

```meow
collar Email = string
collar Age = int

kitty User {
  name: string
  age: int
  email: string
}

nyan email = Email("nyantyu@meow.cat")
nyan age = Age(3)
nyan nyantyu = User("Nyantyu", age.value, email.value)
nya(nyantyu)
```

## 11. Readable Units with Breed

Use `breed` to add meaning without runtime cost:

```meow
breed Celsius = float
breed Fahrenheit = float

meow to_fahrenheit(c Celsius) Fahrenheit {
  bring c * 9.0 / 5.0 + 32.0
}

nyan boiling Celsius = 100.0
nya(to_string(boiling) + " C = " + to_string(to_fahrenheit(boiling)) + " F")
# => 100 C = 212 F
```

## 12. Find Maximum in a List (curl pattern)

```meow
meow find_max(nums litter) int {
  bring curl(tail(nums), unwrap_or(head(nums), 0), paw(max, x) {
    peek(x > max) {
      yarn => x,
      _ => max
    }
  })
}

nyan numbers = [3, 7, 1, 9, 4, 6, 2, 8, 5]
nya("Max:", find_max(numbers))   # => Max: 9
```

Find minimum using the same pattern:

```meow
meow find_min(nums litter) int {
  bring curl(tail(nums), unwrap_or(head(nums), 0), paw(min, x) {
    peek(x < min) {
      yarn => x,
      _ => min
    }
  })
}

nyan numbers = [3, 7, 1, 9, 4, 6, 2, 8, 5]
nya("Min:", find_min(numbers))   # => Min: 1
```

## 13. Error Recovery with Handler

Handle different error scenarios:

```meow
nab "http"

pounce meow fetch_data(url string) string {
  bring http.pounce(url) ~> err {
    nya("Failed to fetch " + url + ":", err)
    "[]"
  }
}

nyan data = fetch_data("https://api.example.com/cats")
nya(data)
```

Handle the error with a block, and use its message:

```meow
meow risky_parse(input string) string | furball {
  sniff (len(input) == 0) {
    bring hiss("empty input")
  }
  bring input
}

nyan result = risky_parse("") ~> err {
  nya("Parse error handled:", err)
  "default"
}
nya(result)   # => default
```

Chained recovery:

```meow
nab "file"

pounce meow get_config() string {
  bring file.snoop("config.json") ~> err { file.snoop("config.default.json") } ~> "{}"
}
```

This tries `config.json` first, falls back to `config.default.json`, and finally returns `"{}"` if both fail.
