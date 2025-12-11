package task

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	filev1 "buf.build/gen/go/oj-demo/oj-demo-proto/protocolbuffers/go/oj/demo/file/v1"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/proto"
)

const FileUploadTaskFileIdKey = "file_task_file_id:"

type Service struct {
	redis *redis.Client
}

func (s Service) InsertTask(ctx context.Context, fileInfo *filev1.FileInfo) (*filev1.UploadFileTask, error) {
	slog.Debug("create upload file task", "file_id", fileInfo.Id)
	existTaskStatus := s.redis.Get(ctx, fmt.Sprintf("%s%d", FileUploadTaskFileIdKey, fileInfo.Id))
	if existTaskStatus.Err() != nil && !errors.Is(existTaskStatus.Err(), redis.Nil) {
		slog.Error(
			"check upload file task from redis failed",
			"file_id",
			fileInfo.Id,
			"error",
			existTaskStatus.Err(),
		)
		return nil, existTaskStatus.Err()
	} else if existTaskStatus.Err() != nil {
		slog.Warn("upload file task already exists", "file_id", fileInfo.Id)
		return nil, ExistsError{FileInfoId: fileInfo.Id}
	}
	task := &filev1.UploadFileTask{
		FileInfo: fileInfo,
	}
	now := time.Now()
	exp := max(time.Hour, time.Duration(task.FileInfo.Size/100*1024)*time.Second)
	task.SetCreateTime(now.UnixMilli())
	task.SetExpireTime(now.Add(exp).UnixMilli())
	taskData, err := proto.Marshal(task)
	if err != nil {
		slog.Error("marshal upload file task failed", "file_id", task.FileInfo.Id, "error", err)
		return nil, err
	}
	status := s.redis.Set(
		ctx,
		fmt.Sprintf("%s%d", FileUploadTaskFileIdKey, task.FileInfo.Id),
		taskData,
		time.Hour*24,
	)
	if status.Err() != nil {
		slog.Error("save upload file task to redis failed", "file_id", task.FileInfo.Id, "error", status.Err())
		return nil, status.Err()
	}
	return task, nil
}

func (s Service) DeleteTask(ctx context.Context, fileId int64) error {
	slog.Debug("delete upload file task", "file_id", fileId)
	status := s.redis.Del(ctx, fmt.Sprintf("%s%d", FileUploadTaskFileIdKey, fileId))
	if status.Err() != nil && !errors.Is(status.Err(), redis.Nil) {
		slog.Error("delete upload file task from redis failed", "file_id", fileId, "error", status.Err())
		return status.Err()
	}
	return nil
}

func (s Service) GetTask(ctx context.Context, fileId int64) (*filev1.UploadFileTask, error) {
	slog.Debug("get upload file task", "file_id", fileId)
	result := s.redis.Get(ctx, fmt.Sprintf("%s%d", FileUploadTaskFileIdKey, fileId))
	if result.Err() != nil {
		slog.Error("get upload file task from redis failed", "file_id", fileId, "error", result.Err())
		return nil, result.Err()
	}
	data, err := result.Bytes()
	if err != nil {
		slog.Error("read upload file task data failed", "file_id", fileId, "error", err)
		return nil, err
	}
	task := &filev1.UploadFileTask{}
	err = proto.Unmarshal(data, task)
	if err != nil {
		slog.Error("unmarshal upload file task data failed", "file_id", fileId, "error", err)
		return nil, err
	}
	return task, nil
}
