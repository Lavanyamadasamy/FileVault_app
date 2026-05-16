package model

type FileContent struct {
    ID            uint   `gorm:"primaryKey;autoIncrement"`
    FileID        uint   `gorm:"not null"` // Foreign key to File
    ExtractedText []byte `gorm:"type:bytea"` // Compressed text
    SearchVector  string `gorm:"type:tsvector"`
}
