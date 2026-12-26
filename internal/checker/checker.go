package checker

import (
	"context"
	"net/http"
	"time"
)

type Status string

const (
	StatusUp       Status = "up"
	StatusChecking Status = "checking"
	StatusDown     Status = "down"
)

type Result struct {
	URL          string
	Status       Status
	StatusCode   int
	Uptime       float64
	HasUptime    bool
	ResponseTime time.Duration
	CheckedAt    time.Time
	Err          error
}

func Check(ctx context.Context, client *http.Client, url string) Result {
	result := Result{URL: url, Status: StatusDown, CheckedAt: time.Now()}

	req, err := http.NewRequestWithContext(ctx, "GET", url, http.NoBody)
	if err != nil {
		result.Err = err
		return result
	}

	start := time.Now()
	res, err := client.Do(req)
	result.ResponseTime = time.Since(start)
	if err != nil {
		result.Err = err
		return result
	}
	defer res.Body.Close()

	result.StatusCode = res.StatusCode
	if res.StatusCode >= 200 && res.StatusCode < 400 {
		result.Status = StatusUp
	}

	return result
}
