package s3

import (
	"context"
	"file-service-go/service/driver"
	"log/slog"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Driver struct {
	client *minio.Client
	config *Config
}

func (d *Driver) DeleteFile(ctx context.Context, path string) error {
	slog.Debug("[s3 manager driver]delete file called", "path", path)
	err := d.client.RemoveObject(ctx, d.config.BucketName, path, minio.RemoveObjectOptions{})
	if err != nil {
		slog.Warn("delete file fail", "path", path, "error", err)
		return err
	}
	slog.Debug("delete file success", "path", path)
	return nil
}

func (d *Driver) GetFileReadUrl(ctx context.Context, path string, preSigned bool, expire time.Time) (string, error) {
	slog.Debug("get file read url called", "path", path, "preSigned", preSigned, "expire", expire)
	if preSigned {
		link, err := d.client.PresignedGetObject(ctx, d.config.BucketName, path, time.Until(expire), nil)
		if err != nil {
			slog.Warn("get file read url fail, failed to generate presigned URL", "error", err)
			return "", err
		}
		slog.Debug("get file read url success", "url", link.String())
		return link.String(), nil
	}
	link := d.client.EndpointURL()
	if d.config.ForceVirtualHostStyle {
		link.JoinPath(path)
	} else {
		link.JoinPath(d.config.BucketName, path)
	}
	slog.Warn("get file read url success", "url", link.String())
	return link.String(), nil
}

func (d *Driver) GetFilePutUrl(ctx context.Context, path string, expire time.Time) (string, error) {
	slog.Debug("get file put url called", "path", path, "expire", expire)
	link, err := d.client.PresignedPutObject(ctx, d.config.BucketName, path, time.Until(expire))
	if err != nil {
		slog.Warn("get file put url fail, failed to generate presigned URL", "error", err)
		return "", err
	}
	slog.Debug("get file put url success", "url", link.String())
	return link.String(), nil
}

func (d *Driver) pathIsExists(ctx context.Context, path string) (bool, error) {
	state, err := d.client.StatObject(ctx, d.config.BucketName, path, minio.StatObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return false, nil
		}
		slog.Warn("check path exists failed", "bucket", d.config.BucketName, "path", path, "error", err)
		return false, err
	}
	slog.Debug("check path exists success", "bucket", d.config.BucketName, "path", path, "size", state.Size)
	return true, nil
}

func (d *Driver) Close() error {
	return nil
}

func New(config *Config) (driver.FileManagerDriver, error) {
	slog.Info("Creating new S3 File Manager Driver")
	op := &minio.Options{}
	creds := credentials.NewStaticV4(config.AccessKeyID, config.SecretAccessKey, "")
	op.Creds = creds
	op.Secure = config.UseSSL
	if config.Region != "" {
		op.Region = config.Region
	}
	client, err := minio.New(config.Endpoint, op)
	if err != nil {
		slog.Error("Failed to create S3 client", "error", err)
		return nil, err
	}
	slog.Info("S3 File Manager Driver created successfully")
	return &Driver{
		client: client,
		config: config,
	}, nil
}
