package scheduler

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/kirre02/fyr/internal/checker"
)

func checkAll(
	ctx context.Context,
	client *http.Client,
	urls []string,
	timeout time.Duration,
	results chan<- checker.Result) {

	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			result := checker.Check(ctx, client, url)
			if errors.Is(result.Err, context.Canceled) {
				return
			}
			results <- result
		})
	}

	wg.Wait()
}

func Run(
	ctx context.Context,
	client *http.Client,
	urls []string,
	interval,
	timeout time.Duration,
	results chan<- checker.Result,
) {
	defer close(results)

	checkAll(ctx, client, urls, timeout, results)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			checkAll(ctx, client, urls, timeout, results)
		case <-ctx.Done():
			return
		}
	}
}
