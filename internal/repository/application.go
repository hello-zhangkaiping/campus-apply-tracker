package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/model"
)

const applicationColumns = `
	id, user_id, company, job_title, channel, resume_version,
	DATE_FORMAT(applied_on, '%Y-%m-%d') AS applied_on,
	DATE_FORMAT(deadline_on, '%Y-%m-%d') AS deadline_on,
	outcome, created_at, updated_at`

type ApplicationRepository struct {
	db *sql.DB
}

type rowScanner interface {
	Scan(dest ...any) error
}

func NewApplicationRepository(db *sql.DB) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}

// Create 插入一个投递，返回自增 id
func (r *ApplicationRepository) Create(ctx context.Context, app *model.Application) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO applications
			(user_id, company, job_title, channel, resume_version,
		 	 applied_on, deadline_on, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		app.UserID, app.Company, app.JobTitle, app.Channel, app.ResumeVersion,
		app.AppliedOn, app.DeadlineOn, app.CreatedAt, app.UpdatedAt,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *ApplicationRepository) GetByID(ctx context.Context, userID, id int64) (*model.Application, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT`+applicationColumns+` FROM applications WHERE id = ? AND user_id = ?`,
		id, userID,
	)

	app, err := scanApplications(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return app, nil
}

func (r *ApplicationRepository) ListByUser(ctx context.Context, userID int64, q string) ([]model.Application, error) {
	query := `SELECT` + applicationColumns + ` FROM applications WHERE user_id = ?`
	args := []any{userID}

	if q = strings.TrimSpace(q); q != "" {
		like := "%" + q + "%"
		query += ` AND  (company LIKE ? OR job_title LIKE ?)`
		args = append(args, like, like)
	}
	query += ` ORDER BY updated_at DESC, id DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	apps := make([]model.Application, 0)
	for rows.Next() {
		app, err := scanApplications(rows)
		if err != nil {
			return nil, err
		}
		apps = append(apps, *app)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return apps, nil
}

func (r *ApplicationRepository) Update(ctx context.Context, app *model.Application) error {
	query := `
		UPDATE applications
		SET company = ?,  job_title = ?, channel = ?, resume_version = ?,
			applied_on = ?, deadline_on = ?, outcome = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`

	if _, err := r.db.ExecContext(ctx,
		query, app.Company, app.JobTitle, app.Channel, app.ResumeVersion,
		app.AppliedOn, app.DeadlineOn, app.Outcome, app.UpdatedAt,
		app.ID, app.UserID); err != nil {
		return err
	}
	return nil
}

func scanApplications(s rowScanner) (*model.Application, error) {
	var app model.Application
	var appliedOn, deadlineOn, outcome sql.NullString

	err := s.Scan(
		&app.ID, &app.UserID, &app.Company, &app.JobTitle,
		&app.Channel, &app.ResumeVersion,
		&appliedOn, &deadlineOn, &outcome,
		&app.CreatedAt, &app.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if appliedOn.Valid {
		v := appliedOn.String
		app.AppliedOn = &v
	}
	if deadlineOn.Valid {
		v := deadlineOn.String
		app.DeadlineOn = &v
	}
	if outcome.Valid {
		v := outcome.String
		app.Outcome = &v
	}

	return &app, nil
}
