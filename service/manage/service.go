package manage

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"file-service-go/middleware/auth"
	"file-service-go/service/driver"
	"file-service-go/service/entity"
	"file-service-go/service/task"
	"file-service-go/util/provider"
	"fmt"
	"log/slog"
	"time"

	filev1 "buf.build/gen/go/oj-demo/oj-demo-proto/protocolbuffers/go/oj/demo/file/v1"
	"github.com/bwmarrin/snowflake"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FileManageService struct {
	entityService provider.Provider[*entity.Service]
	taskService   provider.Provider[*task.Service]
	fileDriver    provider.Provider[driver.FileManagerDriver]
	snowflakeNode *snowflake.Node
}

// CreateUploadFileTask implements filev1.FileManageServiceServer
// Should not be exposed to users
// UserInfo will not be stored in this method's ctx
func (f FileManageService) CreateUploadFileTask(
	ctx context.Context,
	request *filev1.CreateUploadFileTaskRequest,
) (
	*filev1.CreateUploadFileTaskResponse,
	error,
) {
	entitySvc := f.entityService.Provide()
	taskSvc := f.taskService.Provide()
	fileDrv := f.fileDriver.Provide()
	userId := request.GetUserId()
	hash := request.GetHash()
	hashType := request.GetHashType()
	slog.Info("create upload file fileTask called", "user", userId, "hash", hash)
	newFileInfo := &filev1.FileInfo{}
	newFileInfo.Id = f.snowflakeNode.Generate().Int64()
	newFileInfo.Hash = hash
	newFileInfo.HashType = hashType
	newFileInfo.Size = request.Size
	newFileInfo.UserId = userId
	newFileInfo.Filename = request.Filename
	newFileInfo.MimeType = request.MimeType
	newFileInfo.Path = generatePath(userId, request.Filename)
	existsFileInfos, err := entitySvc.GetFileInfosWithHash(ctx, hash, hashType)
	if err != nil {
		slog.Error(
			"create upload file fileTask fail, failed to get file info with hash",
			"user",
			userId,
			"hash",
			hash,
			"error",
			err,
		)
		return nil, err
	}
	if request.HasToken {
		tokenData := make([]byte, 32)
		_, err := rand.Read(tokenData)
		if err != nil {
			slog.Error(
				"create upload file fileTask fail, failed to generate token",
				"user",
				userId,
				"hash",
				hash,
				"error",
				err,
			)
			return nil, err
		}
		newFileInfo.Token = base64.StdEncoding.EncodeToString(tokenData)
	}
	if existsFileInfos != nil && len(existsFileInfos) > 0 {
		slog.Info("create upload file fileTask success, file already exists", "user", userId, "hash", hash)
		existsFileInfo := existsFileInfos[0]
		newFileInfo.Path = existsFileInfo.Path
		createdFileInfo, err := entitySvc.InsertFileInfo(ctx, newFileInfo)
		if err != nil {
			slog.Error(
				"create upload file fileTask fail, failed to insert file info",
				"user",
				userId,
				"hash",
				hash,
				"error",
				err,
			)
			return nil, err
		}
		response := &filev1.CreateUploadFileTaskResponse{}
		response.Status = filev1.UploadFileTaskStatus_UPLOAD_FILE_TASK_STATUS_FILE_IS_EXIST
		response.SetFileInfo(createdFileInfo)
		return response, nil
	}
	fileTask, err := taskSvc.InsertTask(ctx, newFileInfo)
	if err != nil {
		slog.Error(
			"create upload file fileTask fail, failed to insert upload file fileTask",
			"user",
			userId,
			"hash",
			hash,
			"error",
			err,
		)
		return nil, err
	}
	slog.Info("create upload file fileTask success", "user", userId, "hash", hash, "file_id", newFileInfo.Id)
	fileTask.UploadUrl, err = fileDrv.GetFilePutUrl(ctx, newFileInfo.Path, time.UnixMilli(fileTask.ExpireTime))
	if err != nil {
		slog.Error(
			"create upload file fileTask fail, failed to get file put url",
			"user",
			userId,
			"hash",
			hash,
			"error",
			err,
		)
		return nil, err
	}
	response := &filev1.CreateUploadFileTaskResponse{}
	response.Status = filev1.UploadFileTaskStatus_UPLOAD_FILE_TASK_STATUS_SUCCESS
	response.SetUploadFileTask(fileTask)
	return response, nil
}

func (f FileManageService) FinishUploadFileTask(
	_ context.Context,
	_ *filev1.FinishUploadFileTaskRequest,
) (
	*filev1.FinishUploadFileTaskResponse,
	error,
) {
	//TODO implement me
	panic("implement me")
}

