package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kirre02/fyr/internal/checker"
	"github.com/kirre02/fyr/internal/scheduler"
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	urls := []string{"https://jsonplaceholder.typicode.com/posts", "https://go.dev", "https://github.com"}
	results := make(chan checker.Result)

	go scheduler.Run(ctx, http.DefaultClient, urls, 10*time.Second, 5*time.Second, results)

	for r := range results {
		fmt.Println(r.URL, r.Status, r.ResponseTime)
	}
}
