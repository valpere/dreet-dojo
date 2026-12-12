package kata

import "context"

// Run calls fn for every job with bounded concurrency.
func Run(ctx context.Context, workers int, jobs []int, fn func(context.Context, int) error) error {
	// TODO
	return nil
}
