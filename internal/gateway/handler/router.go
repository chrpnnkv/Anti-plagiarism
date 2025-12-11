package handler

import "net/http"

func (h *GatewayHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/works", h.handlerSubmitWork)
	mux.HandleFunc("/assignments/reports", h.handlerGetReport)
	mux.HandleFunc("/works/wordcloud", h.handleWordCloud)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}
