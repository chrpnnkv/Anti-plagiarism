package handler

import "net/http"

func (h *AnalysisHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/analysis/works", h.handleAnalyzeWork)
	mux.HandleFunc("/assignments/reports", h.handleGetReportsByAssignment)
	mux.HandleFunc("/works/reports", h.handleGetReportsByWork)
	mux.HandleFunc("/works/", h.handleGetWordCloud)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}
