# 046 · Build: your own errdefs package  `[build]`

Docker, containerd and Moby share a tiny package called `errdefs`.
Every layer can wrap its errors in a category, and the API layer maps
categories to HTTP status codes without knowing anything about the
layers below. You will build a small version of it.

## What to build (in `errdefs.go`, package `errdefs`)

1. **Category interfaces.** Declare three exported interfaces, each with
   a single marker method that takes nothing and returns nothing:
   - `ErrNotFound` with method `NotFound()`
   - `ErrInvalidParameter` with method `InvalidParameter()`
   - `ErrUnavailable` with method `Unavailable()`

2. **Wrappers.** For each category write a constructor that wraps an
   existing error and returns an `error` that:
   - has the category's marker method,
   - returns the **same message** as the wrapped error from `Error()`,
   - has `Unwrap() error` returning the wrapped error, so `errors.Is`
     still finds the original sentinel.

   Names: `NotFound(err error) error`, `InvalidParameter(err error) error`,
   `Unavailable(err error) error`.

   If the argument is `nil`, return `nil` (wrapping nothing is nothing).

   Tip: one small struct type per category, for example
   `type errNotFound struct{ error }`. Embedding `error` gives you
   `Error()` for free. Add the marker method and `Unwrap`.

3. **Checkers.** `IsNotFound(err error) bool`, `IsInvalidParameter`,
   `IsUnavailable`. They must work even when the categorised error is
   wrapped again further up, for example
   `fmt.Errorf("start container: %w", errdefs.NotFound(err))`.
   Use `errors.As` with the interface as the target.

4. **Status mapping.** `HTTPStatus(err error) int`:
   `nil` gives 200, not found 404, invalid parameter 400,
   unavailable 503, anything else 500.

5. **Retry policy.** `Retryable(err error) bool` is true only for
   unavailable errors. Retrying a 404 just makes it a slower 404.

## Done when

All tests in `errdefs_test.go` pass.
