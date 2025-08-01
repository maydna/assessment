package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
	"time"
)

func main() {
    port := os.Getenv("LISTEN_PORT")
    if port == "" {
        log.Fatal("LISTEN_PORT environment variable not set")
    }

    address := "0.0.0.0:" + port

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        now := time.Now().Format("2006-01-02 15:04:05")
        sourceIP := r.RemoteAddr

        if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
            sourceIP = fwd
        }

        log.Printf("Received hit at %s from %s", now, sourceIP)
        fmt.Fprintln(w, "Hello, World!")
    })

    log.Printf("Server listening on http://%s\n", address)
    err := http.ListenAndServe(address, nil)
    if err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}
