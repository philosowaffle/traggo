package merge

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func run(t *testing.T, db *gorm.DB, sourceID, targetID int, mappings []Mapping, dryRun bool) (Result, error) {
	t.Helper()
	tx := db.Begin()
	require.NoError(t, tx.Error)
	result, err := Accounts(tx, sourceID, targetID, mappings)
	if err != nil {
		tx.Rollback()
		return Result{}, err
	}
	if dryRun {
		require.NoError(t, tx.Rollback().Error)
	} else {
		require.NoError(t, tx.Commit().Error)
	}
	return result, nil
}

func intPtr(v int) *int          { return &v }
func stringPtr(v string) *string { return &v }

func TestMerge_IntoNewProfile_MovesEverything(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)

	sourceTag := model.TagDefinition{
		Key: "project", UserID: source.User.ID, ProfileID: test.IntPtr(source.Profile.ID),
		Color: "#111", Description: "what it was for",
	}
	require.NoError(t, db.Create(&sourceTag).Error)

	ended := source.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	ended.Tag("project", "traggo")
	running := source.RunningTimeSpan("2024-01-01T12:00:00Z")
	running.Tag("project", "traggo")

	dashboard := source.Dashboard("Overview")
	dashboard.Range("This week")
	// The helper does not return the saved range, so load it and attach an entry to it.
	var dashRange model.DashboardRange
	require.NoError(t, db.Where("dashboard_id = ?", dashboard.Dashboard.ID).First(&dashRange).Error)
	entry := model.DashboardEntry{
		DashboardID: dashboard.Dashboard.ID,
		Title:       "By project",
		Type:        model.TypePieChart,
		Interval:    model.IntervalDaily,
		Keys:        "project",
		RangeID:     dashRange.ID,
	}
	require.NoError(t, db.Create(&entry).Error)
	filter := model.DashboardTagFilter{
		DashboardEntryID: entry.ID, Key: "project", StringValue: "traggo", Include: true,
	}
	require.NoError(t, db.Create(&filter).Error)

	source.QuickAddTagSet("Morning", model.QuickAddTagSetTag{Key: "project", StringValue: "traggo"})
	source.NewDevice(1, "source-token", "source laptop")
	require.NoError(t, db.Create(&model.UserSetting{UserID: source.User.ID, Theme: model.ThemeGruvboxDark}).Error)

	result, err := run(t, db.DB, source.User.ID, target.User.ID, nil, false)
	require.NoError(t, err)

	assert.Equal(t, source.User.Name, result.SourceUsername)
	assert.Equal(t, target.User.Name, result.TargetUsername)
	assert.Equal(t, 2, result.TimeSpans)
	assert.Equal(t, 1, result.Tags)
	assert.Equal(t, 1, result.Dashboards)
	assert.Equal(t, 1, result.QuickAddTagSets)
	assert.Equal(t, 1, result.DevicesRevoked)
	require.Len(t, result.Profiles, 1)
	pr := result.Profiles[0]
	assert.Equal(t, source.Profile.ID, pr.SourceProfileID)
	assert.Equal(t, source.Profile.Name, pr.SourceProfileName)
	assert.True(t, pr.NewProfile)
	assert.Equal(t, source.User.Name, pr.TargetProfileName)
	require.NotNil(t, pr.TargetProfileID)
	assert.Equal(t, 2, pr.TimeSpans)
	assert.Equal(t, 1, pr.Tags)
	assert.Equal(t, 1, pr.Dashboards)
	assert.Equal(t, 1, pr.QuickAddTagSets)
	assert.Empty(t, pr.ConflictingTagKeys)
	assert.Empty(t, pr.RenamedDashboards)
	assert.Empty(t, pr.RenamedQuickAddTagSets)

	// Target now has a new profile holding everything from the source.
	var newProfile model.Profile
	require.NoError(t, db.Where("user_id = ? AND name = ?", target.User.ID, source.User.Name).First(&newProfile).Error)
	assert.Equal(t, newProfile.ID, *pr.TargetProfileID)

	var spans []model.TimeSpan
	require.NoError(t, db.Where("user_id = ? AND profile_id = ?", target.User.ID, newProfile.ID).Order("id asc").Find(&spans).Error)
	require.Len(t, spans, 2)
	assert.NotNil(t, spans[0].EndUTC)
	assert.Nil(t, spans[1].EndUTC, "running timer stays a running timer")

	var spanTag model.TimeSpanTag
	require.NoError(t, db.Where("time_span_id = ?", spans[0].ID).First(&spanTag).Error)
	assert.Equal(t, "project", spanTag.Key)
	assert.Equal(t, "traggo", spanTag.StringValue)

	var movedTag model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id = ?", target.User.ID, newProfile.ID).Where("key = ?", "project").First(&movedTag).Error)
	assert.Equal(t, "#111", movedTag.Color)
	assert.Equal(t, "what it was for", movedTag.Description)

	var movedDashboard model.Dashboard
	require.NoError(t, db.First(&movedDashboard, dashboard.Dashboard.ID).Error)
	assert.Equal(t, target.User.ID, movedDashboard.UserID)
	assert.Equal(t, test.IntPtr(newProfile.ID), movedDashboard.ProfileID)
	var reloadedEntry model.DashboardEntry
	require.NoError(t, db.First(&reloadedEntry, entry.ID).Error)
	assert.Equal(t, dashRange.ID, reloadedEntry.RangeID)
	var reloadedRange model.DashboardRange
	require.NoError(t, db.First(&reloadedRange, dashRange.ID).Error)
	assert.Equal(t, dashboard.Dashboard.ID, reloadedRange.DashboardID)
	var reloadedFilter model.DashboardTagFilter
	require.NoError(t, db.Where("dashboard_entry_id = ?", entry.ID).First(&reloadedFilter).Error)
	assert.Equal(t, "project", reloadedFilter.Key)

	var movedSet model.QuickAddTagSet
	require.NoError(t, db.Where("user_id = ? AND profile_id = ?", target.User.ID, newProfile.ID).First(&movedSet).Error)
	assert.Equal(t, "Morning", movedSet.Name)
	var setTag model.QuickAddTagSetTag
	require.NoError(t, db.Where("quick_add_tag_set_id = ?", movedSet.ID).First(&setTag).Error)
	assert.Equal(t, "project", setTag.Key)

	// The source account, its profiles, devices and settings are gone.
	var count int
	db.Model(new(model.User)).Where("id = ?", source.User.ID).Count(&count)
	assert.Equal(t, 0, count)
	db.Model(new(model.Profile)).Where("user_id = ?", source.User.ID).Count(&count)
	assert.Equal(t, 0, count)
	db.Model(new(model.Device)).Where("user_id = ?", source.User.ID).Count(&count)
	assert.Equal(t, 0, count)
	db.Model(new(model.TimeSpan)).Where("user_id = ?", source.User.ID).Count(&count)
	assert.Equal(t, 0, count)
	var settings int
	require.NoError(t, db.Model(new(model.UserSetting)).Where("user_id = ?", source.User.ID).Count(&settings).Error)
	assert.Equal(t, 0, settings)
}

