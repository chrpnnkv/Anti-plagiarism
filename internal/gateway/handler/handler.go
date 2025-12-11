package handler

import (
	"HW3/internal/gateway/dto"
	"HW3/internal/gateway/service"
	"encoding/json"
	"net/http"
)

type GatewayHandler struct {
	GatewayService *service.GatewayService
}

func NewGatewayHandler(gatewayService *service.GatewayService) *GatewayHandler {
	return &GatewayHandler{
		GatewayService: gatewayService,
	}
}

// @Summary Отправка работы
// @Description Принимает файл, сохраняет его в хранилище, а затем отправляет на анализ
// @Tags works
// @Accept multipart/form-data
// @Produce json
// @Param student_id formData string true "ID студента"
// @Param assignment_id formData string true "ID задания (контрольная работа, домашнее задание и т.д.)"
// @Param file formData file true "Файл с работой"
// @Success 201 {object} dto.GatewayResponseDTO
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /works [post]
func (h *GatewayHandler) handlerSubmitWork(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only POST is allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "failed to parse multipart")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "file is required")
		return
	}
	defer file.Close()

	studentID := r.FormValue("student_id")
	assignmentID := r.FormValue("assignment_id")
	if studentID == "" || assignmentID == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "student_id and assignment_id are required")
		return
	}
	ctx := r.Context()
	input := service.SubmitWorkInput{
		StudentID:    studentID,
		AssignmentID: assignmentID,
		File:         file,
		Header:       header,
	}
	report, err := h.GatewayService.SubmitWork(ctx, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "failed to upload file")
		return
	}

	resp := dto.GatewayResponseDTO{
		Report: report,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

// @Summary Получить отчеты
// @Description Возвращает отчеты по заданию
// @Tags reports
// @Produce json
// @Param assignment_id query string true "ID задания"
// @Success 200 {object} dto.GatewayReportsResponseDTO
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /assignments/reports [get]
func (h *GatewayHandler) handlerGetReport(w http.ResponseWriter, r *http.Request) {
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
	reports, err := h.GatewayService.GetReport(ctx, assignmentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "failed to get report")
		return
	}
	resp := dto.GatewayReportsResponseDTO{
		Reports: reports,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

// @Summary Облако слов
// @Description Возвращает картинку (.png) с облаком слов по работе
// @Tags wordcloud
// @Produce image/png
// @Param work_id query string true "ID работы"
// @Success 200 {string} binary "PNG image"
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /works/wordcloud [get]
func (h *GatewayHandler) handleWordCloud(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only GET is allowed")
		return
	}

	workID := r.URL.Query().Get("work_id")
	if workID == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "work_id is required")
		return
	}

	img, err := h.GatewayService.GetWordCloud(r.Context(), workID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "failed to generate cloud")
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(img)
}
