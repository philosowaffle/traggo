package statistics

import (
	"strconv"
	"testing"
	gotime "time"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func statsSelection() gqlmodel.InputStatsSelection {
	return gqlmodel.InputStatsSelection{
		Interval: gqlmodel.StatsIntervalSingle,
		Tags:     []string{"type"},
		Range: &gqlmodel.InputRelativeOrStaticRange{
			From: "2024-01-01T00:00:00Z",
			To:   "2024-01-02T00:00:00Z",
		},
	}
}

func TestStats2_DashboardScopeIgnoresHeader(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	defaultSpan := user.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T10:10:00Z")
	defaultSpan.Tag("type", "review")
	workSpan := work.TimeSpan("2024-01-01T11:00:00Z", "2024-01-01T11:10:00Z")
	workSpan.Tag("type", "review")

	allDash := model.Dashboard{UserID: 1, Name: "all", GlobalScope: model.DashboardScopeAll}
	require.NoError(t, db.Create(&allDash).Error)
	chosenDash := model.Dashboard{UserID: 1, Name: "chosen", GlobalScope: model.DashboardScopeChosen}
	require.NoError(t, db.Create(&chosenDash).Error)
	require.NoError(t, db.Create(&model.DashboardProfile{DashboardID: chosenDash.ID, ProfileID: user.Profile.ID}).Error)
	emptyDash := model.Dashboard{UserID: 1, Name: "empty", GlobalScope: model.DashboardScopeChosen}
	require.NoError(t, db.Create(&emptyDash).Error)
	profileDash := model.Dashboard{UserID: 1, ProfileID: test.IntPtr(work.Profile.ID), Name: "work dash"}
	require.NoError(t, db.Create(&profileDash).Error)

	r := ResolverForStatistics{DB: db.DB}
	now := model.Time(gotime.Date(2024, 1, 2, 0, 0, 0, 0, gotime.UTC))
	ctxDefault := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	ctxWork := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))

	allStats, err := r.Stats2(ctxDefault, now, statsSelection(), &allDash.ID)
	require.NoError(t, err)
	require.Len(t, allStats, 1)
	require.Len(t, allStats[0].Entries, 1)
	assert.Equal(t, float64(1200), allStats[0].Entries[0].TimeSpendInSeconds)

	chosenStats, err := r.Stats2(ctxWork, now, statsSelection(), &chosenDash.ID)
	require.NoError(t, err)
	require.Len(t, chosenStats, 1)
	require.Len(t, chosenStats[0].Entries, 1)
	assert.Equal(t, float64(600), chosenStats[0].Entries[0].TimeSpendInSeconds)

	profileStats, err := r.Stats2(ctxDefault, now, statsSelection(), &profileDash.ID)
	require.NoError(t, err)
	require.Len(t, profileStats, 1)
	require.Len(t, profileStats[0].Entries, 1)
	assert.Equal(t, float64(600), profileStats[0].Entries[0].TimeSpendInSeconds)

	emptyStats, err := r.Stats2(ctxDefault, now, statsSelection(), &emptyDash.ID)
	require.NoError(t, err)
	require.Len(t, emptyStats, 1)
	assert.Empty(t, emptyStats[0].Entries)

	other := db.User(2)
	_, err = r.Stats2(fake.User(2), now, statsSelection(), &allDash.ID)
	require.EqualError(t, err, "dashboard does not exist")
	_ = other
}
