package controller

import (
	"filevault/internal/service"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// DownloadFileHandler handles file download requests by streaming from MinIO
func DownloadFileHandler(w http.ResponseWriter, r *http.Request) {
    //Extract Filename from URL
    vars := mux.Vars(r)
    filename := vars["filename"]
    log.Println("Download endpoint hit for:", filename)

    // Delegate to service layer
    reader, mimeType, err := service.GetFileStreamForDownload(filename)
    if err != nil {
        http.Error(w, "File not found", http.StatusNotFound)
        return
    }
    defer reader.Close()

    // Set headers to trigger browser download
    w.Header().Set("Content-Disposition", "attachment; filename="+filename)
    w.Header().Set("Content-Type", mimeType)

    // Stream file content to response
    _, err = io.Copy(w, reader)
    if err != nil {
        log.Println("Failed to stream file:", err)
        http.Error(w, "Failed to stream file", http.StatusInternalServerError)
    }
}