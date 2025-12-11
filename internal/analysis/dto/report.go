package dto

type ReportDTO struct {
	ID            string `json:"id"`
	WorkID        string `json:"work_id"`
	IsPlagiarized bool   `json:"is_plagiarized"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

type ReportWithWorkDTO struct {
	ReportDTO
	StudentID string `json:"student_id"`
	FileID    string `json:"file_id"`
}

type AssignmentReportsResponse struct {
	Reports []ReportWithWorkDTO `json:"reports"`
}
