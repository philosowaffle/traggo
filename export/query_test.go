package export

import (
	"fmt"
	"testing"
	"time"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func spanIDs(spans []model.TimeSpan) []int {
	ids := make([]int, 0, len(spans))
	for _, span := range spans {
		ids = append(ids, span.ID)
	}
	return ids
}

func TestLoad_overlapAndBoundaries(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	from, _ := time.Parse(time.RFC3339, "2026-06-10T09:00:00Z")
	to, _ := time.Parse(time.RFC3339, "2026-06-10T10:00:00Z")

	before := user.TimeSpan("2026-06-10T08:00:00Z", "2026-06-10T08:30:00Z")
	crossesFrom := user.TimeSpan("2026-06-10T08:30:00Z", "2026-06-10T09:30:00Z")
	fullyInside := user.TimeSpan("2026-06-10T09:15:00Z", "2026-06-10T09:45:00Z")
	crossesTo := user.TimeSpan("2026-06-10T09:30:00Z", "2026-06-10T11:00:00Z")
	startsAtTo := user.TimeSpan("2026-06-10T10:00:00Z", "2026-06-10T10:30:00Z")
	endsAtFrom := user.TimeSpan("2026-06-10T08:30:00Z", "2026-06-10T09:00:00Z")
	after := user.TimeSpan("2026-06-10T10:30:00Z", "2026-06-10T11:00:00Z")
	runningStartedBeforeTo := user.RunningTimeSpan("2026-06-10T07:00:00Z")
	runningStartedAtTo := user.RunningTimeSpan("2026-06-10T10:00:00Z")
	runningStartedAfterTo := user.RunningTimeSpan("2026-06-10T10:30:00Z")

	spans, err := Load(db.DB, user.User.ID, []int{user.Profile.ID}, from, to)
	require.NoError(t, err)

	expected := []int{
		runningStartedBeforeTo.TimeSpan.ID,
		crossesFrom.TimeSpan.ID,
		endsAtFrom.TimeSpan.ID,
		fullyInside.TimeSpan.ID,
		crossesTo.TimeSpan.ID,
		startsAtTo.TimeSpan.ID,
		runningStartedAtTo.TimeSpan.ID,
	}
	assert.Equal(t, expected, spanIDs(spans))
	assert.NotContains(t, spanIDs(spans), before.TimeSpan.ID)
	assert.NotContains(t, spanIDs(spans), after.TimeSpan.ID)
	assert.NotContains(t, spanIDs(spans), runningStartedAfterTo.TimeSpan.ID)
}

func TestLoad_crossOffsetSpanInStartOffsetLocalDay(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)

	start := test.Time("2024-01-01T15:00:00+02:00")
	end := test.Time("2024-01-01T13:30:00+00:00")
	_, offset := start.Zone()
	span := model.TimeSpan{
		UserID:        user.User.ID,
		ProfileID:     user.Profile.ID,
		StartUTC:      start.UTC(),
		StartUserTime: model.UserWallClock(start, offset),
		OffsetUTC:     offset,
	}
	span.SetEnd(end)
	require.NoError(t, db.DB.Create(&span).Error)

	// 14:00-16:00 on the start-offset local day: the repaired end_user_time (15:30)
	// is inside; the old stop-zone end_user_time (13:30) would have excluded it.
	from := test.Time("2024-01-01T14:00:00Z")
	to := test.Time("2024-01-01T16:00:00Z")
	spans, err := Load(db.DB, user.User.ID, []int{user.Profile.ID}, from, to)
	require.NoError(t, err)
	require.Len(t, spans, 1)
	assert.Equal(t, []int{span.ID}, spanIDs(spans))

	record := ToRecord(spans[0])
	assert.Equal(t, "2024-01-01T15:00:00+02:00", record.Start)
	require.NotNil(t, record.End)
	assert.Equal(t, "2024-01-01T15:30:00+02:00", *record.End)
	require.NotNil(t, record.DurationSeconds)
	assert.Equal(t, int64(1800), *record.DurationSeconds)
}

