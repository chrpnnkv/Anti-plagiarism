package handler

import "net/http"

func (h *FileStorageHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/files", h.handlerUploadFile)
	mux.HandleFunc("/files/", h.handlerGetFile)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}
