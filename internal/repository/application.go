package repository

import (
	"context"
	"database/sql"

	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/model"
)

type ApplicationRepository struct {
	db *sql.DB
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

// func (r *ApplicationRepository) GetByID(ctx context.Context, userID, id int64) (*model.Application, error)

// func (r *ApplicationRepository) ListByUser(ctx context.Context, userID int64, q string) ([]model.Application, error)

// func (r *ApplicationRepository) Update(ctx context.Context, app *model.Application) error
