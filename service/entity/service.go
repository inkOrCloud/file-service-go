package entity

import (
	"context"
	"file-service-go/ent"
	"file-service-go/ent/fileinfoentity"
	"file-service-go/mapper/fileinfo"
	"log/slog"

	"file-service-go/util/provider"

	filev1 "buf.build/gen/go/oj-demo/oj-demo-proto/protocolbuffers/go/oj/demo/file/v1"
)

type Service struct {
	db provider.Provider[*ent.Client]
}

func (s Service) InsertFileInfo(ctx context.Context, dto *filev1.FileInfo) (*filev1.FileInfo, error) {
	db := s.db.Provide()
	slog.Debug("[file info entity service] insert file info entity", "file_info", dto)
	createdEntity, err := db.FileInfoEntity.
		Create().
		SetID(dto.Id).
		SetPath(dto.Path).
		SetToken(dto.Token).
		SetMimeType(dto.MimeType).
		SetHashType(int32(dto.HashType.Number())).
		SetHash(dto.Hash).
		SetSize(dto.Size).
		SetUserID(dto.UserId).
		SetFilename(dto.Filename).
		Save(ctx)
	if err != nil {
		slog.Error("[file info entity service] insert file info entity fail", "message", err)
		return nil, err
	}
	createdDTO := fileinfo.ToDTO(createdEntity)
	slog.Debug("[file info entity service] insert file info entity success", "file_info", createdDTO)
	return createdDTO, nil
}

func (s Service) GetFileInfoWithId(ctx context.Context, id int64) (*filev1.FileInfo, error) {
	db := s.db.Provide()
	slog.Debug("[file info entity service] get file info entity", "id", id)
	entity, err := db.FileInfoEntity.Get(ctx, id)
	if err != nil {
		slog.Warn("[file info entity service] get file info entity fail", "message", err)
		return nil, err
	}
	dto := fileinfo.ToDTO(entity)
	slog.Debug("[file info entity service] get file info entity success", "file_info", dto)
	return dto, nil
}

func (s Service) DeleteFileInfoWithId(ctx context.Context, id int64) error {
	db := s.db.Provide()
	slog.Debug("[file info entity service] delete file info entity", "id", id)
	err := db.FileInfoEntity.DeleteOneID(id).Exec(ctx)
	if err != nil {
		slog.Warn("[file info entity service] delete file info entity fail", "message", err)
		return err
	}
	return nil
}

func (s Service) GetFileInfosWithUserId(ctx context.Context, userId int32) ([]*filev1.FileInfo, error) {
	db := s.db.Provide()
	slog.Debug("[file info entity service] get file info entities with user id", "user_id", userId)
	entities, err := db.FileInfoEntity.Query().Where(fileinfoentity.UserID(userId)).All(ctx)
	if err != nil {
		slog.Warn("[file info entity service] get file info entities fail", "message", err)
		return nil, err
	}
	dtoList := make([]*filev1.FileInfo, len(entities))
	for i, entity := range entities {
		dtoList[i] = fileinfo.ToDTO(entity)
	}
	slog.Debug("[file info entity service] get file info entities success", "file_infos", dtoList)
	return dtoList, nil
}

func (s Service) GetFileInfosWithHash(
	ctx context.Context,
	hash []byte,
	hashType filev1.HashType,
) (
	[]*filev1.FileInfo,
	error,
) {
	db := s.db.Provide()
	slog.Debug("[file info entity service] get file info entities with hash", "hash", hash)
	entities, err := db.FileInfoEntity.
		Query().
		Where(fileinfoentity.Hash(hash), fileinfoentity.HashType(int32(hashType.Number()))).
		All(ctx)
	if err != nil {
		slog.Warn("[file info entity service] get file info entities fail", "message", err)
		return nil, err
	}
	dtoList := make([]*filev1.FileInfo, len(entities))
	for i, entity := range entities {
		dtoList[i] = fileinfo.ToDTO(entity)
	}
	slog.Debug("[file info entity service] get file info entities success", "file_infos", dtoList)
	return dtoList, nil
}

func NewService(dbProvider provider.Provider[*ent.Client]) *Service {
	slog.Debug("[file info entity service] new service")
	return &Service{
		db: dbProvider,
	}
}
