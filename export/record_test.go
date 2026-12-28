package export

import (
	"testing"
	"time"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToRecord_finishedSpanWithOffsetAndTags(t *testing.T) {
	span := model.TimeSpan{
		StartUTC:  test.Time("2026-12-01T16:00:00Z"),
		EndUTC:    test.TimeP("2026-12-01T17:30:00Z"),
		OffsetUTC: -7 * 60 * 60,
		Tags: []model.TimeSpanTag{
			{Key: "project", StringValue: "traggo"},
			{Key: "project", StringValue: "second"},
		},
		Note: "write docs",
	}

	record := ToRecord(span)

	assert.Equal(t, "2026-12-01T09:00:00-07:00", record.Start)
	require.NotNil(t, record.End)
	assert.Equal(t, "2026-12-01T10:30:00-07:00", *record.End)
	require.NotNil(t, record.DurationSeconds)
	assert.Equal(t, int64(5400), *record.DurationSeconds)
	assert.Equal(t, []Tag{{Key: "project", Value: "traggo"}, {Key: "project", Value: "second"}}, record.Tags)
	assert.Equal(t, "write docs", record.Note)
}

func TestToRecord_runningTimer(t *testing.T) {
	span := model.TimeSpan{
		StartUTC:  test.Time("2026-12-28T15:00:00Z"),
		OffsetUTC: -7 * 60 * 60,
	}
	record := ToRecord(span)

	assert.Equal(t, "2026-12-28T08:00:00-07:00", record.Start)
	assert.Nil(t, record.End)
	assert.Nil(t, record.DurationSeconds)
	assert.NotNil(t, record.Tags)
	assert.Empty(t, record.Tags)
	assert.Equal(t, "", record.Note)
}

func TestToRecord_truncatesFractionalSeconds(t *testing.T) {
	start := test.Time("2026-12-01T09:00:00Z")
	end := start.Add(90*time.Second + 500*time.Millisecond)
	record := ToRecord(model.TimeSpan{StartUTC: start, EndUTC: &end})
	require.NotNil(t, record.DurationSeconds)
	assert.Equal(t, int64(90), *record.DurationSeconds)
}
