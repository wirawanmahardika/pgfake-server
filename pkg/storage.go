package pkg

import (
	"context"
	"fmt"
	"log"
	"pgfake/config"
	"time"

	"gocloud.dev/blob"
	_ "gocloud.dev/blob/s3blob" // S3 driver
)

type BlobStorage interface {
	Upload(filename string, file []byte) error
	GetPresignedUrl(filename string, expire time.Duration) (string, error)
	Delete(filename string) error
	Close() error
}

type BlobStorageImpl struct {
	bucket *blob.Bucket
}

func NewBlobStorage() BlobStorage {
	bucketName := config.AppConfig.AWSBucket
	endpoint := config.AppConfig.AWSEndpoint
	if bucketName == "" || endpoint == "" {
		panic("missing AWS_BUCKET or AWS_ENDPOINT in environment")
	}

	bucketURL := fmt.Sprintf("s3://%s?endpoint=%s", bucketName, endpoint)

	bucket, err := blob.OpenBucket(context.TODO(), bucketURL)
	if err != nil {
		panic("failed to open S3 bucket: %w" + err.Error())
	}

	return &BlobStorageImpl{bucket: bucket}
}

func (b *BlobStorageImpl) Upload(filename string, file []byte) error {
	ctx := context.TODO()
	log.Printf("Uploading %s to S3...", filename)

	err := b.bucket.WriteAll(ctx, filename, file, &blob.WriterOptions{
		ContentType: "application/octet-stream",
	})
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	log.Printf("Successfully uploaded %s", filename)
	return nil
}

func (b *BlobStorageImpl) GetPresignedUrl(filename string, expire time.Duration) (string, error) {
	ctx := context.TODO()
	url, err := b.bucket.SignedURL(ctx, filename, &blob.SignedURLOptions{
		Method: "GET",
		Expiry: expire,
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	return url, nil
}

func (b *BlobStorageImpl) Delete(filename string) error {
	ctx := context.TODO()
	err := b.bucket.Delete(ctx, filename)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	log.Printf("Deleted %s from S3", filename)
	return nil
}

func (b *BlobStorageImpl) Close() error {
	return b.bucket.Close()
}
