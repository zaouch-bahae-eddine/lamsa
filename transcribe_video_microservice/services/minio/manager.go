package minio

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"time"

	"path/filepath"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioServiceInterface interface {
	DownloadFileFromMinIO(bucketName, objectName, outputPath string) error
	UploadFileToMinIO(bucketName, objectName, filePath string) (string, error)
}

type MinioService struct {
	MinioClient *minio.Client
	Config      MinioConfig
}

// MinioConfig holds the configuration for MinIO service
type MinioConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSL          bool
	ExpiryTime      time.Duration // URL expiry time
}

// Initialize MinIO client
func NewMinioService(config MinioConfig) (MinioServiceInterface, error) {
	minioClient, err := minio.New(config.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.AccessKeyID, config.SecretAccessKey, ""),
		Secure: config.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize MinIO client: %w", err)
	}
	return &MinioService{
		MinioClient: minioClient,
		Config:      config,
	}, nil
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

// UploadFileToMinIO uploads a file from local path and returns the URL
func (m *MinioService) UploadFileToMinIO(bucketName, objectName, filePath string) (string, error) {
	ctx := context.Background()

	// Check if bucket exists, create if it doesn't
	exists, err := m.MinioClient.BucketExists(ctx, bucketName)
	if err != nil {
		return "", fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = m.MinioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return "", fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	// Open the file
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Get the file info
	fileInfo, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to get file info: %w", err)
	}

	// Get content type
	contentType := getContentType(filePath)

	// Upload the file with content type
	_, err = m.MinioClient.PutObject(
		ctx,
		bucketName,
		objectName,
		file,
		fileInfo.Size(),
		minio.PutObjectOptions{ContentType: contentType},
	)
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// Generate presigned URL
	presignedURL, err := m.GetFileURL(bucketName, objectName)
	if err != nil {
		return "", fmt.Errorf("failed to generate URL: %w", err)
	}

	return presignedURL, nil
}

// getContentType determines the content type based on file extension
func getContentType(filePath string) string {
	ext := filepath.Ext(filePath)
	switch ext {
	case ".mp4":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	default:
		return "application/octet-stream"
	}
}

// GetFileURL generates a presigned URL for the given file
func (m *MinioService) GetFileURL(bucketName, objectName string) (string, error) {
	// Generate presigned URL
	reqParams := make(url.Values)
	presignedURL, err := m.MinioClient.PresignedGetObject(
		context.Background(),
		bucketName,
		objectName,
		m.Config.ExpiryTime,
		reqParams,
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return presignedURL.String(), nil
}
