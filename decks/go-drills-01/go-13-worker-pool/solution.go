package kata

import (
	"context"
	"sync"
)

// Run calls fn for every job with bounded concurrency.
func Run(ctx context.Context, workers int, jobs []int, fn func(context.Context, int) error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	queue := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for job := range queue {
				if ctx.Err() != nil {
					continue
				}
				if err := fn(ctx, job); err != nil {
					cancel(err)
				}
			}
		})
	}
	for _, job := range jobs {
		if ctx.Err() != nil {
			break
		}
		queue <- job
	}
	close(queue)
	wg.Wait()
	return context.Cause(ctx)
}
