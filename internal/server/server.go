package server

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/kirre02/fyr/internal/store"
)

//go:embed templates/index.html
var files embed.FS

var tmpl = template.Must(template.ParseFS(files, "templates/index.html"))

func Handler(s *store.Store, b *Broadcaster) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if err := tmpl.Execute(w, s.All()); err != nil {
			log.Println(err)
		}
	})
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming not supported", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")

		updates := b.Subscribe()
		defer b.Unsubscribe(updates)

		for {
			var buf bytes.Buffer
			if err := tmpl.ExecuteTemplate(&buf, "rows", s.All()); err != nil {
				log.Println(err)
				return
			}

			for _, line := range strings.Split(buf.String(), "\n") {
				fmt.Fprintf(w, "data: %s\n", line)
			}
			fmt.Fprint(w, "\n")
			flusher.Flush()

			select {
			case <-updates: // send again
			case <-r.Context().Done(): // browser disconnected
				return
			}
		}
	})
	return mux
}
