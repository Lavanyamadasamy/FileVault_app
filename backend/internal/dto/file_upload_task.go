package dto

import "time"

type FileUploadTask struct {
    UserID     uint
    FileName   string
    ObjectName string
    UploadedAt time.Time
}