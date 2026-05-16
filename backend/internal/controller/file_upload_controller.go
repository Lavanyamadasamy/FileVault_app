package controller

import (
	"encoding/json"
	"filevault/internal/service"
	"log"
	"net/http"

)

// GetFilesHandler returns all files uploaded by the authenticated user.
// It fetches file metadata from the service layer and responds with JSON.
func GetFilesHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("hit GetFilesHandler")
	userID := r.Context().Value("userID").(uint)

	files, err := service.FetchUserFiles(userID)
	if err != nil {
		http.Error(w, "Failed to fetch files", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}
