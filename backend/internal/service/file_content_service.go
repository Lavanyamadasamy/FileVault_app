package service

import (
	"filevault/internal/dto"
	"filevault/internal/model"
	"filevault/internal/repo"
	"log"
)

// SaveExtractedText converts DTO to model and stores it via repo.
func SaveExtractedText(input dto.FileContentDTO) error {
	content := model.FileContent{
		FileID:        input.FileID,
		ExtractedText: input.ExtractedText, // now compressed []byte
	}
	log.Printf("Saving FileContent: fileID=%d, compressedSize=%d bytes", input.FileID, len(input.ExtractedText))
	return repo.SaveOrUpdateFileContent(content)
}

// SearchFileContent delegates the search query to the repo layer.
func SearchFileContent(query string, userID uint) ([]dto.SearchResultDTO, error) {
	return repo.SearchByText(query, userID)
}
