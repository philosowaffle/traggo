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

func TestTimeSpan_EndInOffset_running(t *testing.T) {
	span := TimeSpan{}
	assert.Nil(t, span.EndInOffset())

	zero := time.Time{}
	span = TimeSpan{EndUTC: &zero}
	assert.Nil(t, span.EndInOffset())
}
