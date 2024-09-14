package minioService

import (
    "log"
    "github.com/minio/minio-go/v7"
    "github.com/minio/minio-go/v7/pkg/credentials"
    "context"
    "os"
)

// Initialize MinIO client
func initMinioClient() *minio.Client {
    minioClient, err := minio.New("localhost:9000", &minio.Options{
        Creds:  credentials.NewStaticV4("minioadmin", "minioadmin", ""),
        Secure: false,
    })
    if err != nil {
        log.Fatalf("Failed to initialize MinIO client: %v", err)
    }
    return minioClient
}

// Download the video file from MinIO
func DownloadVideoFromMinIO(minioClient *minio.Client, videoName string, outputPath string) error {
    ctx := context.Background()
    obj, err := minioClient.FGetObject(ctx, "videos", videoName, outputPath, minio.GetObjectOptions{})
    if err != nil {
        log.Fatalf("Failed to download video: %v", err)
        return err
    }
    log.Printf("Successfully downloaded video %s", videoName)
    return obj
}
