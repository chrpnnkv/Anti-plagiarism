package service

import (
	"HW3/internal/gateway/dto"
	"context"
	"mime/multipart"
)

type FileStorageClient interface {
	UploadFile(ctx context.Context, file multipart.File, header *multipart.FileHeader) (string, error)
}

type AnalysisClient interface {
	AnalyzeWork(ctx context.Context, studentID, assignmentID, fileID string) (dto.ReportDTO, error)
	GetReport(ctx context.Context, assignmentID string) ([]dto.ReportDTO, error)
	GetWordCloud(ctx context.Context, workID string) ([]byte, error)
}

type GatewayService struct {
	fileStorage FileStorageClient
	analysis    AnalysisClient
}

func NewGatewayService(fs FileStorageClient, a AnalysisClient) *GatewayService {
	return &GatewayService{
		fileStorage: fs,
		analysis:    a,
	}
}

type SubmitWorkInput struct {
	StudentID    string
	AssignmentID string
	File         multipart.File
	Header       *multipart.FileHeader
}

func (s *GatewayService) SubmitWork(ctx context.Context, input SubmitWorkInput) (dto.ReportDTO, error) {
	fileID, err := s.fileStorage.UploadFile(ctx, input.File, input.Header)
	if err != nil {
		return dto.ReportDTO{}, err
	}
	report, err := s.analysis.AnalyzeWork(ctx, input.StudentID, input.AssignmentID, fileID)
	if err != nil {
		return dto.ReportDTO{}, err
	}

	return report, nil
}

func (s *GatewayService) GetReport(ctx context.Context, assignmentID string) ([]dto.ReportDTO, error) {
	reports, err := s.analysis.GetReport(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	return reports, nil
}

func (s *GatewayService) GetWordCloud(ctx context.Context, workID string) ([]byte, error) {
	img, err := s.analysis.GetWordCloud(ctx, workID)
	if err != nil {
		return nil, err
	}
	return img, nil
}
