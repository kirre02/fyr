package scheduler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kirre02/fyr/internal/checker"
)

func TestRun(t *testing.T) {
	// 1. Start an httptest.NewServer that responds with 200. Close it with defer.
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer httpServer.Close()
	// 2. Create a context using context.WithCancel and defer cancel().
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// 3. Create the results channel.
	results := make(chan checker.Result)
	// 4. Start Run in a goroutine, using srv.Client(), []string{srv.URL},
	//    a short interval (e.g. 10 ms), and a timeout of 1 s.
	go Run(ctx, httpServer.Client(), []string{httpServer.URL}, 10*time.Millisecond, 1*time.Second, results)

	// 5. Read two results from the channel and verify that both have StatusUp.
	//    The first arrives immediately, the second after a tick.
	for i := 0; i < 2; i++ {
		result, ok := receive(t, results)
		if !ok {
			t.Fatal("results closed too early")
		}
		if result.Status != checker.StatusUp {
			t.Errorf("result.Status = %v, want %v", result.Status, checker.StatusUp)
		}
	}
	// 6. Call cancel().
	cancel()

	// 7. Read until the channel is closed.
	for {
		_, ok := receive(t, results)
		if !ok {
			break
		}
	}
}

func receive(t *testing.T, results <-chan checker.Result) (checker.Result, bool) {
	t.Helper()

	select {
	case r, ok := <-results:
		return r, ok
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for result")
		return checker.Result{}, false
	}
}
