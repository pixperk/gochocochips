# 140 · Build: tests that catch bugs (graded by mutation testing)  `[build]`

So far the tests graded you. Now **you write the tests**, and they get
graded by a technique called **mutation testing**: the grader runs your
test suite against the correct implementation (it must pass) and against
a set of subtly broken copies, the *mutants* (each must be caught). A test
suite that passes everything catches nothing.

Mutation testing is how teams find out whether 90% line coverage actually
means anything. Tools like `go-mutesting` and Google's internal mutation
testing at scale do this automatically.

## The function under test

```go
func ParseSize(s string) (int64, error)
```

Its specification:

1. Input is `<digits><unit>` with nothing else: no spaces, no sign, no
   decimal point. Digits are required.
2. Units, **case sensitive**:
   `B` = 1, `KiB` = 1024, `MiB` = 1024², `GiB` = 1024³,
   `KB` = 1000, `MB` = 1000², `GB` = 1000³.
   A unit is required: `"42"` is an error.
3. If the result would overflow `int64`, return an error.
4. All errors satisfy `errors.Is(err, ErrSyntax)` (the grader gives you
   `ErrSyntax`), and the returned size is 0 on error.

## What to build (in `suite.go`, package `mutation`)

```go
// T is the subset of *testing.T your suite may use.
type T interface {
    Errorf(format string, args ...any)
    Helper()
}

// CheckParseSize reports every way parse violates the specification.
func CheckParseSize(t T, parse func(string) (int64, error))
```

Write `T` exactly as above. `ErrSyntax` is declared in the grader's file.
Inside `CheckParseSize`, call `parse` with as many well-chosen inputs as
you like and call `t.Errorf` whenever the result is wrong. Think in
categories: every unit, binary vs decimal, case, missing parts, extra
characters, signs, the largest valid value, the smallest overflowing one,
zero, the empty string.

You cannot see the mutants (that would be cheating!), so read the spec
carefully. Each subtest of the grader is one mutant, so every bug class
you think of earns points.

## Done when

All grader subtests pass: zero complaints about the correct version, and
every mutant caught.
