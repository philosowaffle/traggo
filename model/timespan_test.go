package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTimeSpan_StartInOffset(t *testing.T) {
	startUTC, err := time.Parse(time.RFC3339, "2026-12-01T16:00:00Z")
	require.NoError(t, err)
	span := TimeSpan{StartUTC: startUTC, OffsetUTC: -7 * 60 * 60}
	assert.Equal(t, "2026-12-01T09:00:00-07:00", span.StartInOffset().Format(time.RFC3339))
}

func TestTimeSpan_EndInOffset(t *testing.T) {
	startUTC, err := time.Parse(time.RFC3339, "2026-12-01T16:00:00Z")
	require.NoError(t, err)
	endUTC, err := time.Parse(time.RFC3339, "2026-12-01T17:30:00Z")
	require.NoError(t, err)

	span := TimeSpan{StartUTC: startUTC, EndUTC: &endUTC, OffsetUTC: -7 * 60 * 60}
	end := span.EndInOffset()
	require.NotNil(t, end)
	assert.Equal(t, "2026-12-01T10:30:00-07:00", end.Format(time.RFC3339))
}

func TestUserWallClock(t *testing.T) {
	instant, err := time.Parse(time.RFC3339, "2024-01-01T01:30:00Z")
	require.NoError(t, err)
	assert.Equal(t, time.Date(2024, 1, 1, 15, 30, 0, 0, time.UTC), UserWallClock(instant, 14*60*60))
	assert.Equal(t, time.Date(2023, 12, 31, 18, 30, 0, 0, time.UTC), UserWallClock(instant, -7*60*60))
}

func TestTimeSpan_SetEnd_keepsSpanOffset(t *testing.T) {
	end, err := time.Parse(time.RFC3339, "2024-01-01T13:30:00Z")
	require.NoError(t, err)

	span := TimeSpan{OffsetUTC: 7200}
	span.SetEnd(end)

	require.NotNil(t, span.EndUTC)
	require.NotNil(t, span.EndUserTime)
	assert.Equal(t, time.Date(2024, 1, 1, 13, 30, 0, 0, time.UTC), *span.EndUTC)
	assert.Equal(t, time.Date(2024, 1, 1, 15, 30, 0, 0, time.UTC), *span.EndUserTime)
	assert.Equal(t, time.UTC, span.EndUserTime.Location())
}

func TestTimeSpan_EndInOffset_running(t *testing.T) {
	span := TimeSpan{}
	assert.Nil(t, span.EndInOffset())

	zero := time.Time{}
	span = TimeSpan{EndUTC: &zero}
	assert.Nil(t, span.EndInOffset())
}
