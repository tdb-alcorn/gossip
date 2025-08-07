# Gossip Lisp

A modern Lisp dialect written in Go, featuring a clean syntax with support for objects, functions, and a REPL environment.

## Getting Started

### Prerequisites

- Go 1.24.6 or later

### Installation

1. Clone the repository:
```bash
git clone https://github.com/tdb-alcorn/gossip.git
cd gossip
```

2. Build the project:
```bash
go build -o gossip cmd/gossip/main.go
```

3. Run the REPL:
```bash
./gossip
```

### Quick Example

Start the REPL and try these examples:

```lisp
gossip> 42
42

gossip> [+ 1 2 3]
6

gossip> [define factorial [lambda [n] [if [= n 0] 1 [* n [factorial [- n 1]]]]]]
function

gossip> [factorial 5]
120

gossip> {name: "Alice", age: 30}
{name: "Alice", age: 30}

gossip> [get {name: "Alice", age: 30} name:]
"Alice"
```

## Building the Project

### From Source

```bash
# Build the executable
go build -o gossip cmd/gossip/main.go

# Or build with specific flags
go build -ldflags="-s -w" -o gossip cmd/gossip/main.go
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests for a specific package
go test ./lib/eval
```

## Syntax Guide

Gossip Lisp uses a modern Lisp syntax with some unique features:

### Basic Values

```lisp
42          // Integer
3.14        // Float
"hello"     // String
true        // Boolean
false       // Boolean
nil         // Nil/Empty value
foo:        // Quoted symbol (returns the symbol as-is)
```

### Lists and Function Calls

Lists are enclosed in square brackets `[]`:

```lisp
[+ 1 2 3]           // Function call: (+ 1 2 3)
[define x 42]       // Special form: (define x 42)
[if [> x 0] 1 -1]  // Nested expressions
```

### Arithmetic Operations

```lisp
[+ 1 2 3]      // Addition: 6
[- 10 3]       // Subtraction: 7
[* 2 3 4]      // Multiplication: 24
[/ 10 2]       // Division: 5.0
```

### Comparison Operations

```lisp
[= 1 1]        // Equality: true
[< 1 2]        // Less than: true
[> 5 3]        // Greater than: true
```

### Variables and Definitions

```lisp
[define x 42]                    ; Define a variable
[define square [lambda [x] [* x x]]]  ; Define a function
```

### Lambda Functions

```lisp
[lambda [x y] [+ x y]]          ; Anonymous function
[define add [lambda [x y] [+ x y]]]  ; Named function
[add 3 4]                       ; Function call: 7
```

### Control Flow

```lisp
[if [> x 0] "positive" "negative"]  // Conditional
[if [= x 0] "zero" [if [> x 0] "positive" "negative"]]  // Nested if
```

### Lists and List Operations

```lisp
[cons 1 2]     // Create pair: [1 2]
[car [cons 1 2]]  // Get first element: 1
[cdr [cons 1 2]]  // Get rest: 2
```

### Objects

Gossip supports object literals with field access:

```lisp
{name: "Alice", age: 30}                    ; Object literal
[get {name: "Alice", age: 30} name:]       ; Field access: "Alice"
obj.name:                                   ; Alternative syntax (desugared to get)
```

### Comments

```lisp
// Single line comment
/* Multi-line
   comment */
```

## Available Functions

### Arithmetic Functions

- `+` - Addition: `[+ 1 2 3]` → `6`
- `-` - Subtraction: `[- 10 3]` → `7`
- `*` - Multiplication: `[* 2 3 4]` → `24`
- `/` - Division: `[/ 10 2]` → `5.0`

### Comparison Functions

- `=` - Equality: `[= 1 1]` → `true`
- `<` - Less than: `[< 1 2]` → `true`
- `>` - Less than: `[> 1 2]` → `false`

### List Functions

- `cons` - Create pair: `[cons 1 2]` → `[1 2]`
- `car` - Get first element: `[car [cons 1 2]]` → `1`
- `cdr` - Get rest: `[cdr [cons 1 2]]` → `2`

### Type Predicates

- `nil?` - Check if nil: `[nil? nil]` → `true`
- `number?` - Check if number: `[number? 42]` → `true`
- `string?` - Check if string: `[string? "hello"]` → `true`

### Object Functions

- `new` - Create object: `[new name: "Alice" age: 30]` → `{name: "Alice", age: 30}`
- `get` - Access object field: `[get obj name:]` → field value

### Output Functions

- `display` - Print values: `[display "Hello" "World"]`
- `newline` - Print newline: `[newline]`

### Special Forms

- `define` - Define variable or function: `[define x 42]`
- `lambda` - Create function: `[lambda [x y] [+ x y]]`
- `if` - Conditional: `[if condition then else]`
- `let` - Local bindings: `[let [[x 1] [y 2]] [+ x y]]`
- `quote` - Quote expression: `[quote [1 2 3]]`

## Examples

### Factorial Function

```lisp
[define factorial [lambda [n] 
  [if [= n 0] 
      1 
      [* n [factorial [- n 1]]]]]]

[factorial 5]  // → 120
```

### Fibonacci Function

```lisp
[define fib [lambda [n] 
  [if [< n 2] 
      n 
      [+ [fib [- n 1]] [fib [- n 2]]]]]]

[fib 10]  // → 55
```

### Object Manipulation

```lisp
[define person {name: "Alice", age: 30, city: "New York"}]
[get person name:]  // → "Alice"
person.name         // → "Alice"
[get person age:]   // → 30
person.age          // → 30
```

### List Operations

```lisp
[define list [cons 1 [cons 2 [cons 3 nil]]]]
[car list]        // → 1
[car [cdr list]]  // → 2
```

## Project Structure

```
gossip/
├── cmd/
│   └── gossip/
│       └── main.go          # REPL entry point
├── lib/
│   ├── eval/
│   │   ├── eval.go          # Evaluation engine
│   │   └── eval_test.go     # Tests
│   ├── lexer/
│   │   ├── lexer.go         # Tokenizer
│   │   └── lexer_test.go    # Tests
│   └── parser/
│       ├── parser.go         # Parser
│       └── parser_test.go    # Tests
├── go.mod                    # Go module file
└── README.md                # This file
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run the test suite
6. Submit a pull request

## License

This project is open source. Please check the LICENSE file for details.
