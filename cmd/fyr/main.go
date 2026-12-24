package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/kirre02/fyr/internal/checker"
)

func main() {
	url := "https://jsonplaceholder.typicode.com/posts"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result := checker.Check(ctx, http.DefaultClient, url)

	fmt.Printf("%s is %s (%d) in %s\n",
		result.URL, result.Status, result.StatusCode, result.ResponseTime)
	if result.Err != nil {
		fmt.Println("error:", result.Err)
	}
}
