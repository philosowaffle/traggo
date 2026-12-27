package timespan

import (
	"strconv"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProfileIsolation_ReadsAndTotals(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	user.NewTagDefinition("tagA")
	work.NewTagDefinition("tagB")

	tsA := user.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsA.Tag("tagA", "a")
	tsB := work.TimeSpan("2024-01-02T10:00:00Z", "2024-01-02T11:00:00Z")
	tsB.Tag("tagB", "b")

	r := ResolverForTimeSpan{DB: db.DB}
	ctxA := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	ctxB := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))
	ctxAll := fake.UserInProfile(1, "all")

	spansA, err := r.TimeSpans(ctxA, nil, nil, nil)
	require.NoError(t, err)
	require.Len(t, spansA.TimeSpans, 1)
	assert.Equal(t, tsA.TimeSpan.ID, spansA.TimeSpans[0].ID)

	spansAll, err := r.TimeSpans(ctxAll, nil, nil, nil)
	require.NoError(t, err)
	require.Len(t, spansAll.TimeSpans, 2)

	ranges := []*gqlmodel.Range{
		{Start: test.ModelTime("2024-01-01T00:00:00Z"), End: test.ModelTime("2024-01-03T00:00:00Z")},
	}
	totalsA, err := r.TimeSpanTotals(ctxA, ranges)
	require.NoError(t, err)
	assert.Equal(t, 3600, totalsA[0].TimeSpendInSeconds)
	totalsB, err := r.TimeSpanTotals(ctxB, ranges)
	require.NoError(t, err)
	assert.Equal(t, 3600, totalsB[0].TimeSpendInSeconds)
	totalsAll, err := r.TimeSpanTotals(ctxAll, ranges)
	require.NoError(t, err)
	assert.Equal(t, 7200, totalsAll[0].TimeSpendInSeconds)

	valuesA, err := r.SuggestTagValue(ctxA, "tagA", "")
	require.NoError(t, err)
	assert.Equal(t, []string{"a"}, valuesA)
	valuesB, err := r.SuggestTagValue(ctxB, "tagB", "")
	require.NoError(t, err)
	assert.Equal(t, []string{"b"}, valuesB)

	// Tags in one profile are not visible in another.
	valuesWrongProfile, err := r.SuggestTagValue(ctxA, "tagB", "")
	require.NoError(t, err)
	assert.Empty(t, valuesWrongProfile)
}

func TestProfileIsolation_TimersAndMutations(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	user.NewTagDefinition("tagA")
	work.NewTagDefinition("tagB")

	timerA := user.RunningTimeSpan("2024-01-03T10:00:00Z")
	work.RunningTimeSpan("2024-01-03T11:00:00Z")

	r := ResolverForTimeSpan{DB: db.DB}
	ctxA := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	ctxB := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))
	ctxAll := fake.UserInProfile(1, "all")

	timers, err := r.Timers(ctxA)
	require.NoError(t, err)
	require.Len(t, timers, 2)
	profileIDs := map[int]bool{}
	for _, timer := range timers {
		profileIDs[timer.ProfileID] = true
	}
	assert.True(t, profileIDs[user.Profile.ID])
	assert.True(t, profileIDs[work.Profile.ID])

	_, err = r.CreateTimeSpan(ctxAll, test.ModelTime("2024-01-04T10:00:00Z"), nil, nil, "")
	require.EqualError(t, err, "select a profile; this action is not available in All profiles")

	// Updating a span in A while B is active works and validates tags against A.
	updated, err := r.UpdateTimeSpan(
		ctxB,
		timerA.TimeSpan.ID,
		test.ModelTime("2024-01-03T10:00:00Z"),
		nil,
		[]*gqlmodel.InputTimeSpanTag{{Key: "tagA", Value: "a"}},
		nil,
		"updated",
	)
	require.NoError(t, err)
	assert.Equal(t, user.Profile.ID, updated.ProfileID)

	// A tag that only exists in B cannot be used on a span in A.
	_, err = r.UpdateTimeSpan(
		ctxA,
		timerA.TimeSpan.ID,
		test.ModelTime("2024-01-03T10:00:00Z"),
		nil,
		[]*gqlmodel.InputTimeSpanTag{{Key: "tagB", Value: "b"}},
		nil,
		"",
	)
	require.EqualError(t, err, "tag 'tagB' does not exist")

	// Stopping a timer from B works for a timer owned by A.
	stopped, err := r.StopTimeSpan(ctxB, timerA.TimeSpan.ID, test.ModelTime("2024-01-03T10:30:00Z"))
	require.NoError(t, err)
	assert.Equal(t, user.Profile.ID, stopped.ProfileID)

	// Copying from B copies into the source span's own profile.
	copied, err := r.CopyTimeSpan(ctxB, timerA.TimeSpan.ID, test.ModelTime("2024-01-05T10:00:00Z"), nil)
	require.NoError(t, err)
	assert.Equal(t, user.Profile.ID, copied.ProfileID)
	var row model.TimeSpan
	require.NoError(t, db.First(&row, copied.ID).Error)
	assert.Equal(t, user.Profile.ID, row.ProfileID)
}

func TestProfileIsolation_ReplaceTags(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	user.NewTagDefinition("shared")
	user.NewTagDefinition("other")
	work.NewTagDefinition("shared")
	work.NewTagDefinition("other")

	tsA := user.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsA.Tag("shared", "old")
	tsB := work.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsB.Tag("shared", "old")

	r := ResolverForTimeSpan{DB: db.DB}
	ctxA := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	_, err := r.ReplaceTimeSpanTags(
		ctxA,
		gqlmodel.InputTimeSpanTag{Key: "shared", Value: "old"},
		gqlmodel.InputTimeSpanTag{Key: "other", Value: "new"},
		gqlmodel.InputReplaceOptions{Override: gqlmodel.OverrideModeDiscard},
	)
	require.NoError(t, err)
	tsA.AssertHasTag("other", "new", true)
	tsA.AssertHasTag("shared", "old", false)
	tsB.AssertHasTag("shared", "old", true)
	tsB.AssertHasTag("other", "new", false)

	_, err = r.ReplaceTimeSpanTags(
		fake.UserInProfile(1, "all"),
		gqlmodel.InputTimeSpanTag{Key: "shared", Value: "old"},
		gqlmodel.InputTimeSpanTag{Key: "other", Value: "new"},
		gqlmodel.InputReplaceOptions{Override: gqlmodel.OverrideModeDiscard},
	)
	require.EqualError(t, err, "select a profile; this action is not available in All profiles")
}
