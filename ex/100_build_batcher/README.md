# 100 · Build: a batcher (size OR time)  `[build]`

Batching is how systems turn many small writes into a few big ones:

- etcd batches backend transactions and commits every 100ms or 10k writes,
- Kafka producers wait up to `linger.ms` or `batch.size`,
- the Raft leader packs many proposals into one AppendEntries,
- LLM servers like vLLM batch requests onto the GPU (you simulated this in exercise 098).

The rule is always the same: **flush when the batch is full, or when the
oldest item has waited long enough**, whichever comes first.

## What to build (in `batcher.go`, package `batcher`)

```go
func New[T any](maxSize int, maxWait time.Duration, flush func([]T)) *Batcher[T]
func (b *Batcher[T]) Add(item T)
func (b *Batcher[T]) Close()
```

Step by step:

1. `New` creates the batcher and starts ONE background goroutine that owns
   the current batch. `Add` sends items to it over a channel. (No mutex
   needed when only one goroutine touches the batch.)

2. In the goroutine, loop with `select` over:
   - an incoming item: append it. If this was the first item of a new
     batch, start (or `Reset`) a timer for `maxWait`. If the batch now
     has `maxSize` items, flush immediately.
   - the timer firing: flush whatever is pending (if anything).
   - the items channel being closed (by `Close`): flush what is left,
     then exit.

3. "Flush" means: call `flush(batch)` with the pending items, then start
   a fresh batch. **Never pass the same backing array twice**: create a
   new slice after each flush (the callback may keep the old one).

4. `Close()` closes the items channel and **waits** until the goroutine
   has flushed the remainder and exited. After `Close` returns, every item
   added before it has been flushed exactly once, in order.

5. `flush` is only ever called from the background goroutine, so callers
   never see two flushes running at the same time.

Tip: a stopped timer whose channel you never receive from is fine since
Go 1.23. Create it with `time.NewTimer(maxWait)` and `Stop()` it right
away, then `Reset` when a batch starts.

## Done when

All tests pass (they run under `-race` when available).
