package controller

import (
	"filevault/internal/events"
	"fmt"
	"net/http"
	"time"
)

func EventStreamHandler(w http.ResponseWriter, r *http.Request) {
    // Set headers for Server-Sent Events (SSE)
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")

    // Flush writer to send data immediately
    flusher, ok := w.(http.Flusher)
    if !ok {
        http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
        return
    }

    fmt.Println("SSE client connected")

    // Send initial ping to prevent early disconnect
    fmt.Fprintf(w, ": connected\n\n")
    flusher.Flush()

    // Keep-alive ticker
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()

    for {
        select {
        case msg := <-events.EventChannel:
            fmt.Fprintf(w, "data: %s\n\n", msg)
            flusher.Flush()

        case <-ticker.C:
            fmt.Fprintf(w, ": keep-alive\n\n")
            flusher.Flush()

        case <-r.Context().Done():
            fmt.Println("SSE client disconnected")
            return
        }
    }
}