func TestMerge_IntoExistingProfile_TagConflictDestinationWins(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	work := target.InProfile("Work")
	source := db.User(2)

	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: target.User.ID, ProfileID: test.IntPtr(work.Profile.ID), Color: "#222", Description: "destination"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: source.User.ID, ProfileID: test.IntPtr(source.Profile.ID), Color: "#111", Description: "source"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "onlysrc", UserID: source.User.ID, ProfileID: test.IntPtr(source.Profile.ID), Color: "#333", Description: "source only"}).Error)
	span := source.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	span.Tag("project", "traggo")

	result, err := run(t, db.DB, source.User.ID, target.User.ID, []Mapping{{
		SourceProfileID: source.Profile.ID,
		TargetProfileID: intPtr(work.Profile.ID),
	}}, false)
	require.NoError(t, err)

	require.Len(t, result.Profiles, 1)
	pr := result.Profiles[0]
	assert.False(t, pr.NewProfile)
	assert.Equal(t, "Work", pr.TargetProfileName)
	require.NotNil(t, pr.TargetProfileID)
	assert.Equal(t, work.Profile.ID, *pr.TargetProfileID)
	assert.Equal(t, []string{"project"}, pr.ConflictingTagKeys)
	assert.Equal(t, 1, pr.Tags, "only the moved tag definition is counted")
	assert.Equal(t, 1, result.Tags)
	assert.Equal(t, 1, result.TimeSpans)

	var project model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id = ?", target.User.ID, work.Profile.ID).Where("key = ?", "project").Find(&project).Error)
	assert.Equal(t, "#222", project.Color)
	assert.Equal(t, "destination", project.Description)

	var onlysrc model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id = ?", target.User.ID, work.Profile.ID).Where("key = ?", "onlysrc").First(&onlysrc).Error)
	assert.Equal(t, "#333", onlysrc.Color)
	assert.Equal(t, "source only", onlysrc.Description)

	var tagDefinitions int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("profile_id = ?", work.Profile.ID).Count(&tagDefinitions).Error)
	assert.Equal(t, 2, tagDefinitions)

	var movedSpan model.TimeSpan
	require.NoError(t, db.First(&movedSpan, span.TimeSpan.ID).Error)
	assert.Equal(t, target.User.ID, movedSpan.UserID)
	assert.Equal(t, work.Profile.ID, movedSpan.ProfileID)
	var tag model.TimeSpanTag
	require.NoError(t, db.Where("time_span_id = ?", movedSpan.ID).First(&tag).Error)
	assert.Equal(t, "project", tag.Key)
	assert.Equal(t, "traggo", tag.StringValue)
}

