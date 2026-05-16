package controller

import (
	"encoding/json"
	"filevault/internal/service"
	"log"
	"net/http"
)

// SearchHandler handles search queries across indexed file content.
// It expects a query param `q` and returns matching files + snippets.
func SearchHandler(w http.ResponseWriter, r *http.Request) {
    query := r.URL.Query().Get("q")
    if query == "" {
        http.Error(w, "Missing search query", http.StatusBadRequest)
        return
    }

    // Extract user ID from context
    userID, ok := r.Context().Value("userID").(uint)
    if !ok || userID == 0 {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    log.Println("SearchHandler triggered with query:", query, "for user:", userID)

    //  Pass userID to service layer
    results, err := service.SearchFileContent(query, userID)
    if err != nil {
        http.Error(w, "Search failed", http.StatusInternalServerError)
        return
    }

    log.Printf("Search returned %d results", len(results))
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(results)
}
