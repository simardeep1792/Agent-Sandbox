package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cloud.google.com/go/storage"
)

type GCSStorage struct {
	client *storage.Client
	bucket string
}

func NewGCSStorage(bucketName string) (*GCSStorage, error) {
	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	return &GCSStorage{
		client: client,
		bucket: bucketName,
	}, nil
}

func (s *GCSStorage) StoreResult(ctx context.Context, executionID string, result interface{}) error {
	objectName := fmt.Sprintf("executions/%s/result.json", executionID)
	
	bucket := s.client.Bucket(s.bucket)
	obj := bucket.Object(objectName)
	
	w := obj.NewWriter(ctx)
	w.ContentType = "application/json"
	
	if err := json.NewEncoder(w).Encode(result); err != nil {
		w.Close()
		return err
	}
	
	if err := w.Close(); err != nil {
		return err
	}
	
	// Set TTL
	_, err := obj.Update(ctx, storage.ObjectAttrsToUpdate{
		Metadata: map[string]string{
			"ttl": time.Now().Add(1 * time.Hour).Format(time.RFC3339),
		},
	})
	
	return err
}

func (s *GCSStorage) Close() error {
	return s.client.Close()
}