func TestMerge_NameCollisions_Suffixed(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1) // name "test1", default profile "Default"
	source := db.User(2) // name "test2"
	longName := strings.Repeat("a", 50)
	longSuffixed := strings.Repeat("a", 46) + " (2)"

	// Dashboard and quick-add set names collide inside the existing destination profile.
	target.Dashboard("Overview")
	target.Dashboard(longName)
	target.QuickAddTagSet("Morning", model.QuickAddTagSetTag{Key: "k", StringValue: "v"})
	target.QuickAddTagSet(longName, model.QuickAddTagSetTag{Key: "k", StringValue: "v"})

	source.Dashboard("Overview")
	source.Dashboard("overview")
	source.Dashboard(longName)
	source.QuickAddTagSet("morning", model.QuickAddTagSetTag{Key: "k", StringValue: "v"})
	source.QuickAddTagSet(longName, model.QuickAddTagSetTag{Key: "k", StringValue: "v"})

	result, err := run(t, db.DB, source.User.ID, target.User.ID, []Mapping{{
		SourceProfileID: source.Profile.ID,
		TargetProfileID: intPtr(target.Profile.ID),
	}}, false)
	require.NoError(t, err)
	require.Len(t, result.Profiles, 1)
	pr := result.Profiles[0]
	assert.Equal(t, "Default", pr.TargetProfileName)
	assert.False(t, pr.NewProfile)
	assert.Equal(t, []Rename{
		{From: "Overview", To: "Overview (2)"},
		{From: "overview", To: "overview (3)"},
		{From: longName, To: longSuffixed},
	}, pr.RenamedDashboards)
	assert.Equal(t, []Rename{
		{From: "morning", To: "morning (2)"},
		{From: longName, To: longSuffixed},
	}, pr.RenamedQuickAddTagSets)
	assert.Equal(t, 3, pr.Dashboards)
	assert.Equal(t, 2, pr.QuickAddTagSets)

	var names []string
	require.NoError(t, db.Model(new(model.Dashboard)).Where("profile_id = ?", target.Profile.ID).Order("id asc").Pluck("name", &names).Error)
	assert.Equal(t, []string{"Overview", longName, "Overview (2)", "overview (3)", longSuffixed}, names)
	assert.LessOrEqual(t, len([]rune(names[4])), 50)

	names = nil
	require.NoError(t, db.Model(new(model.QuickAddTagSet)).Where("profile_id = ?", target.Profile.ID).Order("id asc").Pluck("name", &names).Error)
	assert.Equal(t, []string{"Morning", longName, "morning (2)", longSuffixed}, names)

	// A new profile named after the source account collides with an existing target profile.
	target.InProfile("test4")
	other := db.User(4) // name "test4"
	otherResult, err := run(t, db.DB, other.User.ID, target.User.ID, nil, false)
	require.NoError(t, err)
	require.Len(t, otherResult.Profiles, 1)
	assert.Equal(t, "test4 (2)", otherResult.Profiles[0].TargetProfileName)
	var destProfile model.Profile
	require.NoError(t, db.Where("user_id = ? AND name = ?", target.User.ID, "test4 (2)").First(&destProfile).Error)
}

