package dashboard

import (
	"strconv"
	"testing"

	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProfileIsolation_Dashboards(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	defaultDash := user.Dashboard("Default dash")
	workDash := work.Dashboard("Work dash")

	resolver := NewResolverForDashboard(db.DB)
	ctxDefault := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	ctxWork := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))
	ctxAll := fake.UserInProfile(1, "all")

	dashboards, err := resolver.Dashboards(ctxDefault)
	require.NoError(t, err)
	require.Len(t, dashboards, 1)
	assert.Equal(t, defaultDash.Dashboard.ID, dashboards[0].ID)
	assert.Equal(t, test.IntPtr(user.Profile.ID), dashboards[0].ProfileID)

	dashboards, err = resolver.Dashboards(ctxWork)
	require.NoError(t, err)
	require.Len(t, dashboards, 1)
	assert.Equal(t, workDash.Dashboard.ID, dashboards[0].ID)

	dashboards, err = resolver.Dashboards(ctxAll)
	require.NoError(t, err)
	require.Len(t, dashboards, 2)

	_, err = resolver.CreateDashboard(ctxAll, "nope", nil)
	require.EqualError(t, err, "select a profile; this action is not available in All profiles")

	// By-id mutations authorize by user ownership regardless of the active profile.
	updated, err := resolver.UpdateDashboard(ctxWork, defaultDash.Dashboard.ID, "renamed", nil)
	require.NoError(t, err)
	assert.Equal(t, defaultDash.Dashboard.ID, updated.ID)
	assert.Equal(t, test.IntPtr(user.Profile.ID), updated.ProfileID)
}
