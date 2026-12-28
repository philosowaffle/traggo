package export

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseBound(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		endOfDay bool
		expected time.Time
		wantErr  bool
	}{
		{
			name:     "rfc3339",
			raw:      "2026-12-01T09:30:00-07:00",
			expected: time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC),
		},
		{
			name:     "date from is start of day",
			raw:      "2026-12-01",
			expected: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "date to is end of day",
			raw:      "2026-12-01",
			endOfDay: true,
			expected: time.Date(2026, 12, 1, 23, 59, 59, 999999999, time.UTC),
		},
		{name: "garbage", raw: "nope", wantErr: true},
		{name: "empty", raw: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := parseBound(tt.raw, tt.endOfDay)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.True(t, tt.expected.Equal(actual), "expected %s, got %s", tt.expected, actual)
		})
	}
}
