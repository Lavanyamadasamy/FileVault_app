package model

import "time"

type File struct {
	ID           uint `gorm:"primaryKey"`
	UserID       uint
	FileName     string `gorm:"not null"`
	OriginalName string `gorm:"column:original_name"`
	FileType     string
	Size         int64
	Status       string
	UploadTime   time.Time
}
