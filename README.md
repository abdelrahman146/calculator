# Calculator CLI

A tiny, fast command‑line calculator that evaluates mathematical expressions. Currently, it supports Postfix (Reverse Polish Notation, RPN) expressions with the basic arithmetic operators: +, -, *, /.

This is a proof‑of‑concept (POC) implemented in Go and powered by Cobra for the CLI.

## Features
- Evaluate Postfix (RPN) expressions
- Operators: +, -, *, /
- Graceful errors for invalid expressions and division by zero
- Simple, single binary usage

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


## Roadmap / Ideas
- Support for additional formats (e.g., infix with shunting‑yard, prefix)
- More operators and functions (power, modulo, unary operators)
- Configurable output precision
- Read expressions from stdin or a file
