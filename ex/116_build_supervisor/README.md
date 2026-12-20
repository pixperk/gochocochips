# 116 · Build: a supervisor with backoff  `[build]`

Long-running services crash. Erlang's answer is supervision trees, and Go
ports it in libraries like `thejerf/suture`. Kubernetes does it at the
process level: CrashLoopBackOff restarts a container with exponential
backoff (10s, 20s, 40s ... capped at 5 minutes).

You will write the in-process version: run a service, restart it when it
fails or panics, back off between restarts, give up after too many, and
stop instantly when the context is canceled.

## API (in `supervisor.go`, package `supervisor`)

```go
type Service func(ctx context.Context) error

type Policy struct {
    Initial     time.Duration // first delay
    Max         time.Duration // delay cap
    MaxRestarts int           // give up after this many restarts (0 = never restart)
}

type Event struct {
    Restart int           // 1 for the first restart, 2 for the second...
    Err     error         // why it stopped
    Delay   time.Duration // how long we wait before this restart
}

var ErrTooManyRestarts = errors.New("too many restarts")

func Run(ctx context.Context, svc Service, p Policy, onEvent func(Event)) error
```

## Behaviour, step by step

1. Call `svc(ctx)`.
2. If it returns `nil`, the service finished on purpose: `Run` returns `nil`.
3. If it **panics**, recover and treat it like an error whose message
   starts with `panic: ` (use `fmt.Errorf("panic: %v", r)`).
   Tip: run each attempt in a small helper with a deferred `recover`.
4. If `ctx` is done (check `ctx.Err()` after the attempt), return
   `ctx.Err()` without restarting.
5. Otherwise it failed. If you already did `MaxRestarts` restarts, return
   an error that wraps BOTH `ErrTooManyRestarts` and the last error.
   (`fmt.Errorf("%w: %w", ErrTooManyRestarts, err)` works since Go 1.20.)
6. Compute the delay: `Initial` for the first restart, doubling each time,
   never above `Max`.
7. Call `onEvent(Event{...})` if it is not nil.
8. Wait for the delay with a `select` that also watches `ctx.Done()`; if
   the context ends during the wait, return `ctx.Err()` immediately.
9. Go to step 1.

## Done when

All tests pass. Bonus (ungraded): add "reset the backoff if the service
ran successfully for longer than X", which real supervisors do.
