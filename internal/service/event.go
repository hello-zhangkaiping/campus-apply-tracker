package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/model"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/repository"
)

var ErrEventStateConflict = errors.New("事件状态冲突")

type CreateEventInput struct {
	Name        string
	ScheduledAt *string
	Note        string
}

type EventService struct {
	apps   *repository.ApplicationRepository
	events *repository.EventRepository
}

func NewEventService(apps *repository.ApplicationRepository, events *repository.EventRepository) *EventService {
	return &EventService{
		apps:   apps,
		events: events,
	}
}

func (s *EventService) Create(ctx context.Context, userID, applicationID int64, in CreateEventInput) (*model.Event, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Note = strings.TrimSpace(in.Note)

	if in.Name == "" ||
		utf8.RuneCountInString(in.Name) > 50 ||
		utf8.RuneCountInString(in.Note) > 500 {
		return nil, ErrInvalidInput
	}

	app, err := s.apps.GetByID(ctx, userID, applicationID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrApplicationNotFound
		}
		return nil, err
	}

	if app.AppliedOn == nil || app.Outcome != nil {
		return nil, ErrEventStateConflict
	}

	scheduledAt, err := parseDateTime(in.ScheduledAt)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	event := &model.Event{
		ApplicationID: applicationID,
		Name:          in.Name,
		ScheduledAt:   scheduledAt,
		Status:        "pending",
		Note:          in.Note,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	id, err := s.events.Create(ctx, event)
	if err != nil {
		return nil, err
	}
	event.ID = id

	return event, nil
}

func parseDateTime(s *string) (time.Time, error) {
	if s == nil {
		return time.Time{}, ErrInvalidInput
	}

	v := strings.TrimSpace(*s)
	if v == "" {
		return time.Time{}, ErrInvalidInput
	}

	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, ErrInvalidInput
	}

	return t.UTC(), nil
}
