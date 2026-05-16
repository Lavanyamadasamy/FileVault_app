package service

import (
	"filevault/internal/dto"
	"filevault/internal/model"
	"filevault/internal/repo"
	"filevault/internal/storage"
	"fmt"
	"io"
	"log"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func normalizeFilename(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", " ")
	name = strings.ReplaceAll(name, " .", ".")
	name = strings.ReplaceAll(name, ". ", ".")
	return name
}

// StitchAndProcessFile assembles chunks, uploads final file, and triggers background processing
func StitchAndProcessFile(req dto.StitchRequest) (string, uint, error) {
	// Define paths
	chunkDir := filepath.Join("/tmp/uploads", fmt.Sprintf("%d", req.UserID), req.FileID)
	finalDir := filepath.Join("/tmp/final")
	finalPath := filepath.Join(finalDir, fmt.Sprintf("%d_%s", req.UserID, req.FileID))
	log.Println(req, "incoming req")

	// Detect MIME type
	ext := strings.ToLower(filepath.Ext(req.OriginalFilename))
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		switch ext {
		case ".pdf":
			mimeType = "application/pdf"
		case ".csv":
			mimeType = "text/csv"
		case ".txt":
			mimeType = "text/plain"
		default:
			mimeType = "application/octet-stream"
		}
	}

	// Ensure final directory exists
	if err := os.MkdirAll(finalDir, os.ModePerm); err != nil {
		return "", 0, fmt.Errorf("failed to create final directory: %v", err)
	}

	// Stitch chunks into final file
	finalFile, err := os.Create(finalPath)
	if err != nil {
		return "", 0, fmt.Errorf("failed to create final file: %v", err)
	}
	defer finalFile.Close()

	chunkCount := 0
	for {
		chunkPath := filepath.Join(chunkDir, fmt.Sprintf("%d.chunk", chunkCount))
		if _, err := os.Stat(chunkPath); os.IsNotExist(err) {
			break
		}

		chunk, err := os.Open(chunkPath)
		if err != nil {
			return "", 0, fmt.Errorf("failed to open chunk %d: %v", chunkCount, err)
		}

		_, err = io.Copy(finalFile, chunk)
		chunk.Close()
		if err != nil {
			return "", 0, fmt.Errorf("failed to write chunk %d: %v", chunkCount, err)
		}

		chunkCount++
	}

	// Upload stitched file to MinIO
	stat, err := finalFile.Stat()
	if err != nil {
		return "", 0, fmt.Errorf("failed to stat final file: %v", err)
	}
	size := stat.Size()
	finalFile.Seek(0, 0)
	var objectName string
	normalized := normalizeFilename(req.OriginalFilename)

	if req.Mode == "skip" {
		log.Printf("Skipping upload for %s (user %d)", normalized, req.UserID)
		return "", 0, nil
	}

	if req.Mode == "keepBoth" {
		timestamp := time.Now().Format("20060102-150405")
		objectName = fmt.Sprintf("%d_%s_%s", req.UserID, normalized, timestamp)
	} else {
		// Treat fresh uploads and 'replace' the same — use stable key
		objectName = fmt.Sprintf("%d_%s", req.UserID, normalized)
	}
	log.Printf("Upload mode: %s → objectName: %s", req.Mode, objectName)

	if err := storage.UploadToMinIO(finalFile, size, objectName); err != nil {
		return "", 0, fmt.Errorf("failed to upload stitched file: %v", err)
	}
	existing, err := repo.GetFileByNameAndUser(objectName, req.UserID)

	// Save metadata and retrieve inserted file record
	var file *model.File
	if existing != nil {
		err = repo.UpdateFileMetadata(existing.ID, size, mimeType, req.OriginalFilename)
		if err != nil {
			return "", 0, fmt.Errorf("failed to update file metadata: %v", err)
		}
		file = existing
	} else {
		file, err = repo.SaveFileMetadata(req.UserID, objectName, size, mimeType, req.OriginalFilename)
		if err != nil {
			return "", 0, fmt.Errorf("failed to save file metadata: %v", err)
		}
	}

	// Trigger background processing
	go ProcessFileUpload(objectName, size, stat.ModTime(), req.UserID, req.OriginalFilename)

	log.Printf("Stitched and queued file %s (user %d)", objectName, req.UserID)
	return objectName, file.ID, nil
}