func TestLoad_otherUserAndProfileScope(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	other := db.User(2)

	from, _ := time.Parse(time.RFC3339, "2026-06-10T09:00:00Z")
	to, _ := time.Parse(time.RFC3339, "2026-06-10T10:00:00Z")

	defaultSpan := user.TimeSpan("2026-06-10T09:10:00Z", "2026-06-10T09:20:00Z")
	workSpan := work.TimeSpan("2026-06-10T09:15:00Z", "2026-06-10T09:25:00Z")
	workTimer := work.RunningTimeSpan("2026-06-10T09:30:00Z")
	otherSpan := other.TimeSpan("2026-06-10T09:10:00Z", "2026-06-10T09:20:00Z")

	spans, err := Load(db.DB, user.User.ID, []int{user.Profile.ID}, from, to)
	require.NoError(t, err)
	assert.Equal(t, []int{defaultSpan.TimeSpan.ID}, spanIDs(spans))

	spans, err = Load(db.DB, user.User.ID, []int{user.Profile.ID, work.Profile.ID}, from, to)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int{defaultSpan.TimeSpan.ID, workSpan.TimeSpan.ID, workTimer.TimeSpan.ID}, spanIDs(spans))
	assert.Equal(t, []int{defaultSpan.TimeSpan.ID, workSpan.TimeSpan.ID, workTimer.TimeSpan.ID}, spanIDs(spans))
	assert.NotContains(t, spanIDs(spans), otherSpan.TimeSpan.ID)
}

func TestLoad_ordersByStartThenID(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	from, _ := time.Parse(time.RFC3339, "2026-06-10T00:00:00Z")
	to, _ := time.Parse(time.RFC3339, "2026-06-10T23:59:59Z")

	late := user.TimeSpan("2026-06-10T12:00:00Z", "2026-06-10T13:00:00Z")
	early := user.TimeSpan("2026-06-10T08:00:00Z", "2026-06-10T09:00:00Z")
	sameStartFirst := user.TimeSpan("2026-06-10T10:00:00Z", "2026-06-10T10:30:00Z")
	sameStartSecond := user.TimeSpan("2026-06-10T10:00:00Z", "2026-06-10T10:45:00Z")

	spans, err := Load(db.DB, user.User.ID, []int{user.Profile.ID}, from, to)
	require.NoError(t, err)
	assert.Equal(t, []int{early.TimeSpan.ID, sameStartFirst.TimeSpan.ID, sameStartSecond.TimeSpan.ID, late.TimeSpan.ID}, spanIDs(spans))
}

func TestLoad_attachesTagsAndPreservesRepeatedKeys(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	from, _ := time.Parse(time.RFC3339, "2026-06-10T00:00:00Z")
	to, _ := time.Parse(time.RFC3339, "2026-06-10T23:59:59Z")

	first := user.TimeSpan("2026-06-10T08:00:00Z", "2026-06-10T09:00:00Z").Tag("project", "traggo").Tag("project", "second")
	second := user.TimeSpan("2026-06-10T10:00:00Z", "2026-06-10T11:00:00Z").Tag("type", "dev")

	spans, err := Load(db.DB, user.User.ID, []int{user.Profile.ID}, from, to)
	require.NoError(t, err)
	require.Len(t, spans, 2)
	assert.Equal(t, []model.TimeSpanTag{
		{TimeSpanID: first.TimeSpan.ID, Key: "project", StringValue: "traggo"},
		{TimeSpanID: first.TimeSpan.ID, Key: "project", StringValue: "second"},
	}, spans[0].Tags)
	assert.Equal(t, []model.TimeSpanTag{
		{TimeSpanID: second.TimeSpan.ID, Key: "type", StringValue: "dev"},
	}, spans[1].Tags)
}

func TestLoad_tagChunkingBeyond500Spans(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	from, _ := time.Parse(time.RFC3339, "2026-06-10T00:00:00Z")
	to, _ := time.Parse(time.RFC3339, "2026-06-10T23:59:59Z")

	const total = 505
	start := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)
	for i := 0; i < total; i++ {
		startUTC := start.Add(time.Duration(i) * time.Second)
		endUTC := startUTC.Add(time.Minute)
		startUser := model.Time(startUTC).OmitTimeZone()
		endUser := model.Time(endUTC).OmitTimeZone()
		span := model.TimeSpan{
			UserID:        user.User.ID,
			ProfileID:     user.Profile.ID,
			StartUTC:      startUTC,
			EndUTC:        &endUTC,
			StartUserTime: startUser,
			EndUserTime:   &endUser,
			OffsetUTC:     0,
		}
		require.NoError(t, db.DB.Create(&span).Error)
		if i == 0 || i == 499 || i == 500 || i == total-1 {
			tag := model.TimeSpanTag{TimeSpanID: span.ID, Key: "chunk", StringValue: fmt.Sprint(i)}
			require.NoError(t, db.DB.Create(&tag).Error)
		}
	}

	spans, err := Load(db.DB, user.User.ID, []int{user.Profile.ID}, from, to)
	require.NoError(t, err)
	require.Len(t, spans, total)
	for _, idx := range []int{0, 499, 500, total - 1} {
		require.Len(t, spans[idx].Tags, 1, "span index %d", idx)
		assert.Equal(t, fmt.Sprint(idx), spans[idx].Tags[0].StringValue)
	}
	assert.Empty(t, spans[1].Tags)
}