func TestMerge_TwoSourceProfilesSameDestination(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	second := source.InProfile("Second")

	require.NoError(t, db.Create(&model.TagDefinition{Key: "shared", UserID: source.User.ID, ProfileID: test.IntPtr(source.Profile.ID), Color: "#111"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "shared", UserID: source.User.ID, ProfileID: test.IntPtr(second.Profile.ID), Color: "#222"}).Error)
	source.Dashboard("Dash")
	second.Dashboard("dash")
	source.QuickAddTagSet("Set", model.QuickAddTagSetTag{Key: "shared", StringValue: "v"})
	second.QuickAddTagSet("set", model.QuickAddTagSetTag{Key: "shared", StringValue: "v"})

	result, err := run(t, db.DB, source.User.ID, target.User.ID, []Mapping{
		{SourceProfileID: source.Profile.ID, TargetProfileID: intPtr(target.Profile.ID)},
		{SourceProfileID: second.Profile.ID, TargetProfileID: intPtr(target.Profile.ID)},
	}, false)
	require.NoError(t, err)

	require.Len(t, result.Profiles, 2)
	first := result.Profiles[0]
	assert.Equal(t, source.Profile.ID, first.SourceProfileID)
	assert.Equal(t, 1, first.Tags)
	assert.Empty(t, first.ConflictingTagKeys)
	assert.Empty(t, first.RenamedDashboards)
	assert.Empty(t, first.RenamedQuickAddTagSets)

	other := result.Profiles[1]
	assert.Equal(t, second.Profile.ID, other.SourceProfileID)
	assert.Equal(t, 0, other.Tags)
	assert.Equal(t, []string{"shared"}, other.ConflictingTagKeys)
	assert.Equal(t, []Rename{{From: "dash", To: "dash (2)"}}, other.RenamedDashboards)
	assert.Equal(t, []Rename{{From: "set", To: "set (2)"}}, other.RenamedQuickAddTagSets)

	assert.Equal(t, 1, result.Tags)
	assert.Equal(t, 2, result.Dashboards)
	assert.Equal(t, 2, result.QuickAddTagSets)

	var tags []model.TagDefinition
	require.NoError(t, db.Where("profile_id = ?", target.Profile.ID).Find(&tags).Error)
	require.Len(t, tags, 1)
	assert.Equal(t, "#111", tags[0].Color, "the first moved definition wins over the second source profile")
}

func TestMerge_DefaultPlan(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2) // username "test2"
	require.NoError(t, db.Model(new(model.User)).Where("id = ?", source.User.ID).Update("name", "alice").Error)
	work := source.InProfile("Work")
	side := source.InProfile("Side")

	source.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	work.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	side.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	work.TimeSpan("2024-01-01T11:00:00Z", "2024-01-01T12:00:00Z")

	result, err := run(t, db.DB, source.User.ID, target.User.ID, nil, false)
	require.NoError(t, err)
	assert.Equal(t, "alice", result.SourceUsername)
	require.Len(t, result.Profiles, 3)
	bySource := map[int]ProfileResult{}
	for _, p := range result.Profiles {
		bySource[p.SourceProfileID] = p
	}
	assert.Equal(t, "alice", bySource[source.Profile.ID].TargetProfileName)
	assert.Equal(t, "alice - Work", bySource[work.Profile.ID].TargetProfileName)
	assert.Equal(t, "alice - Side", bySource[side.Profile.ID].TargetProfileName)
	for _, p := range result.Profiles {
		assert.True(t, p.NewProfile)
		require.NotNil(t, p.TargetProfileID)
		var got model.Profile
		require.NoError(t, db.First(&got, *p.TargetProfileID).Error)
		assert.Equal(t, target.User.ID, got.UserID)
		assert.Equal(t, p.TargetProfileName, got.Name)
		var spans int
		db.Model(new(model.TimeSpan)).Where("user_id = ? AND profile_id = ?", target.User.ID, got.ID).Count(&spans)
		assert.Equal(t, p.TimeSpans, spans)
	}
	assert.Equal(t, 1, bySource[source.Profile.ID].TimeSpans)
	assert.Equal(t, 2, bySource[work.Profile.ID].TimeSpans)
	assert.Equal(t, 1, bySource[side.Profile.ID].TimeSpans)

	// A mapping may override the default name or destination.
	second := db.User(3)
	other := db.User(4)
	r, err := run(t, db.DB, second.User.ID, other.User.ID, []Mapping{{
		SourceProfileID: second.Profile.ID,
		NewProfileName:  stringPtr("Imported"),
	}}, false)
	require.NoError(t, err)
	require.Len(t, r.Profiles, 1)
	assert.Equal(t, "Imported", r.Profiles[0].TargetProfileName)
}

