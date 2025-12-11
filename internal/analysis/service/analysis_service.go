package service

import (
	"HW3/internal/analysis/domain"
	"HW3/internal/analysis/repository"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

type FileStorageClient interface {
	GetFileContent(ctx context.Context, fileID string) ([]byte, error)
}

type AnalysisService struct {
	workRepository   repository.WorkRepository
	reportRepository repository.ReportRepository
	storageClient    FileStorageClient
}

func NewAnalysisService(
	w repository.WorkRepository,
	r repository.ReportRepository,
	fs FileStorageClient) *AnalysisService {
	return &AnalysisService{
		workRepository:   w,
		reportRepository: r,
		storageClient:    fs,
	}
}

type AnalyzeInput struct {
	StudentID    string
	AssignmentID string
	FileID       string
}

func (s *AnalysisService) AnalyzeWork(ctx context.Context, input AnalyzeInput) (domain.Report, error) {
	work := domain.Work{
		ID:           uuid.NewString(),
		StudentID:    input.StudentID,
		AssignmentID: input.AssignmentID,
		FileID:       input.FileID,
		SubmittedAt:  time.Now(),
	}

	if err := s.workRepository.CreateWork(ctx, work); err != nil {
		return domain.Report{}, err
	}

	content, err := s.storageClient.GetFileContent(ctx, input.FileID)
	if err != nil {
		return domain.Report{}, err
	}

	isPlagiarized, err := s.detectPlagiarism(
		ctx,
		work.AssignmentID,
		work.ID,
		work.StudentID,
		content,
	)
	if err != nil {
		return domain.Report{}, err
	}

	report := domain.Report{
		ID:            uuid.NewString(),
		WorkID:        work.ID,
		IsPlagiarized: isPlagiarized,
		Status:        domain.ReportStatusDone,
		CreatedAt:     time.Now(),
	}

	if err := s.reportRepository.CreateReport(ctx, report); err != nil {
		return domain.Report{}, err
	}

	return report, nil
}

func (s *AnalysisService) detectPlagiarism(ctx context.Context,
	assignmentID string,
	currentWorkID string,
	currentStudentID string,
	content []byte,
) (bool, error) {
	works, err := s.workRepository.GetWorksByAssignment(ctx, assignmentID)
	if err != nil {
		return false, err
	}
	for _, w := range works {
		if w.ID == currentWorkID || w.StudentID == currentStudentID {
			continue
		}
		workContent, err := s.storageClient.GetFileContent(ctx, w.FileID)
		if err != nil {
			return false, err
		}
		if slices.Equal(workContent, content) {
			return true, nil
		}
	}
	return false, nil
}

func (s *AnalysisService) GetReportsByAssignment(ctx context.Context, assignmentID string) ([]domain.Report, error) {
	reports, err := s.reportRepository.GetReportsByAssignment(ctx, assignmentID)
	if err != nil {
		return nil, err
	}

	return reports, nil
}

func (s *AnalysisService) GetReportsByWork(ctx context.Context, workID string) ([]domain.Report, error) {
	reports, err := s.reportRepository.GetReportsByWork(ctx, workID)
	if err != nil {
		return nil, err
	}

	return reports, nil
}

func (s *AnalysisService) GetWork(ctx context.Context, workID string) (domain.Work, error) {
	work, err := s.workRepository.GetWork(ctx, workID)
	if err != nil {
		return domain.Work{}, err
	}

	return work, nil
}

func (s *AnalysisService) GenerateWordCloud(ctx context.Context, workID string) ([]byte, error) {
	work, err := s.workRepository.GetWork(ctx, workID)
	if err != nil {
		return nil, err
	}

	content, err := s.storageClient.GetFileContent(ctx, work.FileID)
	if err != nil {
		return nil, err
	}

	text := extractWordsFromTextFile(string(content))
	return callQuickChartAPI(text)
}

func callQuickChartAPI(text string) ([]byte, error) {
	load := map[string]interface{}{
		"format":    "png",
		"width":     500,
		"height":    500,
		"fontScale": 14,
		"text":      text,
	}
	body, _ := json.Marshal(load)

	req, _ := http.NewRequest(http.MethodPost, "https://quickchart.io/wordcloud", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func extractWordsFromTextFile(text string) string {
	text = strings.ToLower(text)
	reg := regexp.MustCompile(`[^\p{L}\s]+`)
	cleanText := reg.ReplaceAllString(text, "")
	words := strings.Fields(cleanText)
	res := strings.Join(words, " ")
	return res
}
