«package pmap

import (
	"context"
	"sync"
)

// ParallelMap applies f to every item with bounded concurrency.
func ParallelMap[T, U any](ctx context.Context, items []T, workers int, f func(context.Context, T) (U, error)) ([]U, error) {
	workers = max(workers, 1)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make([]U, len(items))
	var (
		once     sync.Once
		firstErr error
		wg       sync.WaitGroup
	)
	idx := make(chan int)

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(idx)
		for i := range items {
			select {
			case idx <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range idx {
				if ctx.Err() != nil {
					continue
				}
				u, err := f(ctx, items[i])
				if err != nil {
					once.Do(func() { firstErr = err; cancel() })
					continue
				}
				results[i] = u
			}
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}
¦package pmap

// Read README.md, then build ParallelMap here.
»
