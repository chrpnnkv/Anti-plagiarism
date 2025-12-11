package handler

import (
	"HW3/internal/gateway/dto"
	"encoding/json"
	"net/http"
)

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	var err dto.ErrorResponse
	var body dto.ErrorDetail
	body.Code = code
	body.Message = message
	err.Error = body

	_ = json.NewEncoder(w).Encode(body)
}
