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
        bring n
    }
    bring fib(n - 1) + fib(n - 2)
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
        bring "Meow! I am " + self.name
    }

    meow is_kitten() bool {
        bring self.age < 2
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
    bring peek(n) {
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
    bring peek(s) {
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
    bring peek(o) {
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
        code: `# gag catches errors and returns Furball
nyan result = gag(paw() { hiss("something broke") })
nya("Result:", result)
nya("Is error?", is_furball(result))

# ~> operator provides fallback
nyan safe = hiss("oops") ~> 42
nya("Safe value:", safe)

# ~> with a handler block
nyan handled = hiss("fail") ~> err { "recovered" }
nya("Handled:", handled)`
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
    bring a + 1
}

# Pure functions may call other pure functions and pure builtins.
meow bump_all(xs litter) litter {
    bring lick(xs, paw(x int) { inc(x) })
}

meow area(width int, height int) int {
    bring width * height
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
#     bring a
# }`
    }
];
