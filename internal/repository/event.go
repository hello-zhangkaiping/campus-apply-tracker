package repository

import (
	"context"
	"database/sql"

	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/model"
)

type EventRepository struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(ctx context.Context, event *model.Event) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO application_events
			(application_id, name, scheduled_at,
			status, note, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		event.ApplicationID, event.Name, event.ScheduledAt,
		event.Status, event.Note, event.CreatedAt, event.UpdatedAt,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}
