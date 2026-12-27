package quickadd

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

func TestProfileIsolation_QuickAddTagSets(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	user.NewTagDefinition("t")
	work.NewTagDefinition("t")
	user.NewTagDefinition("onlydefault")
	work.NewTagDefinition("onlywork")

	defaultSet := user.QuickAddTagSet("same", model.QuickAddTagSetTag{Key: "t", StringValue: "1"})
	work.QuickAddTagSet("same", model.QuickAddTagSetTag{Key: "t", StringValue: "2"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	ctxDefault := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	ctxWork := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))
	ctxAll := fake.UserInProfile(1, "all")

	sets, err := resolver.QuickAddTagSets(ctxDefault)
	require.NoError(t, err)
	require.Len(t, sets, 1)
	assert.Equal(t, user.Profile.ID, sets[0].ProfileID)

	sets, err = resolver.QuickAddTagSets(ctxWork)
	require.NoError(t, err)
	require.Len(t, sets, 1)
	assert.Equal(t, work.Profile.ID, sets[0].ProfileID)

	sets, err = resolver.QuickAddTagSets(ctxAll)
	require.NoError(t, err)
	require.Len(t, sets, 2)

	// Duplicate names are checked per profile.
	_, err = resolver.CreateQuickAddTagSet(ctxDefault, "same", []*gqlmodel.InputTimeSpanTag{{Key: "t", Value: "x"}})
	require.EqualError(t, err, "quick-add item 'same' already exists")
	created, err := resolver.CreateQuickAddTagSet(ctxDefault, "other", []*gqlmodel.InputTimeSpanTag{{Key: "t", Value: "x"}})
	require.NoError(t, err)
	assert.Equal(t, user.Profile.ID, created.ProfileID)

	// Tag validation uses the active profile.
	_, err = resolver.CreateQuickAddTagSet(ctxDefault, "bad", []*gqlmodel.InputTimeSpanTag{{Key: "onlywork", Value: "x"}})
	require.EqualError(t, err, "tag 'onlywork' does not exist")

	_, err = resolver.CreateQuickAddTagSet(ctxAll, "all", []*gqlmodel.InputTimeSpanTag{{Key: "t", Value: "x"}})
	require.EqualError(t, err, "select a profile; this action is not available in All profiles")

	// Update and remove by id work from another active profile and validate against the set's own profile.
	updated, err := resolver.UpdateQuickAddTagSet(ctxWork, defaultSet.QuickAddTagSet.ID, "renamed", []*gqlmodel.InputTimeSpanTag{{Key: "onlydefault", Value: "y"}})
	require.NoError(t, err)
	assert.Equal(t, "renamed", updated.Name)
	assert.Equal(t, user.Profile.ID, updated.ProfileID)

	_, err = resolver.RemoveQuickAddTagSet(ctxWork, defaultSet.QuickAddTagSet.ID)
	require.NoError(t, err)
	sets, err = resolver.QuickAddTagSets(ctxDefault)
	require.NoError(t, err)
	require.Len(t, sets, 1)
	assert.Equal(t, "other", sets[0].Name)
}
