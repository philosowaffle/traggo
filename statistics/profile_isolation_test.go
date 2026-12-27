package statistics

import (
	"strconv"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProfileIsolation_Stats(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	user.NewTagDefinition("type")
	work.NewTagDefinition("type")

	defaultSpan := user.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T10:10:00Z")
	defaultSpan.Tag("type", "review")
	workSpan := work.TimeSpan("2024-01-01T11:00:00Z", "2024-01-01T11:10:00Z")
	workSpan.Tag("type", "review")

	r := ResolverForStatistics{DB: db.DB}
	ranges := []*gqlmodel.Range{rangex("2024-01-01T09:00:00Z", "2024-01-01T12:00:00Z")}

	defaultStats, err := r.Stats(fake.UserInProfile(1, strconv.Itoa(user.Profile.ID)), ranges, []string{"type"}, nil, nil)
	require.NoError(t, err)
	require.Len(t, defaultStats, 1)
	require.Len(t, defaultStats[0].Entries, 1)
	assert.Equal(t, float64(600), defaultStats[0].Entries[0].TimeSpendInSeconds)

	workStats, err := r.Stats(fake.UserInProfile(1, strconv.Itoa(work.Profile.ID)), ranges, []string{"type"}, nil, nil)
	require.NoError(t, err)
	require.Len(t, workStats, 1)
	require.Len(t, workStats[0].Entries, 1)
	assert.Equal(t, float64(600), workStats[0].Entries[0].TimeSpendInSeconds)

	allStats, err := r.Stats(fake.UserInProfile(1, "all"), ranges, []string{"type"}, nil, nil)
	require.NoError(t, err)
	require.Len(t, allStats, 1)
	require.Len(t, allStats[0].Entries, 1)
	assert.Equal(t, float64(1200), allStats[0].Entries[0].TimeSpendInSeconds)
}