func TestMerge_Atomic_RollsBackOnError(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: source.User.ID, ProfileID: test.IntPtr(source.Profile.ID), Color: "#111"}).Error)
	source.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	source.NewDevice(1, "source-token", "laptop")
	require.NoError(t, db.Create(&model.UserSetting{UserID: source.User.ID}).Error)

	updates := 0
	db.Callback().Update().After("gorm:update").Register("test:fail_second_update", func(scope *gorm.Scope) {
		if scope.HasError() {
			return
		}
		updates++
		if updates == 2 {
			scope.Err(errors.New("forced failure"))
		}
	})

	_, err := run(t, db.DB, source.User.ID, target.User.ID, nil, false)
	require.EqualError(t, err, "forced failure")
	require.GreaterOrEqual(t, updates, 2, "the failure happened after at least one move")

	var userCount, profileCount, tagCount, spanCount, deviceCount, settingCount int
	db.Model(new(model.User)).Where("id = ?", source.User.ID).Count(&userCount)
	db.Model(new(model.Profile)).Where("user_id = ?", source.User.ID).Count(&profileCount)
	db.Model(new(model.TagDefinition)).Where("user_id = ?", source.User.ID).Count(&tagCount)
	db.Model(new(model.TimeSpan)).Where("user_id = ?", source.User.ID).Count(&spanCount)
	db.Model(new(model.Device)).Where("user_id = ?", source.User.ID).Count(&deviceCount)
	require.NoError(t, db.Model(new(model.UserSetting)).Where("user_id = ?", source.User.ID).Count(&settingCount).Error)
	assert.Equal(t, 1, userCount)
	assert.Equal(t, 1, profileCount)
	assert.Equal(t, 1, tagCount)
	assert.Equal(t, 1, spanCount)
	assert.Equal(t, 1, deviceCount)
	assert.Equal(t, 1, settingCount)

	// The target has no profile created by the rolled-back merge.
	var targetProfiles int
	db.Model(new(model.Profile)).Where("user_id = ?", target.User.ID).Count(&targetProfiles)
	assert.Equal(t, 1, targetProfiles)
}

