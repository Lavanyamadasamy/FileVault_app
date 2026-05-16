package controller

import (
	"filevault/internal/service"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// FilePreviewHandler serves the previewable content of a file by its filename.
// It supports PDF, TXT, and CSV files, and returns the file with the correct MIME type.
func FilePreviewHandler(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    filename := vars["filename"]
    log.Println("Preview endpoint hit for:", filename)

    // Delegate to service layer
    reader, mimeType, err := service.GetFileStreamForPreview(filename)
    if err != nil {
        http.Error(w, "File not found", http.StatusNotFound)
        return
    }
    defer reader.Close()

    w.Header().Set("Content-Type", mimeType)
    w.Header().Set("Content-Disposition", "inline; filename="+filename)
    _, err = io.Copy(w, reader)
    if err != nil {
        log.Println("Failed to stream file:", err)
        http.Error(w, "Failed to stream file", http.StatusInternalServerError)
    }
}
