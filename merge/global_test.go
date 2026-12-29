package merge

import (
	"testing"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMerge_GlobalTagMovedAndOverridesRemapped(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	second := source.InProfile("Second")
	require.NoError(t, db.Create(&model.TagDefinition{Key: "shared", UserID: source.User.ID, Color: "#111", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.TagProfileOverride{UserID: source.User.ID, ProfileID: source.Profile.ID, Key: "shared", Color: "#aaa"}).Error)
	require.NoError(t, db.Create(&model.TagProfileOverride{UserID: source.User.ID, ProfileID: second.Profile.ID, Key: "shared", Color: "#bbb"}).Error)

	result, err := run(t, db.DB, source.User.ID, target.User.ID, []Mapping{
		{SourceProfileID: source.Profile.ID, TargetProfileID: intPtr(target.Profile.ID)},
		{SourceProfileID: second.Profile.ID, TargetProfileID: intPtr(target.Profile.ID)},
	}, false)
	require.NoError(t, err)
	assert.Equal(t, 1, result.GlobalTags)
	assert.Equal(t, 1, result.Tags)

	var moved model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id IS NULL AND key = ?", target.User.ID, "shared").Find(&moved).Error)
	assert.Equal(t, "#111", moved.Color)

	var overrides []model.TagProfileOverride
	require.NoError(t, db.Where("user_id = ? AND key = ?", target.User.ID, "shared").Find(&overrides).Error)
	require.Len(t, overrides, 1)
	assert.Equal(t, target.Profile.ID, overrides[0].ProfileID)
	assert.Equal(t, "#aaa", overrides[0].Color, "lowest source profile id wins")
}

func TestMerge_GlobalTagConflictWithTargetGlobal(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: target.User.ID, Color: "#222", Description: "target", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: source.User.ID, Color: "#111", Description: "source", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "other", UserID: source.User.ID, Color: "#333", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.TagProfileOverride{UserID: source.User.ID, ProfileID: source.Profile.ID, Key: "project", Color: "#aaa"}).Error)

	result, err := run(t, db.DB, source.User.ID, target.User.ID, nil, false)
	require.NoError(t, err)
	assert.Equal(t, []string{"project"}, result.ConflictingGlobalTagKeys)
	assert.Equal(t, 1, result.GlobalTags)
	assert.Equal(t, 1, result.Tags)

	var project model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id IS NULL AND key = ?", target.User.ID, "project").Find(&project).Error)
	assert.Equal(t, "#222", project.Color)
	assert.Equal(t, "target", project.Description)
	var count int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("user_id = ? AND key = ?", source.User.ID, "project").Count(&count).Error)
	assert.Equal(t, 0, count)
	require.NoError(t, db.Model(new(model.TagProfileOverride)).Where("user_id = ?", source.User.ID).Count(&count).Error)
	assert.Equal(t, 0, count)
}

func TestMerge_GlobalTagConflictWithTargetProfileTagCreatesCopies(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	work := target.InProfile("Work")
	source := db.User(2)
	second := source.InProfile("Second")
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: target.User.ID, ProfileID: test.IntPtr(target.Profile.ID), Color: "#222", Description: "target"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: source.User.ID, Color: "#111", Description: "source", CreateGlobal: true}).Error)

	result, err := run(t, db.DB, source.User.ID, target.User.ID, []Mapping{
		{SourceProfileID: source.Profile.ID, TargetProfileID: intPtr(target.Profile.ID)},
		{SourceProfileID: second.Profile.ID, TargetProfileID: intPtr(work.Profile.ID)},
	}, false)
	require.NoError(t, err)
	assert.Equal(t, []string{"project"}, result.ConflictingGlobalTagKeys)
	assert.Equal(t, 0, result.GlobalTags)

	var copied model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id = ? AND key = ?", target.User.ID, work.Profile.ID, "project").Find(&copied).Error)
	assert.Equal(t, "#111", copied.Color)
	assert.Equal(t, "source", copied.Description)

	var existing model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id = ? AND key = ?", target.User.ID, target.Profile.ID, "project").Find(&existing).Error)
	assert.Equal(t, "#222", existing.Color)
}