func TestMerge_DryRun_NoChanges(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	work := target.InProfile("Work")
	source := db.User(2)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: target.User.ID, ProfileID: test.IntPtr(work.Profile.ID), Color: "#222"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: source.User.ID, ProfileID: test.IntPtr(source.Profile.ID), Color: "#111"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "other", UserID: source.User.ID, ProfileID: test.IntPtr(source.Profile.ID), Color: "#333"}).Error)
	source.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	source.Dashboard("Overview")
	work.Dashboard("Overview")
	source.QuickAddTagSet("Set", model.QuickAddTagSetTag{Key: "other", StringValue: "v"})
	work.QuickAddTagSet("Set", model.QuickAddTagSetTag{Key: "project", StringValue: "v"})
	source.NewDevice(1, "source-token", "laptop")

	mappings := []Mapping{{SourceProfileID: source.Profile.ID, TargetProfileID: intPtr(work.Profile.ID)}}

	preview, err := run(t, db.DB, source.User.ID, target.User.ID, mappings, true)
	require.NoError(t, err)
	assert.Equal(t, 1, preview.TimeSpans)
	assert.Equal(t, 1, preview.Tags)
	assert.Equal(t, 1, preview.Dashboards)
	assert.Equal(t, 1, preview.QuickAddTagSets)
	assert.Equal(t, 1, preview.DevicesRevoked)
	require.Len(t, preview.Profiles, 1)
	assert.Equal(t, []string{"project"}, preview.Profiles[0].ConflictingTagKeys)
	assert.Equal(t, []Rename{{From: "Overview", To: "Overview (2)"}}, preview.Profiles[0].RenamedDashboards)
	assert.Equal(t, []Rename{{From: "Set", To: "Set (2)"}}, preview.Profiles[0].RenamedQuickAddTagSets)
	require.Len(t, preview.TargetProfiles, 2)
	assert.Equal(t, work.Profile.ID, preview.TargetProfiles[1].ID)
	assert.Equal(t, "Work", preview.TargetProfiles[1].Name)
	assert.Equal(t, 0, preview.TargetProfiles[1].TimeSpanCount)

	// Nothing changed after the rollback.
	var count int
	db.Model(new(model.User)).Where("id = ?", source.User.ID).Count(&count)
	assert.Equal(t, 1, count)
	db.Model(new(model.Device)).Where("user_id = ?", source.User.ID).Count(&count)
	assert.Equal(t, 1, count)
	db.Model(new(model.TimeSpan)).Where("user_id = ?", source.User.ID).Count(&count)
	assert.Equal(t, 1, count)
	db.Model(new(model.TagDefinition)).Where("user_id = ?", source.User.ID).Count(&count)
	assert.Equal(t, 2, count)
	var dash model.Dashboard
	require.NoError(t, db.Where("user_id = ?", source.User.ID).First(&dash).Error)
	assert.Equal(t, "Overview", dash.Name)

	real, err := run(t, db.DB, source.User.ID, target.User.ID, mappings, false)
	require.NoError(t, err)
	assert.Equal(t, preview.TimeSpans, real.TimeSpans)
	assert.Equal(t, preview.Tags, real.Tags)
	assert.Equal(t, preview.Dashboards, real.Dashboards)
	assert.Equal(t, preview.QuickAddTagSets, real.QuickAddTagSets)
	assert.Equal(t, preview.DevicesRevoked, real.DevicesRevoked)
	assert.Equal(t, preview.TargetProfiles, real.TargetProfiles)
	require.Len(t, real.Profiles, len(preview.Profiles))
	for i := range preview.Profiles {
		assert.Equal(t, preview.Profiles[i], real.Profiles[i])
	}
}

func TestMerge_MovesQuickStartPinsAndDropsDuplicates(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)

	target.QuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "dup"})
	globalTarget := target.GlobalQuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "gdup"})
	sourcePin := source.QuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "unique"})
	source.QuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "dup"})
	sourceGlobal := source.GlobalQuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "gunique"})
	source.GlobalQuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "gdup"})

	mappings := []Mapping{{SourceProfileID: source.Profile.ID, TargetProfileID: intPtr(target.Profile.ID)}}
	_, err := run(t, db.DB, source.User.ID, target.User.ID, mappings, false)
	require.NoError(t, err)

	var targetPins []model.QuickStartPin
	require.NoError(t, db.Preload("Tags").Where("user_id = ? AND profile_id = ?", target.User.ID, target.Profile.ID).Order("id asc").Find(&targetPins).Error)
	require.Len(t, targetPins, 2)
	assert.Equal(t, "dup", targetPins[0].Tags[0].StringValue)
	assert.Equal(t, sourcePin.ID, targetPins[1].ID)
	assert.Equal(t, "unique", targetPins[1].Tags[0].StringValue)

	var globalPins []model.QuickStartPin
	require.NoError(t, db.Preload("Tags").Where("user_id = ? AND profile_id IS NULL", target.User.ID).Order("id asc").Find(&globalPins).Error)
	require.Len(t, globalPins, 2)
	assert.Equal(t, globalTarget.ID, globalPins[0].ID)
	assert.Equal(t, "gdup", globalPins[0].Tags[0].StringValue)
	assert.Equal(t, sourceGlobal.ID, globalPins[1].ID)
	assert.Equal(t, "gunique", globalPins[1].Tags[0].StringValue)

	var remaining int
	require.NoError(t, db.Model(new(model.QuickStartPin)).Where("user_id = ?", source.User.ID).Count(&remaining).Error)
	assert.Equal(t, 0, remaining)
	var remainingTags int
	require.NoError(t, db.Model(new(model.QuickStartPinTag)).
		Where("quick_start_pin_id IN (?)", []int{sourcePin.ID, sourceGlobal.ID}).Count(&remainingTags).Error)
	assert.Equal(t, 2, remainingTags)
}

