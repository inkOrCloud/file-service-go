package fileinfo

import (
	"file-service-go/ent"
	"time"

	filev1 "buf.build/gen/go/oj-demo/oj-demo-proto/protocolbuffers/go/oj/demo/file/v1"
)

func ToEntity(dto *filev1.FileInfo) *ent.FileInfoEntity {
	entity := &ent.FileInfoEntity{
		Filename:   dto.Filename,
		Hash:       dto.Hash,
		HashType:   int32(dto.HashType),
		MimeType:   dto.MimeType,
		Path:       dto.Path,
		Size:       dto.Size,
		UserID:     dto.UserId,
		CreateTime: time.UnixMilli(dto.CreateTime),
		UpdateTime: time.UnixMilli(dto.UpdateTime),
	}
	if dto.HasDeleteTime() {
		ms := time.UnixMilli(*dto.DeleteTime)
		entity.DeleteTime = &ms
	}
	return entity
}

func ToDTO(entity *ent.FileInfoEntity) *filev1.FileInfo {
	builder := filev1.FileInfo_builder{
		Filename:   entity.Filename,
		Hash:       entity.Hash,
		HashType:   filev1.HashType(entity.HashType),
		MimeType:   entity.MimeType,
		Path:       entity.Path,
		Size:       entity.Size,
		UserId:     entity.UserID,
		CreateTime: entity.CreateTime.UnixMilli(),
		UpdateTime: entity.UpdateTime.UnixMilli(),
	}
	if entity.DeleteTime != nil {
		ms := entity.DeleteTime.UnixMilli()
		builder.DeleteTime = &ms
	}
	return builder.Build()
}
