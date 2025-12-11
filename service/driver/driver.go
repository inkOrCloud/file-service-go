package driver

import (
	"context"
	"time"
)

type FileManagerDriver interface {
	GetFileReadUrl(ctx context.Context, path string, preSigned bool, expire time.Time) (string, error)
	GetFilePutUrl(ctx context.Context, path string, expire time.Time) (string, error)
	DeleteFile(ctx context.Context, path string) error
	Close() error
}
