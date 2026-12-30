package database

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustParseTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	require.NoError(t, err)
	return parsed
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func seedMigrationUser(t *testing.T, db *gorm.DB) {
	t.Helper()
	require.NoError(t, db.Create(&model.User{ID: 1, Name: "a"}).Error)
	require.NoError(t, db.Create(&model.Profile{ID: 1, UserID: 1, Name: "Default"}).Error)
}

func fetchTimeSpans(t *testing.T, db *gorm.DB) []model.TimeSpan {
	t.Helper()
	var spans []model.TimeSpan
	require.NoError(t, db.Preload("Tags").Order("id asc").Find(&spans).Error)
	return spans
}

func TestMigrateTimeSpanUserTimes_RepairsExistingRows(t *testing.T) {
	db, err := New("sqlite3", ":memory:")
	require.NoError(t, err)
	defer db.Close()
	seedMigrationUser(t, db)
	// Simulate a database created before the one-shot marker existed.
	require.NoError(t, db.Exec("DELETE FROM schema_markers").Error)

	// (a) Cross-offset ended span: end_user_time was stored in the stop zone.
	require.NoError(t, db.Create(&model.TimeSpan{
		ID:            1,
		UserID:        1,
		ProfileID:     1,
		StartUTC:      mustParseTime(t, "2024-01-01T13:00:00Z"),
		StartUserTime: mustParseTime(t, "2024-01-01T15:00:00Z"),
		EndUTC:        timePtr(mustParseTime(t, "2024-01-01T13:30:00Z")),
		EndUserTime:   timePtr(mustParseTime(t, "2024-01-01T13:30:00Z")),
		OffsetUTC:     7200,
		Note:          "keep a",
		Tags:          []model.TimeSpanTag{{Key: "type", StringValue: "work"}},
	}).Error)
	// (b) Legacy row: offset_utc=0 but start_user_time is local wall-clock.
	require.NoError(t, db.Create(&model.TimeSpan{
		ID:            2,
		UserID:        1,
		ProfileID:     1,
		StartUTC:      mustParseTime(t, "2024-01-01T13:00:00Z"),
		StartUserTime: mustParseTime(t, "2024-01-01T15:00:00Z"),
		EndUTC:        timePtr(mustParseTime(t, "2024-01-01T13:30:00Z")),
		EndUserTime:   timePtr(mustParseTime(t, "2024-01-01T13:30:00Z")),
		OffsetUTC:     0,
		Note:          "legacy",
	}).Error)
	// (c) Legacy running timer: offset is repaired, end columns stay NULL.
	require.NoError(t, db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        1,
		ProfileID:     1,
		StartUTC:      mustParseTime(t, "2024-01-01T13:00:00Z"),
		StartUserTime: mustParseTime(t, "2024-01-01T15:00:00Z"),
		OffsetUTC:     0,
		Note:          "running",
	}).Error)
	// (d) Row whose derived offset is not a whole minute is left untouched.
	require.NoError(t, db.Create(&model.TimeSpan{
		ID:            4,
		UserID:        1,
		ProfileID:     1,
		StartUTC:      mustParseTime(t, "2024-01-01T13:00:00Z"),
		StartUserTime: mustParseTime(t, "2024-01-01T15:00:30Z"),
		EndUTC:        timePtr(mustParseTime(t, "2024-01-01T13:30:00Z")),
		EndUserTime:   timePtr(mustParseTime(t, "2024-01-01T13:30:00Z")),
		OffsetUTC:     0,
		Note:          "invalid",
	}).Error)
	// (e) Row already satisfying the invariant remains valid.
	require.NoError(t, db.Create(&model.TimeSpan{
		ID:            5,
		UserID:        1,
		ProfileID:     1,
		StartUTC:      mustParseTime(t, "2024-01-01T13:00:00Z"),
		StartUserTime: mustParseTime(t, "2024-01-01T15:00:00Z"),
		EndUTC:        timePtr(mustParseTime(t, "2024-01-01T13:30:00Z")),
		EndUserTime:   timePtr(mustParseTime(t, "2024-01-01T15:30:00Z")),
		OffsetUTC:     7200,
		Note:          "valid",
	}).Error)

	before := fetchTimeSpans(t, db)
	require.Len(t, before, 5)

	require.NoError(t, migrateTimeSpanUserTimes(db))

	var markerCount int
	require.NoError(t, db.Model(new(model.SchemaMarker)).Where("name = ?", timeSpanUserTimeMarker).Count(&markerCount).Error)
	assert.Equal(t, 1, markerCount)

	after := fetchTimeSpans(t, db)
	require.Len(t, after, 5)

	// (a) repaired end_user_time in the start offset; tags, note and id preserved.
	assert.Equal(t, 1, after[0].ID)
	assert.Equal(t, 7200, after[0].OffsetUTC)
	assert.Equal(t, model.UserWallClock(mustParseTime(t, "2024-01-01T13:30:00Z"), 7200), *after[0].EndUserTime)
	assert.Equal(t, "keep a", after[0].Note)
	assert.Equal(t, []model.TimeSpanTag{{TimeSpanID: 1, Key: "type", StringValue: "work"}}, after[0].Tags)

	// (b) legacy offset derived from start columns; end recomputed.
	assert.Equal(t, 2, after[1].ID)
	assert.Equal(t, 7200, after[1].OffsetUTC)
	assert.Equal(t, mustParseTime(t, "2024-01-01T15:00:00Z"), after[1].StartUserTime)
	assert.Equal(t, model.UserWallClock(mustParseTime(t, "2024-01-01T13:30:00Z"), 7200), *after[1].EndUserTime)
	assert.Equal(t, "legacy", after[1].Note)

	// (c) running timer keeps NULL ends but gets the repaired offset.
	assert.Equal(t, 3, after[2].ID)
	assert.Equal(t, 7200, after[2].OffsetUTC)
	assert.Nil(t, after[2].EndUTC)
	assert.Nil(t, after[2].EndUserTime)
	assert.Equal(t, "running", after[2].Note)

	// (d) invalid derived offset leaves the row untouched.
	assert.Equal(t, after[3], before[3])

	// (e) valid row unchanged.
	assert.Equal(t, after[4], before[4])

	// A second run with the marker present is a no-op.
	require.NoError(t, migrateTimeSpanUserTimes(db))
	assert.Equal(t, after, fetchTimeSpans(t, db))

	// Even without the marker, a second pass finds nothing to change.
	require.NoError(t, db.Exec("DELETE FROM schema_markers").Error)
	require.NoError(t, migrateTimeSpanUserTimes(db))
	assert.Equal(t, after, fetchTimeSpans(t, db))
}

