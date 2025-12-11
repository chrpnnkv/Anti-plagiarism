package domain

import "time"

type ReportStatus string

const (
	ReportStatusDone ReportStatus = "done"
)

type Report struct {
	ID            string       `json:"id"`
	WorkID        string       `json:"work_id"`
	IsPlagiarized bool         `json:"is_plagiarized"`
	Status        ReportStatus `json:"status"`
	CreatedAt     time.Time    `json:"created_at"`
}
