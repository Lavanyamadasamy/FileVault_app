package controller

import (
	"encoding/json"
	"filevault/internal/dto"
	"filevault/internal/service"
	"log"
	"net/http"
)

// StitchFileHandler assembles chunks into a final file and triggers processing
func StitchFileHandler(w http.ResponseWriter, r *http.Request) {
    log.Printf("Stitch File Request: method=%s path=%s", r.Method, r.URL.Path)

    // Extract user ID from context
    userID, ok := r.Context().Value("userID").(uint)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // Decode request body
    var req dto.StitchRequest
    if err := json.NewDecoder(r.Body).Decode(&req);
     err != nil {
        log.Println("Invalid stitch request:", err)
        http.Error(w, "Invalid request format", http.StatusBadRequest)
        return
    }
    req.UserID = userID

    // Delegate to service layer
    storedFileName, fileID, err := service.StitchAndProcessFile(req)
    if err != nil {
        log.Println("Stitching failed:", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // Return enriched response
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "storedFileName": storedFileName,
        "fileID": fileID,
        "message": "File stitched and processing started",
    })
}

