package dto

// StitchRequest represents the request to stitch a file from chunks
type StitchRequest struct {
    FileID string `json:"fileId"` // Unique ID for the file
    UserID uint   // Injected from context
    OriginalFilename string `json:"originalFileName"`
    Mode             string `json:"mode"`

}
