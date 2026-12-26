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
	"github.com/kirre02/fyr/internal/config"
	"github.com/kirre02/fyr/internal/scheduler"
	"github.com/kirre02/fyr/internal/server"
	"github.com/kirre02/fyr/internal/storage"
	"github.com/kirre02/fyr/internal/store"
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(env("FYR_CONFIG", "fyr-config.json"))
	if err != nil {
		log.Fatal(err)
	}

	var db *storage.SQLite
	if path := os.Getenv("FYR_DB_PATH"); path != "" {
		db, err = storage.Open(path)
	} else {
		db, err = storage.NewSQLite()
	}
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	results := make(chan checker.Result)
	st := store.New(cfg.URLs)
	b := server.NewBroadcaster()

	go scheduler.Run(ctx, http.DefaultClient, cfg.URLs, cfg.Interval, cfg.Timeout, results)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for r := range results {
			dbCtx := context.WithoutCancel(ctx)

			if err := db.Save(dbCtx, r); err != nil {
				log.Println("save:", err)
			}

			pct, ok, err := db.Uptime(dbCtx, r.URL, time.Now().Add(-24*time.Hour))
			if err != nil {
				log.Println("uptime:", err)
			}
			r.Uptime, r.HasUptime = pct, ok

			st.Set(r)
			b.Notify()
		}
	}()

	srv := &http.Server{
		Addr:        env("FYR_ADDR", "localhost:8080"),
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

	log.Println("listening on", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}

	<-done
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
