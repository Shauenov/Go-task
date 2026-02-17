package service

import (
	"testing"
	"time"
)

func TestParseDate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		want     time.Time
		wantErr  bool
	}{
		{
			name:  "Valid Date",
			input: "07-2025",
			want:  time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name:    "Invalid Format",
			input:   "2025-07",
			want:    time.Time{},
			wantErr: true,
		},
		{
			name:    "Invalid Month",
			input:   "13-2025",
			want:    time.Time{},
			wantErr: true,
		},
		{
			name:    "Empty String",
			input:   "",
			want:    time.Time{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDate(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseDate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !got.Equal(tt.want) {
				t.Errorf("parseDate() = %v, want %v", got, tt.want)
			}
		})
	}
}
