// A small web server in Go with only the standard library:
// a page, a JSON route and a health check.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var page = template.Must(template.New("home").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Go starter</title>
  <style>
    body { font-family: system-ui, sans-serif; max-width: 40rem; margin: 4rem auto; padding: 0 1.25rem; line-height: 1.6; color: #0a0a0c; }
    code { background: #f1f0f5; padding: 0.1rem 0.35rem; border-radius: 4px; }
    a { color: #5b21c9; }
    .small { font-size: 0.875rem; color: #555; }
  </style>
</head>
<body>
  <main>
    <h1>Your Go server is running</h1>
    <p>This page was rendered at <code>{{.}}</code>. Edit <code>main.go</code> and deploy again to change it.</p>
    <ul>
      <li><a href="/api/hello">/api/hello</a>: a JSON route</li>
      <li><a href="/health">/health</a>: the health check Dmaap waits for</li>
    </ul>
    <p class="small">Hosted on <a href="https://dmaap.com">Dmaap</a>. Docs: <a href="https://app.dmaap.com/docs">app.dmaap.com/docs</a></p>
  </main>
</body>
</html>`))

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func main() {
	mux := http.NewServeMux()

	// "/{$}" matches only the home page; other paths get a 404.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, time.Now().UTC().Format(time.RFC3339)); err != nil {
			log.Printf("render page: %v", err)
		}
	})
	mux.HandleFunc("GET /api/hello", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"message": "Hello from Go on Dmaap"})
	})
	// Dmaap sends visitors to a new version only after this answers with a status below 400.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})

	// Dmaap sets PORT. Listen on all addresses, not only localhost.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              "0.0.0.0:" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	// On a new deploy the old version gets SIGTERM: finish open requests, then exit.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
