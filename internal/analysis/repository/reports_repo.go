package repository

import (
	"HW3/internal/analysis/domain"
	"context"
	"database/sql"
)

type PostgresReportsRepository struct {
	db *sql.DB
}

func NewPostgresReportsRepository(db *sql.DB) *PostgresReportsRepository {
	return &PostgresReportsRepository{db: db}
}

func (r *PostgresReportsRepository) CreateReport(ctx context.Context, report domain.Report) error {
	insertReportQuery := `INSERT INTO reports (id, work_id, is_plagiarized, status, created_at) 
VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.ExecContext(
		ctx,
		insertReportQuery,
		report.ID,
		report.WorkID,
		report.IsPlagiarized,
		report.Status,
		report.CreatedAt,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *PostgresReportsRepository) GetReportsByAssignment(ctx context.Context, assignmentID string) ([]domain.Report, error) {
	selectReportQuery := `SELECT r.id, r.work_id, r.is_plagiarized, r.status, r.created_at
FROM reports AS r
JOIN works AS w ON w.id = r.work_id
WHERE w.assignment_id = $1`
	rows, err := r.db.QueryContext(ctx, selectReportQuery, assignmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reports := make([]domain.Report, 0)
	for rows.Next() {
		var report domain.Report
		err = rows.Scan(&report.ID, &report.WorkID, &report.IsPlagiarized, &report.Status, &report.CreatedAt)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reports, nil
}

func (r *PostgresReportsRepository) GetReportsByWork(ctx context.Context, workID string) ([]domain.Report, error) {
	selectReportQuery := `SELECT id, work_id, is_plagiarized, status, created_at
FROM reports 
WHERE work_id = $1`
	rows, err := r.db.QueryContext(ctx, selectReportQuery, workID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reports := make([]domain.Report, 0)
	for rows.Next() {
		var report domain.Report
		err = rows.Scan(&report.ID, &report.WorkID, &report.IsPlagiarized, &report.Status, &report.CreatedAt)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reports, nil
}