func TestMerge_SourceProfileTagMatchingTargetGlobalDropped(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: target.User.ID, Color: "#222", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: source.User.ID, ProfileID: test.IntPtr(source.Profile.ID), Color: "#111"}).Error)

	result, err := run(t, db.DB, source.User.ID, target.User.ID, nil, false)
	require.NoError(t, err)
	require.Len(t, result.Profiles, 1)
	assert.Equal(t, []string{"project"}, result.Profiles[0].ConflictingTagKeys)
	assert.Equal(t, 0, result.Tags)
	var count int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("user_id = ? AND profile_id IS NOT NULL AND key = ?", target.User.ID, "project").Count(&count).Error)
	assert.Equal(t, 0, count)
}

func TestMerge_GlobalDashboardRenamedAndChosenScopeRemapped(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	second := source.InProfile("Second")
	target.Dashboard("Overview")
	globalDash := model.Dashboard{UserID: source.User.ID, Name: "Overview", GlobalScope: model.DashboardScopeChosen}
	require.NoError(t, db.Create(&globalDash).Error)
	require.NoError(t, db.Create(&model.DashboardProfile{DashboardID: globalDash.ID, ProfileID: source.Profile.ID}).Error)
	require.NoError(t, db.Create(&model.DashboardProfile{DashboardID: globalDash.ID, ProfileID: second.Profile.ID}).Error)

	result, err := run(t, db.DB, source.User.ID, target.User.ID, []Mapping{
		{SourceProfileID: source.Profile.ID, TargetProfileID: intPtr(target.Profile.ID)},
		{SourceProfileID: second.Profile.ID, NewProfileName: stringPtr("Moved")},
	}, false)
	require.NoError(t, err)
	assert.Equal(t, 1, result.GlobalDashboards)
	assert.Equal(t, 1, result.Dashboards)
	require.Len(t, result.RenamedGlobalDashboards, 1)
	assert.Equal(t, "Overview", result.RenamedGlobalDashboards[0].From)
	assert.Equal(t, "Overview (2)", result.RenamedGlobalDashboards[0].To)

	var moved model.Dashboard
	require.NoError(t, db.First(&moved, globalDash.ID).Error)
	assert.Equal(t, target.User.ID, moved.UserID)
	assert.Equal(t, "Overview (2)", moved.Name)
	assert.Nil(t, moved.ProfileID)
	assert.Equal(t, model.DashboardScopeChosen, moved.GlobalScope)

	var movedProfile model.Profile
	require.NoError(t, db.Where("user_id = ? AND name = ?", target.User.ID, "Moved").First(&movedProfile).Error)
	var scopeRows []model.DashboardProfile
	require.NoError(t, db.Where("dashboard_id = ?", globalDash.ID).Find(&scopeRows).Error)
	require.Len(t, scopeRows, 2)
	ids := []int{scopeRows[0].ProfileID, scopeRows[1].ProfileID}
	assert.ElementsMatch(t, []int{target.Profile.ID, movedProfile.ID}, ids)
}

func TestMerge_GlobalDryRunReportsAndCommitsNothing(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "g", UserID: source.User.ID, Color: "#111", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.Dashboard{UserID: source.User.ID, Name: "GD", GlobalScope: model.DashboardScopeAll}).Error)

	result, err := run(t, db.DB, source.User.ID, target.User.ID, nil, true)
	require.NoError(t, err)
	assert.Equal(t, 1, result.GlobalTags)
	assert.Equal(t, 1, result.GlobalDashboards)
	assert.Equal(t, 1, result.Tags)
	assert.Equal(t, 1, result.Dashboards)

	var count int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("user_id = ? AND profile_id IS NULL", target.User.ID).Count(&count).Error)
	assert.Equal(t, 0, count)
	require.NoError(t, db.Model(new(model.Dashboard)).Where("user_id = ?", target.User.ID).Count(&count).Error)
	assert.Equal(t, 0, count)
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("user_id = ? AND profile_id IS NULL", source.User.ID).Count(&count).Error)
	assert.Equal(t, 1, count)
}
