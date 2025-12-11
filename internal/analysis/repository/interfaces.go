package repository

import (
	"HW3/internal/analysis/domain"
	"context"
)

type WorkRepository interface {
	CreateWork(ctx context.Context, work domain.Work) error
	GetWork(ctx context.Context, workID string) (domain.Work, error)
	GetWorksByAssignment(ctx context.Context, assignmentID string) ([]domain.Work, error)
}

type ReportRepository interface {
	CreateReport(ctx context.Context, report domain.Report) error
	GetReportsByAssignment(ctx context.Context, assignmentID string) ([]domain.Report, error)
	GetReportsByWork(ctx context.Context, workID string) ([]domain.Report, error)
}
