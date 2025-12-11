package dto

type AnalyzeWorkRequest struct {
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
	FileID       string `json:"file_id"`
}

type AnalyzeWorkResponse struct {
	Report ReportDTO `json:"report"`
}
