package model

import "time"

type Application struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"-"`
	Company       string    `json:"company"`
	JobTitle      string    `json:"job_title"`
	Channel       string    `json:"channel"`
	ResumeVersion string    `json:"resume_version"`
	AppliedOn     *string   `json:"applied_on"`
	DeadlineOn    *string   `json:"deadline_on"`
	Outcome       *string   `json:"outcome"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
