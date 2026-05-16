package repo

import (
	"filevault/internal/db"
	"filevault/internal/model"
	"time"
)

// SaveFileMetadata inserts file info into the files table using GORM
func SaveFileMetadata(userID uint, storedName string, size int64, mimeType string, originalName string) (*model.File, error) {
	file := &model.File{
		UserID:       userID,
		FileName:     storedName,
		OriginalName: originalName,
		Size:         size,
		FileType:     mimeType,
		UploadTime:   time.Now(),
	}
	if err := db.DB.Create(file).Error; err != nil {
		return nil, err
	}
	return file, nil
}

func UpdateFileMetadata(fileID uint, size int64, mimeType string, originalName string) error {
	return db.DB.Model(&model.File{}).
		Where("id = ?", fileID).
		Updates(map[string]interface{}{
			"size":          size,
			"file_type":     mimeType,
			"original_name": originalName,
			"upload_time":   time.Now(),
		}).Error
}