func TestMerge_GlobalQuickStartPinsDoNotFailResidualCheck(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	source.GlobalQuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "g"})

	_, err := run(t, db.DB, source.User.ID, target.User.ID, nil, false)
	require.NoError(t, err)

	var pins []model.QuickStartPin
	require.NoError(t, db.Where("user_id = ? AND profile_id IS NULL", target.User.ID).Find(&pins).Error)
	require.Len(t, pins, 1)
}

func TestMerge_RejectsSameUser(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u := db.User(1)
	_, err := run(t, db.DB, u.User.ID, u.User.ID, nil, false)
	require.EqualError(t, err, "cannot merge an account into itself")
}

func TestMerge_RejectsForeignTargetProfile(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	other := db.User(3)
	_, err := run(t, db.DB, source.User.ID, target.User.ID, []Mapping{{
		SourceProfileID: source.Profile.ID,
		TargetProfileID: intPtr(other.Profile.ID),
	}}, false)
	require.EqualError(t, err, "target profile with id "+strconv.Itoa(other.Profile.ID)+" does not exist")
}

func TestMerge_RejectsDuplicateSourceMapping(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.User(2)
	_, err := run(t, db.DB, source.User.ID, target.User.ID, []Mapping{
		{SourceProfileID: source.Profile.ID, NewProfileName: stringPtr("A")},
		{SourceProfileID: source.Profile.ID, NewProfileName: stringPtr("B")},
	}, false)
	require.EqualError(t, err, "source profile with id "+strconv.Itoa(source.Profile.ID)+" is mapped more than once")

	_, err = run(t, db.DB, source.User.ID, target.User.ID, []Mapping{{
		SourceProfileID: 9999,
	}}, false)
	require.EqualError(t, err, "source profile with id 9999 does not exist")

	_, err = run(t, db.DB, source.User.ID, target.User.ID, []Mapping{{
		SourceProfileID: source.Profile.ID,
		TargetProfileID: intPtr(target.Profile.ID),
		NewProfileName:  stringPtr("Both"),
	}}, false)
	require.EqualError(t, err, "source profile with id "+strconv.Itoa(source.Profile.ID)+" has both a target profile and a new profile name")

	_, err = run(t, db.DB, source.User.ID, target.User.ID, []Mapping{{
		SourceProfileID: source.Profile.ID,
		NewProfileName:  stringPtr("   "),
	}}, false)
	require.EqualError(t, err, "name must not be empty")
}

func TestMerge_RejectsRemovingLastAdmin(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.NewUserPass(2, "admin", []byte("pass"), true)

	_, err := run(t, db.DB, source.ID, target.User.ID, nil, false)
	require.EqualError(t, err, "cannot merge the only administrator account")

	// The user and data are untouched after the rejection.
	var count int
	db.Model(new(model.User)).Where("id = ?", source.ID).Count(&count)
	assert.Equal(t, 1, count)

	// Merging into another admin is allowed even when the source is the only other admin.
	adminTarget := db.NewUserPass(4, "admin2", []byte("pass"), true)
	result, err := run(t, db.DB, source.ID, adminTarget.ID, nil, false)
	require.NoError(t, err)
	assert.Equal(t, "admin2", result.TargetUsername)

	// And a second admin in the system allows merging an admin into a non-admin.
	secondAdmin := db.NewUserPass(5, "admin3", []byte("pass"), true)
	_, err = run(t, db.DB, secondAdmin.ID, target.User.ID, nil, false)
	require.NoError(t, err)
}
