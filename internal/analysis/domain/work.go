package domain

import "time"

type Work struct {
	ID           string    `json:"id"`
	StudentID    string    `json:"student_id"`
	AssignmentID string    `json:"assignment_id"`
	FileID       string    `json:"file_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
}
