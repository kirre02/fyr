package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kirre02/fyr/internal/checker"
	"github.com/kirre02/fyr/internal/scheduler"
	"github.com/kirre02/fyr/internal/server"
	"github.com/kirre02/fyr/internal/storage"
	"github.com/kirre02/fyr/internal/store"
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	urls := []string{"https://jsonplaceholder.typicode.com/posts", "https://go.dev", "https://github.com"}
	db, err := storage.NewSQLite()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	results := make(chan checker.Result)
	st := store.New(urls)
	b := server.NewBroadcaster()

	go scheduler.Run(ctx, http.DefaultClient, urls, 10*time.Second, 5*time.Second, results)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for r := range results {
			st.Set(r)
			b.Notify()
			if err := db.Save(ctx, r); err != nil {
				log.Println("save:", err)
			}
		}
	}()

	srv := &http.Server{
		Addr:        "localhost:8080",
		Handler:     server.Handler(st, b),
		BaseContext: func(l net.Listener) context.Context { return ctx },
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Println("shutdown:", err)
		}
	}()

	log.Println("listening on http://localhost:8080")
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}

	<-done
}
