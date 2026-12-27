package storage

import (
	"context"
	"io"
)

// Object represents a stored binary object returned by ObjectStore.
type Object struct {
	Body        io.ReadCloser
	ContentType string
	Size        int64
}

// ObjectStore abstracts binary object persistence (S3/MinIO/R2 or local filesystem).
type ObjectStore interface {
	Put(ctx context.Context, key, contentType string, data []byte) error
	Get(ctx context.Context, key string) (*Object, error)
	Delete(ctx context.Context, key string) error
}
