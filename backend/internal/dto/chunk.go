package dto

// ChunkUploadRequest represents the incoming chunk metadata
type ChunkUploadRequest struct {
    FileID string `form:"fileId"`  // Unique ID for the file being uploaded
    Index  int    `form:"index"`   // Chunk index (0-based)
	UserID uint   // ID of the user uploading the chunk 
}