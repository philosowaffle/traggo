package dashboard

import (
	"strconv"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGlobalDashboard_ListedInEveryProfile(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	resolver := NewResolverForDashboard(db.DB)
	ctxAll := fake.UserInProfile(1, "all")

	global, err := resolver.CreateDashboard(ctxAll, "everywhere", &gqlmodel.InputDashboardScope{
		Scope: gqlmodel.DashboardScopeAllProfiles,
	})
	require.NoError(t, err)
	assert.Nil(t, global.ProfileID)
	assert.Equal(t, gqlmodel.DashboardScopeAllProfiles, global.Scope)
	assert.Equal(t, []int{}, global.ScopeProfileIds)

	for _, header := range []string{strconv.Itoa(user.Profile.ID), strconv.Itoa(work.Profile.ID), "all"} {
		ctx := fake.UserInProfile(1, header)
		dashboards, err := resolver.Dashboards(ctx)
		require.NoError(t, err)
		require.Len(t, dashboards, 1)
		assert.Equal(t, global.ID, dashboards[0].ID)
	}

	_, err = resolver.CreateDashboard(ctxAll, "nope", nil)
	require.EqualError(t, err, "select a profile; this action is not available in All profiles")
}

func TestGlobalDashboard_ScopeConversion(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	other := db.User(2)
	resolver := NewResolverForDashboard(db.DB)
	ctxDefault := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	ctxAll := fake.UserInProfile(1, "all")

	created, err := resolver.CreateDashboard(ctxDefault, "dash", nil)
	require.NoError(t, err)
	assert.Equal(t, gqlmodel.DashboardScopeProfile, created.Scope)
	assert.Equal(t, test.IntPtr(user.Profile.ID), created.ProfileID)

	// profile -> all
	updated, err := resolver.UpdateDashboard(ctxDefault, created.ID, "dash", &gqlmodel.InputDashboardScope{
		Scope: gqlmodel.DashboardScopeAllProfiles,
	})
	require.NoError(t, err)
	assert.Nil(t, updated.ProfileID)
	assert.Equal(t, gqlmodel.DashboardScopeAllProfiles, updated.Scope)
	assert.Equal(t, []int{}, updated.ScopeProfileIds)

	// all -> chosen (deduplicated)
	updated, err = resolver.UpdateDashboard(ctxDefault, created.ID, "dash", &gqlmodel.InputDashboardScope{
		Scope:      gqlmodel.DashboardScopeChosenProfiles,
		ProfileIds: []int{work.Profile.ID, user.Profile.ID, work.Profile.ID},
	})
	require.NoError(t, err)
	assert.Nil(t, updated.ProfileID)
	assert.Equal(t, gqlmodel.DashboardScopeChosenProfiles, updated.Scope)
	assert.ElementsMatch(t, []int{user.Profile.ID, work.Profile.ID}, updated.ScopeProfileIds)

	// Converting to a profile without an active single profile asks which one.
	_, err = resolver.UpdateDashboard(ctxAll, created.ID, "dash", &gqlmodel.InputDashboardScope{
		Scope: gqlmodel.DashboardScopeProfile,
	})
	require.EqualError(t, err, "choose which profile this dashboard belongs to")

	// chosen -> profile
	updated, err = resolver.UpdateDashboard(ctxAll, created.ID, "dash", &gqlmodel.InputDashboardScope{
		Scope:     gqlmodel.DashboardScopeProfile,
		ProfileID: test.IntPtr(work.Profile.ID),
	})
	require.NoError(t, err)
	assert.Equal(t, test.IntPtr(work.Profile.ID), updated.ProfileID)
	assert.Equal(t, gqlmodel.DashboardScopeProfile, updated.Scope)
	assert.Equal(t, []int{}, updated.ScopeProfileIds)

	// Invalid inputs.
	_, err = resolver.UpdateDashboard(ctxDefault, created.ID, "dash", &gqlmodel.InputDashboardScope{
		Scope: gqlmodel.DashboardScopeChosenProfiles,
	})
	require.EqualError(t, err, "choose at least one profile")
	_, err = resolver.UpdateDashboard(ctxDefault, created.ID, "dash", &gqlmodel.InputDashboardScope{
		Scope:      gqlmodel.DashboardScopeChosenProfiles,
		ProfileIds: []int{other.Profile.ID},
	})
	require.EqualError(t, err, "profile with id "+strconv.Itoa(other.Profile.ID)+" does not exist")
}
