package service

import (
	"HW3/internal/filestorage/storage"
	"context"
	"io"
	"mime/multipart"

	"github.com/google/uuid"
)

type FileStorageService struct {
	storage *storage.S3Storage
}

func NewFileStorageService(storage *storage.S3Storage) *FileStorageService {
	return &FileStorageService{
		storage: storage,
	}
}

type FileInput struct {
	File   multipart.File
	Header *multipart.FileHeader
}

func (s *FileStorageService) UploadFile(ctx context.Context, input FileInput) (string, error) {
	id := uuid.NewString()
	size := input.Header.Size
	err := s.storage.SaveFile(ctx, id, input.File, size, input.Header.Header.Get("Content-Type"))
	if err != nil {
		return "", err
	}

	return id, nil
}

func (s *FileStorageService) GetFile(ctx context.Context, id string) (io.ReadCloser, int64, string, error) {
	return s.storage.GetFile(ctx, id)
}
