package statistics

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func TestStats_onMigratedCrossOffsetData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "traggo.db")
	db, err := database.New("sqlite3", path)
	require.NoError(t, err)

	require.NoError(t, db.Create(&model.User{ID: 1, Name: "a"}).Error)
	require.NoError(t, db.Create(&model.Profile{ID: 1, UserID: 1, Name: "Default"}).Error)
	require.NoError(t, db.Create(&model.TimeSpan{
		ID:            1,
		UserID:        1,
		ProfileID:     1,
		StartUTC:      test.Time("2024-01-01T13:00:00Z"),
		StartUserTime: test.Time("2024-01-01T15:00:00Z"),
		EndUTC:        test.TimeP("2024-01-01T13:30:00Z"),
		EndUserTime:   test.TimeP("2024-01-01T13:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{{Key: "type", StringValue: "work"}},
	}).Error)
	require.NoError(t, db.Exec("DELETE FROM schema_markers WHERE name = ?", "timespan-user-time-v1").Error)
	require.NoError(t, db.Close())

	// Startup runs the repair migration automatically.
	db, err = database.New("sqlite3", path)
	require.NoError(t, err)
	defer db.Close()

	resolver := ResolverForStatistics{DB: db}
	stats, err := resolver.Stats(fake.User(1),
		[]*gqlmodel.Range{rangex("2024-01-01T00:00:00Z", "2024-01-02T00:00:00Z")},
		[]string{"type"}, nil, nil)
	require.NoError(t, err)
	require.Equal(t, []*gqlmodel.RangedStatisticsEntries{
		result("2024-01-01T00:00:00Z", "2024-01-02T00:00:00Z",
			entry("type", "work", 30*time.Minute)),
	}, stats)
}
