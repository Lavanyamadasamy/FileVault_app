package repo

import (
	"errors"
	"filevault/internal/db"
	"filevault/internal/model"

	"gorm.io/gorm"
)

// GetFileForDownload checks if a file exists in the database by filename
func GetFileForDownload(filename string) (*model.File, error) {
    var file model.File
    err := db.DB.Where("file_name = ?", filename).First(&file).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, nil // File not found
        }
        return nil, err // DB error
    }
    return &file, nil
}
