package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/model"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/repository"
)

var ErrApplicationNotFound = errors.New("application: 投递不存在")

type ApplicationService struct {
	apps *repository.ApplicationRepository
}

func NewApplicationService(apps *repository.ApplicationRepository) *ApplicationService {
	return &ApplicationService{apps: apps}
}

type CreateApplicationInput struct {
	Company       string
	JobTitle      string
	Channel       string
	ResumeVersion string
	AppliedOn     *string
	DeadlineOn    *string
}

func (s *ApplicationService) Create(ctx context.Context, userID int64, in CreateApplicationInput) (*model.Application, error) {
	in.Company = strings.TrimSpace(in.Company)
	in.JobTitle = strings.TrimSpace(in.JobTitle)
	in.Channel = strings.TrimSpace(in.Channel)
	in.ResumeVersion = strings.TrimSpace(in.ResumeVersion)

	if in.Company == "" || in.JobTitle == "" ||
		utf8.RuneCountInString(in.Company) > 100 ||
		utf8.RuneCountInString(in.JobTitle) > 100 ||
		utf8.RuneCountInString(in.Channel) > 50 ||
		utf8.RuneCountInString(in.ResumeVersion) > 100 {
		return nil, ErrInvalidInput
	}

	appliedOn, err := normalizeDate(in.AppliedOn)
	if err != nil {
		return nil, err
	}
	deadlineOn, err := normalizeDate(in.DeadlineOn)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	app := &model.Application{
		UserID:        userID,
		Company:       in.Company,
		JobTitle:      in.JobTitle,
		Channel:       in.Channel,
		ResumeVersion: in.ResumeVersion,
		AppliedOn:     appliedOn,
		DeadlineOn:    deadlineOn,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	id, err := s.apps.Create(ctx, app)
	if err != nil {
		return nil, fmt.Errorf("create application: %w", err)
	}
	app.ID = id
	return app, nil
}

func (s *ApplicationService) List(ctx context.Context, userID int64, q string) ([]model.Application, error) {
	apps, err := s.apps.ListByUser(ctx, userID, strings.TrimSpace(q))
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}
	return apps, nil
}

func (s *ApplicationService) GetByID(ctx context.Context, userID, id int64) (*model.Application, error) {
	app, err := s.apps.GetByID(ctx, userID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrApplicationNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get application: %w", err)
	}
	return app, nil
}

func normalizeDate(s *string) (*string, error) {
	if s == nil {
		return nil, nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil, nil
	}

	if _, err := time.Parse("2006-01-02", v); err != nil {
		return nil, ErrInvalidInput
	}
	return &v, nil
}
