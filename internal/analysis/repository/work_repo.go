package repository

import (
	"HW3/internal/analysis/domain"
	"context"
	"database/sql"
	"errors"
)

var (
	ErrWorkNotFound = errors.New("work not found")
)

type PostgresWorkRepository struct {
	db *sql.DB
}

func NewPostgresWorkRepository(db *sql.DB) *PostgresWorkRepository {
	return &PostgresWorkRepository{db: db}
}

func (r *PostgresWorkRepository) CreateWork(ctx context.Context, work domain.Work) error {
	insertWorkQuery := `INSERT INTO works (id, student_id, assignment_id, file_id, submitted_at) 
VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.ExecContext(
		ctx,
		insertWorkQuery,
		work.ID,
		work.StudentID,
		work.AssignmentID,
		work.FileID,
		work.SubmittedAt,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *PostgresWorkRepository) GetWork(ctx context.Context, workID string) (domain.Work, error) {
	selectWorkQuery := `SELECT id, student_id, assignment_id, file_id, submitted_at
FROM works 
WHERE id = $1`
	row := r.db.QueryRowContext(ctx, selectWorkQuery, workID)

	var work domain.Work
	err := row.Scan(&work.ID, &work.StudentID, &work.AssignmentID, &work.FileID, &work.SubmittedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Work{}, ErrWorkNotFound
	}
	if err != nil {
		return domain.Work{}, err
	}
	return work, nil
}

func (r *PostgresWorkRepository) GetWorksByAssignment(ctx context.Context, assignmentID string) ([]domain.Work, error) {
	selectWorkQuery := `SELECT id, student_id, assignment_id, file_id, submitted_at
FROM works 
WHERE assignment_id = $1`
	rows, err := r.db.QueryContext(ctx, selectWorkQuery, assignmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	works := make([]domain.Work, 0)
	for rows.Next() {
		var work domain.Work
		err = rows.Scan(&work.ID, &work.StudentID, &work.AssignmentID, &work.FileID, &work.SubmittedAt)
		if err != nil {
			return nil, err
		}
		works = append(works, work)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return works, nil
}
