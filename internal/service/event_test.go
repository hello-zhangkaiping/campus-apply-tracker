package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/repository"
)

func newTestEventService(db *sql.DB) *EventService {
	return NewEventService(
		repository.NewApplicationRepository(db),
		repository.NewEventRepository(db),
	)
}

func validEventInput() CreateEventInput {
	return CreateEventInput{
		Name:        "一面",
		ScheduledAt: strPtr("2026-12-31T10:00:00+08:00"),
		Note:        "线上面试",
	}
}

func TestCreateEventSuccess(t *testing.T) {
	db := openTestDB(t)
	userID := seedUser(t, db, "event_success_user")
	appID := seedApplication(t, db, userID, strPtr("2026-12-01"), nil)
	svc := newTestEventService(db)

	got, err := svc.Create(context.Background(), userID, appID, CreateEventInput{
		Name:        " 一面 ",
		ScheduledAt: strPtr("2026-12-31T10:00:00+08:00"),
		Note:        " 线上面试 ",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if got.ID <= 0 {
		t.Fatalf("got id %d, want a positive id", got.ID)
	}
	if got.ApplicationID != appID {
		t.Errorf("ApplicationID = %d, want %d", got.ApplicationID, appID)
	}
	if got.Name != "一面" {
		t.Errorf("Name = %q, want %q", got.Name, "一面")
	}
	if got.Note != "线上面试" {
		t.Errorf("Note = %q, want %q", got.Note, "线上面试")
	}
	if got.Status != "pending" {
		t.Errorf("Status = %q, want %q", got.Status, "pending")
	}

	wantScheduledAt := time.Date(2026, 12, 31, 2, 0, 0, 0, time.UTC)
	if !got.ScheduledAt.Equal(wantScheduledAt) {
		t.Errorf("ScheduledAt = %v, want %v", got.ScheduledAt, wantScheduledAt)
	}
	if got.ScheduledAt.Location() != time.UTC {
		t.Errorf("ScheduledAt location = %v, want time.UTC", got.ScheduledAt.Location())
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Errorf("CreatedAt / UpdatedAt must be set: %v / %v", got.CreatedAt, got.UpdatedAt)
	}

	// Confirm that what was returned is also what was stored in MySQL.
	var (
		dbApplicationID int64
		dbName          string
		dbScheduledAt   time.Time
		dbStatus        string
		dbNote          string
	)
	err = db.QueryRow(`
		SELECT application_id, name, scheduled_at, status, note
		FROM application_events WHERE id = ?`, got.ID,
	).Scan(&dbApplicationID, &dbName, &dbScheduledAt, &dbStatus, &dbNote)
	if err != nil {
		t.Fatalf("read inserted event: %v", err)
	}
	if dbApplicationID != appID || dbName != "一面" || dbStatus != "pending" || dbNote != "线上面试" {
		t.Errorf("stored row = (%d, %q, %q, %q), want (%d, %q, %q, %q)",
			dbApplicationID, dbName, dbStatus, dbNote, appID, "一面", "pending", "线上面试")
	}
	if !dbScheduledAt.Equal(wantScheduledAt) {
		t.Errorf("stored scheduled_at = %v, want %v", dbScheduledAt, wantScheduledAt)
	}
	if n := countEvents(t, db); n != 1 {
		t.Errorf("event count = %d, want 1", n)
	}
}

func TestCreateEventRejectsInvalidInput(t *testing.T) {
	db := openTestDB(t)
	userID := seedUser(t, db, "event_invalid_user")
	appID := seedApplication(t, db, userID, strPtr("2026-12-01"), nil)
	svc := newTestEventService(db)

	tests := []struct {
		name string
		in   CreateEventInput
	}{
		{"empty name", CreateEventInput{
			Name:        "",
			ScheduledAt: strPtr("2026-12-31T10:00:00+08:00"),
		}},
		{"blank name", CreateEventInput{
			Name:        "   ",
			ScheduledAt: strPtr("2026-12-31T10:00:00+08:00"),
		}},
		{"name too long", CreateEventInput{
			Name:        strings.Repeat("名", 51),
			ScheduledAt: strPtr("2026-12-31T10:00:00+08:00"),
		}},
		{"note too long", CreateEventInput{
			Name:        "一面",
			ScheduledAt: strPtr("2026-12-31T10:00:00+08:00"),
			Note:        strings.Repeat("a", 501),
		}},
		{"missing scheduled_at", CreateEventInput{
			Name: "一面",
		}},
		{"blank scheduled_at", CreateEventInput{
			Name:        "一面",
			ScheduledAt: strPtr("   "),
		}},
		{"date only", CreateEventInput{
			Name:        "一面",
			ScheduledAt: strPtr("2026-12-31"),
		}},
		{"no timezone", CreateEventInput{
			Name:        "一面",
			ScheduledAt: strPtr("2026-12-31T10:00:00"),
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Create(context.Background(), userID, appID, tt.in)
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Create() error = %v, want ErrInvalidInput", err)
			}
			if got != nil {
				t.Fatalf("Create() returned %+v on error, want nil", got)
			}
		})
	}

	if n := countEvents(t, db); n != 0 {
		t.Errorf("event count = %d, want 0 after rejected input", n)
	}
}

func TestCreateEventRejectsForeignOrMissingApplication(t *testing.T) {
	db := openTestDB(t)
	userID := seedUser(t, db, "event_owner")
	otherUserID := seedUser(t, db, "event_other_user")
	otherAppID := seedApplication(t, db, otherUserID, strPtr("2026-12-01"), nil)
	svc := newTestEventService(db)

	tests := []struct {
		name  string
		appID int64
	}{
		{"missing application", 9_000_000_000_000},
		{"other user's application", otherAppID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Create(context.Background(), userID, tt.appID, validEventInput())
			if !errors.Is(err, ErrApplicationNotFound) {
				t.Fatalf("Create() error = %v, want ErrApplicationNotFound", err)
			}
			if got != nil {
				t.Fatalf("Create() returned %+v on error, want nil", got)
			}
		})
	}

	if n := countEvents(t, db); n != 0 {
		t.Errorf("event count = %d, want 0 after rejected application", n)
	}
}

