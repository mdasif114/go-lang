# Learn and practise Go

A small, hands-on place to learn Go fundamentals. Install Go from
[go.dev/dl](https://go.dev/dl), then run the examples and tests from the
repository root:

```sh
go run .
go test ./...
```

## Learning path

Work through these topics in order, changing the examples and adding tests as
you go:

1. **Packages and functions** — start with `Greet` in `practice.go`.
2. **Types and expressions** — try `IsEven` with zero and negative numbers.
3. **Loops and variadic parameters** — trace how `Sum` handles each argument.
4. **Testing** — add cases to `practice_test.go`, then run `go test ./...`.
5. **Next steps** — practise slices, maps, structs, errors, interfaces, and
   goroutines by adding small functions and tests of your own.

To explore a function, edit its implementation, add a test for the behavior you
want, and run `go test ./...` again. You can also use `go doc .` to inspect the
package documentation.
