package handler

import (
	"HW3/internal/analysis/dto"
	"HW3/internal/analysis/service"
	"encoding/json"
	"net/http"
	"time"
)

type AnalysisHandler struct {
	AnalysisService *service.AnalysisService
}

func NewAnalysisHandler(analysisService *service.AnalysisService) *AnalysisHandler {
	return &AnalysisHandler{
		AnalysisService: analysisService,
	}
}

func (h *AnalysisHandler) handleAnalyzeWork(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only POST is allowed")
		return
	}

	var req dto.AnalyzeWorkRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body")
		return
	}

	if req.StudentID == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "student_id is required")
		return
	}

	if req.AssignmentID == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "assignment_id is required")
		return
	}

	if req.FileID == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "file_id is required")
		return
	}

	ctx := r.Context()
	input := service.AnalyzeInput{
		StudentID:    req.StudentID,
		AssignmentID: req.AssignmentID,
		FileID:       req.FileID,
	}
	report, err := h.AnalysisService.AnalyzeWork(ctx, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}

	reportResp := dto.ReportDTO{
		ID:            report.ID,
		WorkID:        report.WorkID,
		IsPlagiarized: report.IsPlagiarized,
		Status:        string(report.Status),
		CreatedAt:     report.CreatedAt.Format(time.RFC3339),
	}

	resp := dto.AnalyzeWorkResponse{
		Report: reportResp,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *AnalysisHandler) handleGetReportsByAssignment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only GET is allowed")
		return
	}

	assignmentID := r.URL.Query().Get("assignment_id")
	if assignmentID == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "assignment_id is required")
		return
	}

	ctx := r.Context()
	reports, err := h.AnalysisService.GetReportsByAssignment(ctx, assignmentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}

	reportsResp := make([]dto.ReportWithWorkDTO, 0)
	for _, report := range reports {
		rep := dto.ReportDTO{
			ID:            report.ID,
			WorkID:        report.WorkID,
			IsPlagiarized: report.IsPlagiarized,
			Status:        string(report.Status),
			CreatedAt:     report.CreatedAt.Format(time.RFC3339),
		}
		work, err := h.AnalysisService.GetWork(ctx, report.WorkID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
			return
		}
		reportsResp = append(reportsResp, dto.ReportWithWorkDTO{
			ReportDTO: rep,
			StudentID: work.StudentID,
			FileID:    work.FileID,
		})
	}

	resp := dto.AssignmentReportsResponse{
		Reports: reportsResp,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *AnalysisHandler) handleGetReportsByWork(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only GET is allowed")
		return
	}

	workID := r.URL.Query().Get("work_id")
	if workID == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "work_id is required")
		return
	}

	ctx := r.Context()
	reports, err := h.AnalysisService.GetReportsByWork(ctx, workID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "internal server error")
		return
	}

	reportsResp := make([]dto.ReportWithWorkDTO, 0)
	for _, report := range reports {
		rep := dto.ReportDTO{
			ID:            report.ID,
			WorkID:        report.WorkID,
			IsPlagiarized: report.IsPlagiarized,
			Status:        string(report.Status),
			CreatedAt:     report.CreatedAt.Format(time.RFC3339),
		}
		work, err := h.AnalysisService.GetWork(ctx, report.WorkID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
			return
		}
		reportsResp = append(reportsResp, dto.ReportWithWorkDTO{
			ReportDTO: rep,
			StudentID: work.StudentID,
			FileID:    work.FileID,
		})
	}

	resp := dto.AssignmentReportsResponse{
		Reports: reportsResp,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *AnalysisHandler) handleGetWordCloud(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusBadRequest, "METHOD_NOT_ALLOWED", "only GET is allowed")
	}

	workID := r.URL.Query().Get("work_id")
	if workID == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "work_id is required")
		return
	}

	img, err := h.AnalysisService.GenerateWordCloud(r.Context(), workID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(img)

}