func TestCreateEventRejectsApplicationInInvalidState(t *testing.T) {
	db := openTestDB(t)
	userID := seedUser(t, db, "event_state_user")
	svc := newTestEventService(db)

	tests := []struct {
		name      string
		appliedOn *string
		outcome   *string
	}{
		{"not applied yet", nil, nil},
		{"outcome already set", strPtr("2026-12-01"), strPtr("offer")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appID := seedApplication(t, db, userID, tt.appliedOn, tt.outcome)
			got, err := svc.Create(context.Background(), userID, appID, validEventInput())
			if !errors.Is(err, ErrEventStateConflict) {
				t.Fatalf("Create() error = %v, want ErrEventStateConflict", err)
			}
			if got != nil {
				t.Fatalf("Create() returned %+v on error, want nil", got)
			}
		})
	}

	if n := countEvents(t, db); n != 0 {
		t.Errorf("event count = %d, want 0 after rejected state", n)
	}
}

func TestCreateEventAllowsPastScheduledAt(t *testing.T) {
	db := openTestDB(t)
	userID := seedUser(t, db, "event_past_user")
	appID := seedApplication(t, db, userID, strPtr("2020-01-01"), nil)
	svc := newTestEventService(db)

	in := CreateEventInput{
		Name:        "笔试补录",
		ScheduledAt: strPtr("2020-06-01T09:00:00+08:00"),
	}
	got, err := svc.Create(context.Background(), userID, appID, in)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.ID <= 0 {
		t.Fatalf("got id %d, want a positive id", got.ID)
	}
}
