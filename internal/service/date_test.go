package service

import (
	"errors"
	"testing"
	"time"
)

func strPtr(s string) *string {
	return &s
}

func TestParseDateTime(t *testing.T) {
	beijingTimeInUTC := time.Date(2026, 12, 31, 2, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		in      *string
		want    time.Time
		wantErr bool
	}{
		{"RFC3339 with +08:00", strPtr("2026-12-31T10:00:00+08:00"), beijingTimeInUTC, false},
		{"RFC3339 with Z", strPtr("2026-12-31T02:00:00Z"), beijingTimeInUTC, false},
		{"whitespace is trimmed", strPtr(" 2026-12-31T10:00:00+08:00 "), beijingTimeInUTC, false},
		{"missing", nil, time.Time{}, true},
		{"empty", strPtr(""), time.Time{}, true},
		{"blank", strPtr("   "), time.Time{}, true},
		{"date only", strPtr("2026-12-31"), time.Time{}, true},
		{"no timezone", strPtr("2026-12-31T10:00:00"), time.Time{}, true},
		{"not a date time", strPtr("not-a-time"), time.Time{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDateTime(tt.in)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidInput) {
					t.Fatalf("got error %v, want ErrInvalidInput", err)
				}
				if !got.IsZero() {
					t.Fatalf("got non-zero time %v on error", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !got.Equal(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			if got.Location() != time.UTC {
				t.Fatalf("got location %v, want time.UTC", got.Location())
			}
		})
	}
}

func TestNormalizeDate(t *testing.T) {
	tests := []struct {
		name    string
		in      *string
		want    *string
		wantErr bool
	}{
		{"missing", nil, nil, false},
		{"empty", strPtr(""), nil, false},
		{"blank", strPtr("   "), nil, false},
		{"valid", strPtr(" 2026-12-31 "), strPtr("2026-12-31"), false},
		{"date time is not a date", strPtr("2026-12-31T10:00:00+08:00"), nil, true},
		{"wrong separator", strPtr("2026/12/31"), nil, true},
		{"invalid day", strPtr("2026-02-30"), nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeDate(tt.in)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidInput) {
					t.Fatalf("got error %v, want ErrInvalidInput", err)
				}
				if got != nil {
					t.Fatalf("got %q on error, want nil", *got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.want == nil {
				if got != nil {
					t.Fatalf("got %q, want nil", *got)
				}
				return
			}
			if got == nil || *got != *tt.want {
				t.Fatalf("got %v, want %q", got, *tt.want)
			}
		})
	}
}
