package handler

import (
	"HW3/internal/filestorage/dto"
	"HW3/internal/filestorage/service"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type FileStorageHandler struct {
	FileStorageService *service.FileStorageService
}

func NewFileStorageHandler(fileStorageService *service.FileStorageService) *FileStorageHandler {
	return &FileStorageHandler{
		FileStorageService: fileStorageService,
	}
}

func (h *FileStorageHandler) handlerUploadFile(w http.ResponseWriter, r *http.Request) {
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

	ctx := r.Context()
	input := service.FileInput{
		File:   file,
		Header: header,
	}
	id, err := h.FileStorageService.UploadFile(ctx, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "failed to upload file")
		return
	}

	resp := dto.FileResponseDTO{
		FileId: id,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *FileStorageHandler) handlerGetFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only GET is allowed")
		return
	}

	fileID := strings.TrimPrefix(r.URL.Path, "/files/")
	if fileID == "" || fileID == "files" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "file_id is required")
		return
	}

	reader, length, contentType, err := h.FileStorageService.GetFile(r.Context(), fileID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "failed to get file")
		return
	}
	defer reader.Close()

	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	if length > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
	}

	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, reader)
}
