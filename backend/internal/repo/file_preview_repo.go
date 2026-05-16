package repo

import (
	"errors"
	"filevault/internal/db"
	"filevault/internal/model"

	"gorm.io/gorm"
)

// GetFileByName fetches file metadata from the database
func GetFileByName(filename string) (*model.File, error) {
    var file model.File
    err := db.DB.Where("file_name = ?", filename).First(&file).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, nil
        }
        return nil, err
    }
    return &file, nil
}
