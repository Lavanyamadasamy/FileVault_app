package dto

type UploadStatsDTO struct {
    FileCount int   `json:"file_count"`
    TotalSize int64 `json:"total_size"`
}