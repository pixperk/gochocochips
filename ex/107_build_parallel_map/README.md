# 107 · Build: ParallelMap with context  `[build]`

You will write the function every Go codebase eventually grows a copy of:
apply `f` to every item, with at most `workers` running at once, keep
results in input order, and stop everything on the first error.
It combines chapter 09 (bounded parallelism, errgroup) with chapter 10
(context cancellation).

```go
func ParallelMap[T, U any](
    ctx context.Context,
    items []T,
    workers int,
    f func(ctx context.Context, item T) (U, error),
) ([]U, error)
```

Write it in `pmap.go`, package `pmap`. Use only the standard library
(no `errgroup` import, you built its core in exercise 094).

## Requirements

1. **Order.** `results[i]` must be `f(items[i])`, no matter which worker
   finished first. Preallocate `make([]U, len(items))` and write by index.

2. **Bounded.** Never more than `workers` calls to `f` at the same time.
   If `workers < 1`, treat it as 1.

3. **First error wins.** When any `f` returns an error:
   - cancel the context passed to the other calls (derive one with
     `context.WithCancel`),
   - do not start any more items,
   - return `nil` and that first error (not a later one, not a
     `context.Canceled` caused by your own cancellation).

4. **Parent cancellation.** If the caller's `ctx` is canceled before or
   during the work, stop starting new items and return `nil, ctx.Err()`
   (unless an `f` error happened first).

5. **No leaks.** When `ParallelMap` returns, every goroutine it started has
   exited. Use a `sync.WaitGroup`.

6. Empty input returns an empty (non-nil or nil, both fine) slice and `nil`.

Suggested shape: a feeder goroutine sends indexes into a channel and stops
early when the derived ctx is done; `workers` goroutines range over that
channel; a `sync.Once` records the first error and calls `cancel`.

## Done when

All tests pass under `-race`.