func TestNew_RepairsTimeSpanUserTimesOnStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "traggo.db")
	db, err := New("sqlite3", path)
	require.NoError(t, err)
	seedMigrationUser(t, db)
	require.NoError(t, db.Create(&model.TimeSpan{
		ID:            1,
		UserID:        1,
		ProfileID:     1,
		StartUTC:      mustParseTime(t, "2024-01-01T13:00:00Z"),
		StartUserTime: mustParseTime(t, "2024-01-01T15:00:00Z"),
		EndUTC:        timePtr(mustParseTime(t, "2024-01-01T13:30:00Z")),
		EndUserTime:   timePtr(mustParseTime(t, "2024-01-01T13:30:00Z")),
		OffsetUTC:     7200,
	}).Error)
	require.NoError(t, db.Exec("DELETE FROM schema_markers").Error)
	require.NoError(t, db.Close())

	reopened, err := New("sqlite3", path)
	require.NoError(t, err)
	spans := fetchTimeSpans(t, reopened)
	require.Len(t, spans, 1)
	assert.Equal(t, 7200, spans[0].OffsetUTC)
	assert.Equal(t, model.UserWallClock(mustParseTime(t, "2024-01-01T13:30:00Z"), 7200), *spans[0].EndUserTime)
	require.NoError(t, reopened.Close())

	// Second startup is a no-op.
	reopenedAgain, err := New("sqlite3", path)
	require.NoError(t, err)
	defer reopenedAgain.Close()
	assert.Equal(t, spans, fetchTimeSpans(t, reopenedAgain))
}
