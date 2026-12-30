package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/repository"
)

func TestUpdateApplicationChangesOnlyProvidedFields(t *testing.T) {
	db := openTestDB(t)
	userID := seedUser(t, db, "update_fields_user")
	appID := seedApplication(t, db, userID, strPtr("2026-12-01"), nil)

	_, err := db.Exec(`
		UPDATE applications
		SET company = 'Old Co', job_title = 'Old Role', channel = 'referral',
		    resume_version = 'v1', deadline_on = '2026-12-20'
		WHERE id = ?`, appID)
	if err != nil {
		t.Fatalf("prepare application: %v", err)
	}

	svc := NewApplicationService(repository.NewApplicationRepository(db))
	ctx := context.Background()

	got, err := svc.Update(ctx, userID, appID, UpdateApplicationInput{
		Company: strPtr("New Co"),
	})
	if err != nil {
		t.Fatalf("Update(company) error = %v", err)
	}
	if got.Company != "New Co" {
		t.Errorf("Company = %q, want %q", got.Company, "New Co")
	}
	// The fields that were not sent must stay unchanged.
	if got.JobTitle != "Old Role" || got.Channel != "referral" || got.ResumeVersion != "v1" {
		t.Errorf("unrelated text fields changed: job_title=%q channel=%q resume_version=%q",
			got.JobTitle, got.Channel, got.ResumeVersion)
	}
	if got.AppliedOn == nil || *got.AppliedOn != "2026-12-01" {
		t.Errorf("AppliedOn = %v, want 2026-12-01", got.AppliedOn)
	}
	if got.DeadlineOn == nil || *got.DeadlineOn != "2026-12-20" {
		t.Errorf("DeadlineOn = %v, want 2026-12-20", got.DeadlineOn)
	}
	if got.Outcome != nil {
		t.Errorf("Outcome = %q, want nil", *got.Outcome)
	}

	// channel and resume_version are allowed to be empty strings.
	got, err = svc.Update(ctx, userID, appID, UpdateApplicationInput{
		Channel:       strPtr(""),
		ResumeVersion: strPtr(""),
	})
	if err != nil {
		t.Fatalf("Update(clear channel/resume) error = %v", err)
	}
	if got.Channel != "" || got.ResumeVersion != "" {
		t.Errorf("Channel/ResumeVersion = %q/%q, want empty strings", got.Channel, got.ResumeVersion)
	}

	// Explicit nil clears a nullable field; a non-nil value sets it.
	got, err = svc.Update(ctx, userID, appID, UpdateApplicationInput{
		AppliedOnSet:  true,
		AppliedOn:     nil,
		DeadlineOnSet: true,
		DeadlineOn:    strPtr("2026-12-31"),
		OutcomeSet:    true,
		Outcome:       strPtr("offer"),
	})
	if err != nil {
		t.Fatalf("Update(clear applied_on + set deadline/outcome) error = %v", err)
	}
	if got.AppliedOn != nil {
		t.Errorf("AppliedOn = %v, want nil", *got.AppliedOn)
	}
	if got.DeadlineOn == nil || *got.DeadlineOn != "2026-12-31" {
		t.Errorf("DeadlineOn = %v, want 2026-12-31", got.DeadlineOn)
	}
	if got.Outcome == nil || *got.Outcome != "offer" {
		t.Errorf("Outcome = %v, want offer", got.Outcome)
	}

	got, err = svc.Update(ctx, userID, appID, UpdateApplicationInput{
		OutcomeSet: true,
		Outcome:    nil,
	})
	if err != nil {
		t.Fatalf("Update(clear outcome) error = %v", err)
	}
	if got.Outcome != nil {
		t.Errorf("Outcome = %v, want nil", *got.Outcome)
	}

	// Read the row again to make sure the changes were persisted.
	persisted, err := svc.GetByID(ctx, userID, appID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if persisted.Company != "New Co" || persisted.Channel != "" ||
		persisted.ResumeVersion != "" || persisted.AppliedOn != nil ||
		persisted.Outcome != nil || persisted.DeadlineOn == nil ||
		*persisted.DeadlineOn != "2026-12-31" {
		t.Errorf("persisted application does not match the updates: %+v", persisted)
	}
}

func TestUpdateApplicationRejectsInvalidInput(t *testing.T) {
	db := openTestDB(t)
	userID := seedUser(t, db, "update_invalid_user")
	appID := seedApplication(t, db, userID, strPtr("2026-12-01"), nil)
	svc := NewApplicationService(repository.NewApplicationRepository(db))
	ctx := context.Background()

	tests := []struct {
		name string
		in   UpdateApplicationInput
	}{
		{"no fields", UpdateApplicationInput{}},
		{"blank company", UpdateApplicationInput{Company: strPtr("   ")}},
		{"blank job_title", UpdateApplicationInput{JobTitle: strPtr("")}},
		{"channel too long", UpdateApplicationInput{Channel: strPtr(strings.Repeat("a", 51))}},
		{"resume_version too long", UpdateApplicationInput{ResumeVersion: strPtr(strings.Repeat("a", 101))}},
		{"invalid outcome", UpdateApplicationInput{OutcomeSet: true, Outcome: strPtr("hired")}},
		{"invalid applied_on", UpdateApplicationInput{AppliedOnSet: true, AppliedOn: strPtr("2026-02-30")}},
		{"invalid deadline_on", UpdateApplicationInput{DeadlineOnSet: true, DeadlineOn: strPtr("tomorrow")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Update(ctx, userID, appID, tt.in)
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Update() error = %v, want ErrInvalidInput", err)
			}
			if got != nil {
				t.Fatalf("Update() returned %+v on error, want nil", got)
			}
		})
	}

	after, err := svc.GetByID(ctx, userID, appID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if after.Company != "Test Co" || after.AppliedOn == nil || *after.AppliedOn != "2026-12-01" {
		t.Errorf("application changed after rejected input: %+v", after)
	}
}

func TestUpdateApplicationRejectsForeignApplication(t *testing.T) {
	db := openTestDB(t)
	ownerID := seedUser(t, db, "update_owner")
	otherUserID := seedUser(t, db, "update_other_user")
	appID := seedApplication(t, db, ownerID, strPtr("2026-12-01"), nil)
	svc := NewApplicationService(repository.NewApplicationRepository(db))
	ctx := context.Background()

	got, err := svc.Update(ctx, otherUserID, appID, UpdateApplicationInput{
		Company: strPtr("Hacked Co"),
	})
	if !errors.Is(err, ErrApplicationNotFound) {
		t.Fatalf("Update() error = %v, want ErrApplicationNotFound", err)
	}
	if got != nil {
		t.Fatalf("Update() returned %+v on error, want nil", got)
	}

	after, err := svc.GetByID(ctx, ownerID, appID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if after.Company != "Test Co" {
		t.Errorf("Company = %q, want it unchanged as %q", after.Company, "Test Co")
	}
}
