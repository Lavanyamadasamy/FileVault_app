package service

import (
	"filevault/internal/repo"
	"filevault/internal/storage"
	"fmt"
	"io"
	// "log"
	"path/filepath"
	"strings"
)

func GetFileStreamForPreview(filename string) (io.ReadCloser, string, error) {
    // Step 1: Validate file exists in DB
    fileMeta, err := repo.GetFileByName(filename)
    if err != nil || fileMeta == nil {
        return nil, "", fmt.Errorf("File not found in metadata")
    }

    // Step 2: Download from MinIO
    reader, err := storage.DownloadFromMinIO(filename)
    if err != nil {
        return nil, "", err
    }

    // Step 3: Detect MIME type
    ext := strings.ToLower(filepath.Ext(filename))
    var mimeType string
    switch ext {
    case ".pdf":
        mimeType = "application/pdf"
    case ".csv":
        mimeType = "text/plain"
    case ".txt":
        mimeType = "text/plain"
    default:
        mimeType = "application/octet-stream"
    }

    return reader, mimeType, nil
}
