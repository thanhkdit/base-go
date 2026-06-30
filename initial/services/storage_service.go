package services

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go-base-api/app/shared/services/third_services"
	"go-base-api/global"
	"go-base-api/global/global_services"
	"log"
)

func InitStorageService() {
	awsConfig, err := loadAWSConfig()
	if err != nil {
		log.Fatalf("Failed to load AWS config: %v", err)
	}

	// Khởi tạo S3Service
	global_services.StorageService = third_services.NewStorageService(awsConfig.S3Client, awsConfig.BucketName, awsConfig.Region)

}

type AWSConfig struct {
	S3Client   *s3.Client
	BucketName string
	Region     string
}

// LoadAWSConfig tải cấu hình AWS từ file .env
func loadAWSConfig() (*AWSConfig, error) {
	awsAccessKey := global.Config.S3.AwsAccessKeyID
	awsSecretKey := global.Config.S3.AwsSecretAccessKey
	awsRegion := global.Config.S3.AwsRegion
	bucketName := global.Config.S3.AwsS3Bucket

	if awsAccessKey == "" || awsSecretKey == "" || awsRegion == "" || bucketName == "" {
		log.Fatalf("Missing AWS configuration in environment variables")
	}

	// Tạo cấu hình AWS với thông tin xác thực
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(awsRegion),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(awsAccessKey, awsSecretKey, "")),
	)
	if err != nil {
		return nil, err
	}

	// Tạo client S3
	s3Client := s3.NewFromConfig(cfg)

	return &AWSConfig{
		S3Client:   s3Client,
		BucketName: bucketName,
		Region:     awsRegion,
	}, nil
}