func (f FileManageService) AbortUploadFileTask(
	ctx context.Context,
	request *filev1.AbortUploadFileTaskRequest,
) (
	*filev1.AbortUploadFileTaskResponse,
	error,
) {
	taskSvc := f.taskService.Provide()
	fileDrv := f.fileDriver.Provide()
	userInfo, ok := auth.GetUserInfoFromCTX(ctx)
	if !ok {
		slog.Error("abort upload file fileTask fail, user info not found in ctx")
		return nil, fmt.Errorf("user info not found in ctx")
	}
	fileId := request.UploadFileTaskId
	fileTask, err := taskSvc.GetTask(ctx, fileId)
	if err != nil {
		slog.Error(
			"abort upload file fileTask fail, failed to get upload file fileTask",
			"user",
			userInfo.UserId,
			"file_id",
			fileId,
			"error",
			err,
		)
		return nil, err
	}
	if fileTask.FileInfo.UserId != userInfo.UserId {
		slog.Warn(
			"abort upload file fileTask fail, user not authorized to abort this fileTask",
			"user",
			userInfo.UserId,
			"file_id",
			fileId,
		)
		response := &filev1.AbortUploadFileTaskResponse{}
		response.Status = filev1.AbortUploadFileTaskStatus_ABORT_UPLOAD_FILE_TASK_STATUS_PERMISSION_DENIED
		return response, nil
	}
	err = taskSvc.DeleteTask(ctx, fileId)
	if err != nil {
		slog.Error(
			"abort upload file fileTask fail, failed to delete upload file fileTask",
			"user",
			userInfo.UserId,
			"file_id",
			fileId,
			"error",
			err,
		)
		return nil, err
	}
	err = fileDrv.DeleteFile(ctx, fileTask.FileInfo.Path)
	if err != nil {
		slog.Error(
			"abort upload file fileTask fail, failed to delete file from storage",
			"user",
			userInfo.UserId,
			"file_id",
			fileId,
			"error",
			err,
		)
		return nil, err
	}
	slog.Info(
		"abort upload file fileTask success",
		"user",
		userInfo.UserId,
		"file_id",
		fileId,
	)
	response := &filev1.AbortUploadFileTaskResponse{}
	response.Status = filev1.AbortUploadFileTaskStatus_ABORT_UPLOAD_FILE_TASK_STATUS_SUCCESS
	return response, nil
}

func (f FileManageService) GetFileGetUrl(
	ctx context.Context,
	request *filev1.GetFileGetUrlRequest,
) (
	*filev1.GetFileGetUrlResponse,
	error,
) {
	entitySvc := f.entityService.Provide()
	fileDrv := f.fileDriver.Provide()
	fileId := request.GetFileId()
	token := request.GetToken()
	fileInfo, err := entitySvc.GetFileInfoWithId(ctx, fileId)
	if err != nil {
		slog.Error(
			"get file get url fail, failed to get file info with id",
			"file_id",
			fileId,
			"error",
			err,
		)
		return nil, err
	}
	if fileInfo.Token != "" && token != fileInfo.Token {
		slog.Warn("get file get url fail, invalid token", "file_id", fileId)
		response := &filev1.GetFileGetUrlResponse{}
		response.Status = filev1.GetFileGetUrlStatus_GET_FILE_GET_URL_STATUS_PERMISSION_DENIED
		return response, nil
	}
	exp := max(time.Hour, time.Duration(fileInfo.Size/100*1024)*time.Second)
	url, err := fileDrv.GetFileReadUrl(ctx, fileInfo.Path, true, time.Now().Add(exp))
	if err != nil {
		slog.Error(
			"get file get url fail, failed to get file read url",
			"file_id",
			fileId,
			"error",
			err,
		)
		return nil, err
	}
	slog.Info("get file get url success", "file_id", fileId)
	response := &filev1.GetFileGetUrlResponse{}
	response.Status = filev1.GetFileGetUrlStatus_GET_FILE_GET_URL_STATUS_SUCCESS
	response.Url = url
	return response, nil
}

func (f FileManageService) DeleteFile(
	ctx context.Context,
	request *filev1.DeleteFileRequest,
) (
	*filev1.DeleteFileResponse,
	error,
) {
	entitySvc := f.entityService.Provide()
	fileDrv := f.fileDriver.Provide()
	userInfo, ok := auth.GetUserInfoFromCTX(ctx)
	if !ok {
		slog.Error("delete file fail, user info not found in ctx")
		return nil, fmt.Errorf("user info not found in ctx")
	}
	fileId := request.GetFileId()
	fileInfo, err := entitySvc.GetFileInfoWithId(ctx, fileId)
	if err != nil {
		slog.Error(
			"delete file fail, failed to get file info with id",
			"user",
			userInfo.UserId,
			"file_id",
			fileId,
			"error",
			err,
		)
		return nil, err
	}
	if fileInfo.UserId != userInfo.UserId {
		slog.Warn(
			"delete file fail, user not authorized to delete this file",
			"user",
			userInfo.UserId,
			"file_id",
			fileId,
		)
		response := &filev1.DeleteFileResponse{}
		response.Status = filev1.DeleteFileStatus_DELETE_FILE_STATUS_PERMISSION_DENIED
		return response, nil
	}
	err = entitySvc.DeleteFileInfoWithId(ctx, fileId)
	if err != nil {
		slog.Error(
			"delete file fail, failed to delete file info with id",
			"user",
			userInfo.UserId,
			"file_id",
			fileId,
			"error",
			err,
		)
		return nil, err
	}
	existFileInfos, err := entitySvc.GetFileInfosWithHash(ctx, fileInfo.Hash, fileInfo.HashType)
	if err != nil {
		slog.Error(
			"delete file fail, failed to get file infos with hash",
			"user",
			userInfo.UserId,
			"file_id",
			fileId,
			"error",
			err,
		)
		return nil, err
	}
	if len(existFileInfos) == 0 {
		err = fileDrv.DeleteFile(ctx, fileInfo.Path)
		if err != nil {
			slog.Error(
				"delete file fail, failed to delete file from storage",
				"user",
				userInfo.UserId,
				"file_id",
				fileId,
				"error",
				err,
			)
			return nil, err
		}
	}
	slog.Info("delete file success", "user", userInfo.UserId, "file_id", fileId)
	response := &filev1.DeleteFileResponse{}
	response.Status = filev1.DeleteFileStatus_DELETE_FILE_STATUS_SUCCESS
	return response, nil
}

func (f FileManageService) GetUploadFileTask(
	_ context.Context,
	_ *filev1.GetUploadFileTaskRequest,
) (
	*filev1.GetUploadFileTaskResponse,
	error,
) {
	//TODO implement me
	return nil, status.Errorf(codes.Unimplemented, "method GetUploadFileTask not implemented")
}
