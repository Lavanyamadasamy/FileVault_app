package service

import (
	"filevault/internal/dto"
	"filevault/internal/repo"
	"fmt"
	"io"
	"log"
	"path/filepath"
)

// HandleChunkUpload validates and stores the incoming chunk
func HandleChunkUpload(req dto.ChunkUploadRequest, chunk io.Reader) error {
	// Construct chunk directory path: /tmp/uploads/{userID}/{fileID}
	chunkDir := filepath.Join("/tmp/uploads", fmt.Sprintf("%d", req.UserID), req.FileID)

	// Delegate actual storage to repo layer
	if err := repo.SaveChunk(chunkDir, req.Index, chunk);
	 err != nil {
		log.Printf("Failed to save chunk %d for file %s (user %d): %v", req.Index, req.FileID, req.UserID, err)
		return fmt.Errorf("internal error: unable to store chunk")
	}

	log.Printf("Stored chunk %d for file %s (user %d)", req.Index, req.FileID, req.UserID)
	return nil
}
