package repo

import (
	"errors"
	"filevault/internal/db"
	"filevault/internal/model"

	"gorm.io/gorm"
)

// InsertFileMetadata saves file info to the database using GORM
func InsertFileMetadata(file *model.File) error {
	// Use GORM to insert the File model instance into the database
	return db.DB.Create(&file).Error
}

// UpdateFileStatus sets the status of a file by its ID.
func UpdateFileStatus(fileID uint, status string) error {
	return db.DB.Model(&model.File{}).Where("id = ?", fileID).Update("status", status).Error
}

// GetFilesByUser retrieves all files uploaded by a specific user.
// Results are ordered by upload time in descending order (latest first).
func GetFilesByUser(userID uint) ([]model.File, error) {
	var files []model.File
	// Query the 'files' table for all records matching the given user ID
	err := db.DB.Where("user_id = ?", userID).Order("upload_time DESC").Find(&files).Error
	return files, err // Return the list of files or any query error
}

func GetFileByNameAndUser(filename string, userID uint) (*model.File, error) {
    var file model.File
    result := db.DB.Where("file_name = ? AND user_id = ?", filename, userID).First(&file)
    if result.Error != nil {
        if errors.Is(result.Error, gorm.ErrRecordNotFound) {
            return nil, nil
        }
        return nil, result.Error
    }
    return &file, nil
}

//To update the full-text search vector for a specific file after its text content has been extracted and decompressed
func UpdateSearchVector(fileID uint, decompressedText string) error {
    return db.DB.Exec(`
        UPDATE file_contents
        SET search_vector = to_tsvector('english', $1)
        WHERE file_id = $2
    `, decompressedText, fileID).Error
}





