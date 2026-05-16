package dto

type FileUploadResult struct {
	FileName string `json:"filename"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
	FileID   uint   `json:"file_id,omitempty"`
}

type FileResponse struct {
	ID           uint   `json:"id"`
	FileName     string `json:"file_name"`
	OriginalName string `json:"original_name"`
	FileType     string `json:"file_type"`
	Size         int64  `json:"size"`
	Status       string `json:"status"`
	UploadTime   string `json:"upload_time"`
}
