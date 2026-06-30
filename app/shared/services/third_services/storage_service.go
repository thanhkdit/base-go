package third_services

import (
	"bytes"
	"context"
	"fmt"
	"go-base-api/app/helpers"
	"mime/multipart"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// StorageService quản lý thao tác với S3
type StorageService struct {
	Client     *s3.Client
	BucketName string
	Region     string
}

// NewStorageService khởi tạo một service S3
func NewStorageService(client *s3.Client, bucketName, region string) *StorageService {
	return &StorageService{
		Client:     client,
		BucketName: bucketName,
		Region:     region,
	}
}

// UploadFile tải file lên S3 từ multipart.FileHeader
func (s *StorageService) UploadFile(file *multipart.FileHeader, filePath string) (string, error) {
	filePath = helpers.TrimSlashes(filePath)

	// Mở file
	f, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	// Đọc nội dung file
	buf := new(bytes.Buffer)
	if _, err = buf.ReadFrom(f); err != nil {
		return "", fmt.Errorf("failed to read file content: %w", err)
	}

	// Lấy Content-Type
	contentType := file.Header.Get("Content-Type")

	// Upload file
	return s.UploadFileByBytes(buf.Bytes(), filePath, contentType)
}

// UploadFileByBytes tải file lên S3 từ byte array
func (s *StorageService) UploadFileByBytes(data []byte, filePath string, contentType string) (string, error) {
	filePath = helpers.TrimSlashes(filePath)

	_, err := s.Client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:      &s.BucketName,
		Key:         &filePath,
		Body:        bytes.NewReader(data),
		ContentType: &contentType,
		ACL:         types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// Trả về URL của tệp
	return s.GetFileURL(filePath), nil
}

// DownloadFile tải file từ S3
func (s *StorageService) DownloadFile(key string) ([]byte, error) {
	key = helpers.TrimSlashes(key)

	output, err := s.Client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: &s.BucketName,
		Key:    &key,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to download file: %w", err)
	}
	defer output.Body.Close()

	// Đọc nội dung file
	buf := new(bytes.Buffer)
	if _, err = buf.ReadFrom(output.Body); err != nil {
		return nil, fmt.Errorf("failed to read file content: %w", err)
	}
	return buf.Bytes(), nil
}

// DeleteFile xóa file trong S3
func (s *StorageService) DeleteFile(key string) error {
	key = helpers.TrimSlashes(key)

	_, err := s.Client.DeleteObject(context.TODO(), &s3.DeleteObjectInput{
		Bucket: &s.BucketName,
		Key:    &key,
	})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// GetFileURL trả về URL công khai của file trong S3
func (s *StorageService) GetFileURL(key string) string {
	key = helpers.TrimSlashes(key)

	return fmt.Sprintf(s.GetBaseUrl()+"/%s", key)
}

// GetBaseUrl trả về URL công khai của file trong S3
func (s *StorageService) GetBaseUrl() string {
	return fmt.Sprintf("https://s3.%s.amazonaws.com/%s", s.Region, s.BucketName)
}

// ListFiles lấy danh sách file trong bucket
func (s *StorageService) ListFiles(prefix string) ([]types.Object, error) {
	output, err := s.Client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: &s.BucketName,
		Prefix: &prefix,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}
	return output.Contents, nil
}
