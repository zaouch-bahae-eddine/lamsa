package minio

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioServiceInterface interface {
	DownloadFileFromMinIO(bucketName, objectName, outputPath string) error
}

type MinioService struct {
	MinioClient *minio.Client
}

// Initialize MinIO client
func NewMinioService() (MinioServiceInterface, error) {
	minioClient, err := minio.New(os.Getenv("MINIO_URL"), &minio.Options{
		Creds:  credentials.NewStaticV4(os.Getenv("MINIO_USER_NAME"), os.Getenv("MINIO_PASSWORD"), ""),
		Secure: false,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize MinIO client: %w", err)
	}
	return &MinioService{MinioClient: minioClient}, nil
}

func (m *MinioService) DownloadFileFromMinIO(bucketName, objectName, outputPath string) error {
	ctx := context.Background()

	// Get the object
	obj, err := m.MinioClient.GetObject(ctx, bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to get object: %w", err)
	}
	defer obj.Close()

	// Create the output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Copy the object content to the output file
	_, err = io.Copy(outFile, obj)
	if err != nil {
		return fmt.Errorf("failed to copy object content: %w", err)
	}

	return nil
}
