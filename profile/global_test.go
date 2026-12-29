package profile

import (
	"testing"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoveProfile_CleansOverridesAndDashboardScope(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	require.NoError(t, db.Create(&model.TagDefinition{Key: "global", UserID: 1, Color: "#fff", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.TagProfileOverride{UserID: 1, ProfileID: work.Profile.ID, Key: "global", Color: "#abc"}).Error)
	dashboard := model.Dashboard{UserID: 1, Name: "chosen", GlobalScope: model.DashboardScopeChosen}
	require.NoError(t, db.Create(&dashboard).Error)
	require.NoError(t, db.Create(&model.DashboardProfile{DashboardID: dashboard.ID, ProfileID: work.Profile.ID}).Error)

	r := ResolverForProfile{DB: db.DB}
	_, err := r.RemoveProfile(fake.User(1), work.Profile.ID, false)
	require.NoError(t, err)

	var count int
	require.NoError(t, db.Model(new(model.TagProfileOverride)).Where("profile_id = ?", work.Profile.ID).Count(&count).Error)
	assert.Equal(t, 0, count)
	require.NoError(t, db.Model(new(model.DashboardProfile)).Where("profile_id = ?", work.Profile.ID).Count(&count).Error)
	assert.Equal(t, 0, count)
	var stored model.Dashboard
	require.NoError(t, db.First(&stored, dashboard.ID).Error)
	assert.Nil(t, stored.ProfileID)
	assert.Equal(t, model.DashboardScopeChosen, stored.GlobalScope)
	require.NoError(t, db.Model(new(model.DashboardProfile)).Where("dashboard_id = ?", dashboard.ID).Count(&count).Error)
	assert.Equal(t, 0, count)
}

func TestMoveProfileTimeSpans_SkipsGlobalTagKeys(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	source := user.InProfile("Source")
	target := user.InProfile("Target")
	require.NoError(t, db.Create(&model.TagDefinition{Key: "shared", UserID: 1, Color: "#fff", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "shared", UserID: 1, ProfileID: test.IntPtr(source.Profile.ID), Color: "#111"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "local", UserID: 1, ProfileID: test.IntPtr(source.Profile.ID), Color: "#222"}).Error)
	source.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")

	r := ResolverForProfile{DB: db.DB}
	_, err := r.MoveProfileTimeSpans(fake.User(1), source.Profile.ID, target.Profile.ID)
	require.NoError(t, err)

	var sharedCount int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("user_id = ? AND profile_id = ? AND key = ?", 1, target.Profile.ID, "shared").Count(&sharedCount).Error)
	assert.Equal(t, 0, sharedCount)
	var localCount int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("user_id = ? AND profile_id = ? AND key = ?", 1, target.Profile.ID, "local").Count(&localCount).Error)
	assert.Equal(t, 1, localCount)
}
