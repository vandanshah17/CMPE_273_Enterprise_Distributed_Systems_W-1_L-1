package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func setupLogging(fname string) {
	f, err := os.OpenFile(fname, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("failed to open log file %s: %v", fname, err)
	}
	mw := io.MultiWriter(os.Stdout, f)
	log.SetOutput(mw)
}

func health(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	log.Printf("service=A endpoint=/health status=ok latency_ms=%d", time.Since(start).Milliseconds())
}

func echo(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	msg := r.URL.Query().Get("msg")
	_ = json.NewEncoder(w).Encode(map[string]string{"echo": msg})
	log.Printf("service=A endpoint=/echo status=ok latency_ms=%d", time.Since(start).Milliseconds())
}

func main() {
	setupLogging("serviceA.log")
	http.HandleFunc("/health", health)
	http.HandleFunc("/echo", echo)
	log.Println("service=A listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}