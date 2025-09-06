# Calculator CLI

A tiny, fast command‑line calculator that evaluates mathematical expressions. Currently, it supports Postfix (Reverse Polish Notation, RPN) expressions with the basic arithmetic operators: +, -, *, /.

This is a proof‑of‑concept (POC) implemented in Go and powered by Cobra for the CLI.

## Features
- Evaluate Postfix (RPN) expressions
- Operators: +, -, *, /
- Graceful errors for invalid expressions and division by zero
- Simple, single binary usage

## Requirements
- Go 1.21+ (earlier versions may work but are not tested)

## Installation

Option 1: Go install (from source)
- Ensure your `GOBIN` is on your PATH.
- Run:

```
go install ./...
```

This builds and installs the `calculator` binary into your `GOBIN`.

Option 2: Build locally

```
go build -o calculator
```

Then run with `./calculator`.

## Usage

Basic syntax:

```
calculator [flags] "<expression>"
```

- expression: A Postfix (RPN) expression where tokens are space‑separated.
- flags:
  - `-f, --format string`  Expression format (default: `postfix`). Currently only `postfix` is supported.

Examples:

- Addition: 1 2 + → (1 + 2)
```
calculator "1 2 +"
# Output: 1 2 + = 3.00
```

- Mixed operations: (3 + 4) * 2 → Postfix: `3 4 + 2 *`
```
calculator "3 4 + 2 *"
# Output: 3 4 + 2 * = 14.00
```

- Division: 10 / 4 (with two decimal precision in output)
```
calculator "10 4 /"
# Output: 10 4 / = 2.50
```

- Using the explicit format flag (currently redundant as postfix is the default):
```
calculator -f postfix "5 1 2 + 4 * + 3 -"
# Output: 5 1 2 + 4 * + 3 - = 14.00
```

## Error handling
- Empty or missing expression → prints: "please provide a mathematical operation"
- Invalid tokens or operators → prints a descriptive error, e.g., `invalid operator "x"`
- Not enough operands for an operator → `unable to evaluate incorrect expression`
- Extra operands left on the stack → `unable to evaluate incorrect expression`
- Division by zero → `division by zero`

## How it works (quick overview)
- The CLI (Cobra) reads the expression and the `--format` flag.
- For `postfix` format, the calculator reads tokens left‑to‑right:
  - Numbers are pushed onto a stack.
  - Operators pop two numbers (a, b), compute `a <op> b`, and push the result back.
- At the end, a single value must remain on the stack. That value is the result.

## Development

Run locally:
```
go run . "3 4 + 2 *"
```

Run with verbose errors during iteration by simply passing invalid inputs to see diagnostics.

Project layout:
- `cmd/` – CLI commands (Cobra root command)
- `internal/calculator/` – Core calculation logic
  - `calculator.go` – Interfaces, operators, formats
  - `postfix_calculator.go` – Postfix implementation
- `main.go` – Entrypoint that invokes the root command

## Testing

This repo currently does not include unit tests. Suggested areas to test:
- Operator parsing and evaluation (including division by zero)
- Postfix happy paths and malformed expressions
- CLI behavior for missing args and error messages

You can create tests under `internal/calculator` using Go’s testing package, e.g., `internal/calculator/postfix_calculator_test.go`.

## Roadmap / Ideas
- Support for additional formats (e.g., infix with shunting‑yard, prefix)
- More operators and functions (power, modulo, unary operators)
- Configurable output precision
- Read expressions from stdin or a file

## License

This project is licensed under the terms of the LICENSE file in this repository.
