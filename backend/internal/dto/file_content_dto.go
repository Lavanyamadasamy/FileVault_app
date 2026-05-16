package dto

// FileContentDTO carries the data needed to store extracted text.
type FileContentDTO struct {
    FileID        uint   // ID of the uploaded file
    ExtractedText  []byte // Text extracted from the file
}
