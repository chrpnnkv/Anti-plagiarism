package analysis

import (
	"HW3/internal/gateway/dto"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type HTTPAnalysisClient struct {
	baseURL string
	http    *http.Client
}

func NewHTTPAnalysisClient(baseURL string) *HTTPAnalysisClient {
	return &HTTPAnalysisClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

type analyzeRequest struct {
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
	FileID       string `json:"file_id"`
}

type analyzeResponse struct {
	Report dto.ReportDTO `json:"report"`
}

type getReportsResponse struct {
	Reports []dto.ReportDTO `json:"reports"`
}

func (c *HTTPAnalysisClient) AnalyzeWork(ctx context.Context, studentID, assignmentID, fileID string) (dto.ReportDTO, error) {
	reqBody := analyzeRequest{
		StudentID:    studentID,
		AssignmentID: assignmentID,
		FileID:       fileID,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return dto.ReportDTO{}, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/analysis/works",
		strings.NewReader(string(bodyBytes)),
	)
	if err != nil {
		return dto.ReportDTO{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return dto.ReportDTO{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return dto.ReportDTO{}, fmt.Errorf("analysis returned %d: %s", resp.StatusCode, string(body))
	}

	var ar analyzeResponse
	if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
		return dto.ReportDTO{}, err
	}

	return ar.Report, nil
}

func (c *HTTPAnalysisClient) GetReport(ctx context.Context, assignmentID string) ([]dto.ReportDTO, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"/assignments/reports?assignment_id="+assignmentID,
		nil,
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("analysis returned %d: %s", resp.StatusCode, string(body))
	}

	var gr getReportsResponse
	if err := json.NewDecoder(resp.Body).Decode(&gr); err != nil {
		return nil, err
	}

	return gr.Reports, nil
}

func (c *HTTPAnalysisClient) GetWordCloud(ctx context.Context, workID string) ([]byte, error) {
	url := fmt.Sprintf("%s/works/?work_id=%s", c.baseURL, workID)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}
