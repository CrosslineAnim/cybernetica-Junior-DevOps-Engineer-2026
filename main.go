package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func helloWorld(w http.ResponseWriter, r *http.Request) {
	origin := getEnv("ALLOW_ORIGIN", "*")
	message := getEnv("RESPONSE_MESSAGE", "Service request succeeded!")

	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Write([]byte(message))
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

func ready(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ready"))
}

func main() {
	port := getEnv("PORT", "8000")

	mux := http.NewServeMux()
	mux.HandleFunc("/", loggingMiddleware(helloWorld))
	mux.HandleFunc("/health", loggingMiddleware(health))
	mux.HandleFunc("/ready", loggingMiddleware(ready))

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// run server in goroutine
	go func() {
		log.Printf("Starting server on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Listen error: %v", err)
		}
	}()

	// listen for shutdown signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop // wait here

	log.Println("Shutting down server...")

	// graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Shutdown error: %v", err)
	}

	log.Println("Server stopped")
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// capture status code
		rw := &responseWriter{ResponseWriter: w, statusCode: 200}

		next(rw, r)

		duration := time.Since(start)

		log.Printf("%s %s %d %v",
			r.Method,
			r.URL.Path,
			rw.statusCode,
			duration,
		)
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
