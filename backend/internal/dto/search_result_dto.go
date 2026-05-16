package dto

// SearchResultDTO represents a file and a snippet of its extracted text.
type SearchResultDTO struct {
    FileName string `json:"file_name"`
    Snippet  string `json:"snippet"`
}
