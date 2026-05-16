package controller

import (
	"filevault/internal/dto"
	"filevault/internal/service"
	"log"
	"net/http"
	"strconv"
)

// UploadChunkHandler receives a single chunk from the frontend
func UploadChunkHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Chunk Upload Request: method=%s path=%s", r.Method, r.URL.Path)

	// Extract user ID from context (set by auth middleware)
	userID, ok := r.Context().Value("userID").(uint)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse multipart form data
	if err := r.ParseMultipartForm(10 << 20);
	 err != nil {
		log.Println("Failed to parse multipart form:", err)
		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}

	// Extract chunk file
	chunk, _, err := r.FormFile("chunk")
	if err != nil {
		log.Println("Missing chunk file:", err)
		http.Error(w, "Missing chunk file", http.StatusBadRequest)
		return
	}
	defer chunk.Close()

	// Extract metadata
	fileID := r.FormValue("fileId")
	indexStr := r.FormValue("index")
	index, err := strconv.Atoi(indexStr)
	if err != nil {
		log.Println("Invalid chunk index:", err)
		http.Error(w, "Invalid chunk index", http.StatusBadRequest)
		return
	}

	// Delegate to service layer
	req := dto.ChunkUploadRequest{FileID: fileID, Index: index, UserID: userID}
	if err := service.HandleChunkUpload(req, chunk); err != nil {
		log.Println("Chunk upload failed:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Respond with success
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Chunk uploaded successfully"))
}
