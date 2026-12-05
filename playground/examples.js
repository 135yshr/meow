"use strict";

const MEOW_EXAMPLES = [
    {
        name: "Hello World",
        code: `nya("Hello, World!")`
    },
    {
        name: "Fibonacci",
        code: `meow fib(n int) int {
    sniff (n <= 1) {
        n
    } scratch {
        fib(n - 1) + fib(n - 2)
    }
}

each(range(0, 11), paw(i) {
    nya(fib(i))
})`
    },
    {
        name: "FizzBuzz",
        code: `each(range(1, 21), paw(i) {
    sniff (i % 15 == 0) {
        nya("FizzBuzz")
    } scratch {
        sniff (i % 3 == 0) {
            nya("Fizz")
        } scratch {
            sniff (i % 5 == 0) {
                nya("Buzz")
            } scratch {
                nya(i)
            }
        }
    }
})`
    },
    {
        name: "List Operations",
        code: `nyan xs = [1, 2, 3, 4, 5]
nya("Original:", xs)

nyan doubled = lick(xs, paw(x int) { x * 2 })
nya("Doubled:", doubled)

nyan evens = picky(xs, paw(x int) { x % 2 == 0 })
nya("Evens:", evens)

nyan sum = curl(xs, 0, paw(acc int, x int) { acc + x })
nya("Sum:", sum)

# Pipe operator
nyan result = xs |=| picky(paw(x int) { x > 2 }) |=| lick(paw(x int) { x * 10 })
nya("Piped:", result)`
    },
    {
        name: "Kitty & Groom",
        code: `kitty Nyantyu {
    name: string
    age: int
}

groom Nyantyu {
    meow greet() string {
        "Meow! I am " + self.name
    }

    meow is_kitten() bool {
        self.age < 2
    }
}

nyan tama = Nyantyu("Tama", 3)
nyan chibi = Nyantyu("Chibi", 1)

nya(tama.greet())
nya(chibi.greet())
nya("Tama is kitten:", tama.is_kitten())
nya("Chibi is kitten:", chibi.is_kitten())`
    },
    {
        name: "Pattern Matching",
        code: `meow classify(n int) string {
    peek(n) {
        0 => "zero"
        1..9 => "single digit"
        10..99 => "double digit"
        _ => "big number"
    }
}

each(range(0, 6), paw(i) {
    nyan n = i * 25
    nya(n, "is", classify(n))
})`
    },
    {
        name: "Sum Kitty (Variants)",
        code: `kitty Shape {
    Circle(radius: float)
    Rect(w: float, h: float)
    Dot
}

meow area(s Shape) float {
    peek(s) {
        Circle(r) => 3.14 * r * r
        Rect(w, h) => w * h
        Dot => 0.0
    }
}

kitty Option {
    Some(value)
    None
}

meow describe(o Option) string {
    peek(o) {
        Some(n) sniff (n > 10) => "big " + to_string(n)
        Some(n) => "small " + to_string(n)
        None => "nothing"
    }
}

nya(area(Rect(2.0, 4.0)))
nya(describe(Some(42)))
nya(describe(None))`
    },
    {
        name: "Error Handling",
        code: `# A function that may fail says so with Result[T, E]: Ok holds the
# value, Err the reason.
meow divide(a int, b int) Result[int, string] {
    sniff (b == 0) {
        Err("division by zero")
    } scratch {
        Ok(a / b)
    }
}

# peek takes the two apart
nyan result = peek(divide(10, 0)) {
    Ok(v) => "value " + to_string(v),
    Err(e) => "caught: " + e
}
nya("Result:", result)

# unwrap_or provides a fallback
nyan safe = unwrap_or(divide(10, 0), 42)
nya("Safe value:", safe)

# ? hands an Err on to the caller, and carries on with an Ok
meow half_of_ratio(a int, b int) Result[int, string] {
    nyan q = divide(a, b)?
    Ok(q / 2)
}
nya("Ok:", unwrap_or(half_of_ratio(20, 2), 0))`
    },
    {
        name: "Collar (Newtype)",
        code: `collar UserId = int
collar Email = string

nyan id = UserId(42)
nyan email = Email("tama@meow.cat")

nya("User ID:", id.value)
nya("Email:", email.value)`
    },
    {
        name: "Pure Functions",
        code: `# Functions are pure by default: a function may only call other pure
# functions and side-effect-free builtins (len, lick, to_string, ...).
# A function that has side effects is marked with pounce.

meow inc(a int) int {
    a + 1
}

# Pure functions may call other pure functions and pure builtins.
meow bump_all(xs litter) litter {
    lick(xs, paw(x int) { inc(x) })
}

meow area(width int, height int) int {
    width * height
}

# pounce marks a function that has side effects, such as printing.
pounce meow show(label string, value int) {
    nya(label, value)
}

nya("Bumped:", bump_all([1, 2, 3]))
show("Area:", area(4, 5))

# Uncomment to see the checker reject a call with side effects:
# meow noisy(a int) int {
#     nya(a)
#     a
# }`
    }
];
