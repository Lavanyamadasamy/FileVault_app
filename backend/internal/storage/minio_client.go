package storage

import (
	"context"
	"io"
	"log"
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var (
    MinioClient *minio.Client
    BucketName  = "filevault" 
)

func InitMinIO() {
    endpoint := os.Getenv("MINIO_ENDPOINT")
    accessKey := os.Getenv("MINIO_ACCESS_KEY")
    secretKey := os.Getenv("MINIO_SECRET_KEY")

    client, err := minio.New(endpoint, &minio.Options{
        Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
        Secure: false,
    })
    if err != nil {
        log.Fatalf("Failed to initialize MinIO client: %v", err)
    }

    MinioClient = client // ✅ Assign to global variable

    log.Println("MinIO client initialized with endpoint:", endpoint)

    ctx := context.Background()
    exists, err := MinioClient.BucketExists(ctx, BucketName)
    if err != nil {
        log.Fatalf("Failed to check bucket existence: %v", err)
    }
    if !exists {
        err = MinioClient.MakeBucket(ctx, BucketName, minio.MakeBucketOptions{})
        if err != nil {
            log.Fatalf("Failed to create bucket: %v", err)
        }
        log.Println("Bucket created:", BucketName)
    }
}


// UploadToMinIO uploads a file stream to the 'filevault' bucket in MinIO.
//
// Parameters:
// - file: the file content as an io.Reader stream
// - size: the total size of the file in bytes
// - objectName: the name/key to assign to the object in MinIO
//
// Behavior:
// - Initializes a MinIO client
// - Uploads the file to the specified bucket using PutObject
// - Sets content type as 'application/octet-stream' for generic binary files
// - Logs success or failure
func UploadToMinIO(file io.Reader, size int64, objectName string) error {
    _, err := MinioClient.PutObject(context.Background(), BucketName, objectName, file, size, minio.PutObjectOptions{
        ContentType: "application/octet-stream",
    })
    if err != nil {
        log.Println("MinIO upload failed:", err)
        return err
    }
    log.Println("File uploaded to MinIO:", objectName)
    return nil
}

func DownloadFromMinIO(objectName string) (io.ReadCloser, error) {
    object, err := MinioClient.GetObject(context.Background(), BucketName, objectName, minio.GetObjectOptions{})
    if err != nil {
        log.Println("MinIO download failed:", err)
        return nil, err
    }
    return object, nil
}

