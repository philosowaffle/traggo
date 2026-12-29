package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	_ "github.com/jinzhu/gorm/dialects/postgres"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/device"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/merge"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/quickadd"
	"github.com/philosowaffle/traggo/tag"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/philosowaffle/traggo/timespan"
	"github.com/philosowaffle/traggo/user/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func intPtr(v int) *int { return &v }

func TestSmoke_Postgres(t *testing.T) {
	dsn := os.Getenv("TRAGGO_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TRAGGO_TEST_POSTGRES_DSN is not set")
	}
	runSmoke(t, "postgres", dsn)
}

func TestSmoke_MySQL(t *testing.T) {
	dsn := os.Getenv("TRAGGO_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TRAGGO_TEST_MYSQL_DSN is not set")
	}
	runSmoke(t, "mysql", dsn)
}

func runSmoke(t *testing.T, dialect, dsn string) {
	t.Helper()

	// Reset to an empty database so local reruns are idempotent.
	resetDB, err := gorm.Open(dialect, dsn)
	require.NoError(t, err)
	all := model.All()
	for i := len(all) - 1; i >= 0; i-- {
		resetDB = resetDB.DropTableIfExists(all[i])
	}
	require.NoError(t, resetDB.Error)
	require.NoError(t, resetDB.Close())

	db, err := database.New(dialect, dsn)
	require.NoError(t, err)
	defer db.Close()

	for _, m := range model.All() {
		assert.True(t, db.HasTable(m), "expected table for %T to exist", m)
	}

	created, err := database.EnsureDefaultUser(db, "admin", "admin", 4)
	require.NoError(t, err)
	assert.True(t, created)
	created, err = database.EnsureDefaultUser(db, "admin", "admin", 4)
	require.NoError(t, err)
	assert.False(t, created)

	deviceResolver := device.ResolverForDevice{
		DB:           db,
		LoginLimiter: device.NewLoginLimiter(10, time.Minute),
	}
	login, err := deviceResolver.Login(context.Background(), "admin", "admin", "smoke", gqlmodel.DeviceTypeShortExpiry, false)
	require.NoError(t, err)
	require.NotNil(t, login)
	_, err = deviceResolver.Login(context.Background(), "admin", "wrong", "smoke", gqlmodel.DeviceTypeShortExpiry, false)
	require.Error(t, err)

	var defaultProfile model.Profile
	require.NoError(t, db.Where("user_id = ?", login.User.ID).Order("id asc").First(&defaultProfile).Error)
	require.Equal(t, "Default", defaultProfile.Name)

	ctx := fake.User(login.User.ID)

	tagResolver := tag.ResolverForTag{DB: db}
	createdTag, err := tagResolver.CreateTag(ctx, "project", "#fff", nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "project", createdTag.Key)
	_, err = tagResolver.CreateTag(ctx, "project", "#fff", nil, nil)
	require.EqualError(t, err, "tag with key 'project' does already exist")

	suggestions, err := tagResolver.SuggestTag(ctx, "pro")
	require.NoError(t, err)
	require.Len(t, suggestions, 1)
	assert.Equal(t, "project", suggestions[0].Key)

	timespanResolver := timespan.ResolverForTimeSpan{DB: db}
	start := model.Time(time.Date(2024, 1, 2, 10, 0, 0, 0, time.UTC))
	end := model.Time(time.Date(2024, 1, 2, 11, 0, 0, 0, time.UTC))
	span, err := timespanResolver.CreateTimeSpan(ctx, start, &end, []*gqlmodel.InputTimeSpanTag{
		{Key: "project", Value: "traggo"},
	}, "smoke note")
	require.NoError(t, err)
	require.NotNil(t, span)

	updatedSpan, err := timespanResolver.UpdateTimeSpan(ctx, span.ID, start, &end, []*gqlmodel.InputTimeSpanTag{
		{Key: "project", Value: "traggo-updated"},
	}, nil, "smoke note updated")
	require.NoError(t, err)
	require.NotNil(t, updatedSpan)

	spans, err := timespanResolver.TimeSpans(ctx, nil, nil, nil)
	require.NoError(t, err)
	require.Len(t, spans.TimeSpans, 1)

	values, err := timespanResolver.SuggestTagValue(ctx, "project", "tra")
	require.NoError(t, err)
	require.Len(t, values, 1)
	assert.Equal(t, "traggo-updated", values[0])

	tags, err := tagResolver.Tags(ctx)
	require.NoError(t, err)
	require.Len(t, tags, 1)
	assert.Equal(t, "project", tags[0].Key)
	assert.Equal(t, 1, tags[0].Usages)

	quickAddResolver := quickadd.ResolverForQuickAdd{DB: db}
	quickAddSet, err := quickAddResolver.CreateQuickAddTagSet(ctx, "smoke quick-add", []*gqlmodel.InputTimeSpanTag{
		{Key: "project", Value: "traggo"},
	})
	require.NoError(t, err)
	require.NotNil(t, quickAddSet)
	quickAddSets, err := quickAddResolver.QuickAddTagSets(ctx)
	require.NoError(t, err)
	require.Len(t, quickAddSets, 1)
	assert.Equal(t, "smoke quick-add", quickAddSets[0].Name)
	require.Len(t, quickAddSets[0].Tags, 1)
	assert.Equal(t, "project", quickAddSets[0].Tags[0].Key)
	_, err = quickAddResolver.RemoveQuickAddTagSet(ctx, quickAddSet.ID)
	require.NoError(t, err)
	quickAddSets, err = quickAddResolver.QuickAddTagSets(ctx)
	require.NoError(t, err)
	require.Empty(t, quickAddSets)

	dashboard := model.Dashboard{UserID: login.User.ID, ProfileID: intPtr(defaultProfile.ID), Name: "smoke dashboard"}
	require.NoError(t, db.Create(&dashboard).Error)
	entry := model.DashboardEntry{DashboardID: dashboard.ID, Title: "smoke entry", Keys: "project"}
	require.NoError(t, db.Create(&entry).Error)

	_, err = tagResolver.RemoveTag(ctx, "project")
	require.EqualError(t, err, "tag 'project' is used in dashboard 'smoke dashboard' entry 'smoke entry', remove this reference before deleting the tag")

	newKey := "proj"
	renamed, err := tagResolver.UpdateTag(ctx, "project", &newKey, "#000", nil)
	require.NoError(t, err)
	assert.Equal(t, "proj", renamed.Key)

	require.NoError(t, db.Where("id = ?", entry.ID).Find(&entry).Error)
	assert.Equal(t, "proj", entry.Keys)

	_, err = tagResolver.CreateTag(ctx, "other", "#111", nil, nil)
	require.NoError(t, err)

	allTags, err := tagResolver.Tags(ctx)
	require.NoError(t, err)
	usages := map[string]int{}
	for _, tagDefinition := range allTags {
		usages[tagDefinition.Key] = tagDefinition.Usages
	}
	assert.Equal(t, 1, usages["proj"])
	assert.Equal(t, 0, usages["other"])

	_, err = timespanResolver.ReplaceTimeSpanTags(ctx,
		gqlmodel.InputTimeSpanTag{Key: "proj", Value: "traggo-updated"},
		gqlmodel.InputTimeSpanTag{Key: "other", Value: "moved"},
		gqlmodel.InputReplaceOptions{Override: gqlmodel.OverrideModeOverride},
	)
	require.NoError(t, err)

	spans, err = timespanResolver.TimeSpans(ctx, nil, nil, nil)
	require.NoError(t, err)
	require.Len(t, spans.TimeSpans, 1)
	require.Len(t, spans.TimeSpans[0].Tags, 1)
	assert.Equal(t, "other", spans.TimeSpans[0].Tags[0].Key)
	assert.Equal(t, "moved", spans.TimeSpans[0].Tags[0].Value)

	require.NoError(t, db.Delete(&entry).Error)

	_, err = tagResolver.RemoveTag(ctx, "other")
	require.NoError(t, err)
	_, err = tagResolver.RemoveTag(ctx, "proj")
	require.NoError(t, err)

	_, err = timespanResolver.RemoveTimeSpan(ctx, span.ID)
	require.NoError(t, err)

	// Account merge: move another account's rows into a new profile of the admin account.
	sourceUser := model.User{Name: "merge-source", Pass: password.CreatePassword("merge-pass", 4)}
	require.NoError(t, db.Create(&sourceUser).Error)
	sourceProfile, err := database.EnsureDefaultProfile(db, sourceUser.ID)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.TagDefinition{
		Key: "merge-tag", UserID: sourceUser.ID, ProfileID: intPtr(sourceProfile.ID), Color: "#123", Description: "merge",
	}).Error)
	require.NoError(t, db.Create(&model.TimeSpan{
		UserID: sourceUser.ID, ProfileID: sourceProfile.ID,
		StartUTC: time.Date(2024, 1, 3, 10, 0, 0, 0, time.UTC), Note: "merge span",
	}).Error)
	require.NoError(t, db.Create(&model.Dashboard{
		UserID: sourceUser.ID, ProfileID: intPtr(sourceProfile.ID), Name: "merge dashboard",
	}).Error)
	mergeResolver := merge.ResolverForMerge{DB: db}
	mergeResult, err := mergeResolver.MergeUsers(fake.UserWithPerm(login.User.ID, true), sourceUser.ID, login.User.ID, nil, false)
	require.NoError(t, err)
	assert.Equal(t, 1, mergeResult.TimeSpans)
	assert.Equal(t, 1, mergeResult.Tags)
	assert.Equal(t, 1, mergeResult.Dashboards)
	require.Len(t, mergeResult.Profiles, 1)
	assert.Equal(t, "merge-source", mergeResult.Profiles[0].TargetProfileName)
	require.NotNil(t, mergeResult.Profiles[0].TargetProfileID)
	mergeProfileID := *mergeResult.Profiles[0].TargetProfileID
	var mergedSpans, mergedTags, mergedDashboards, sourceUsers int
	db.Model(new(model.TimeSpan)).Where("user_id = ? AND profile_id = ?", login.User.ID, mergeProfileID).Count(&mergedSpans)
	db.Model(new(model.TagDefinition)).Where("user_id = ? AND profile_id = ?", login.User.ID, mergeProfileID).Count(&mergedTags)
	db.Model(new(model.Dashboard)).Where("user_id = ? AND profile_id = ?", login.User.ID, mergeProfileID).Count(&mergedDashboards)
	db.Model(new(model.User)).Where("id = ?", sourceUser.ID).Count(&sourceUsers)
	assert.Equal(t, 1, mergedSpans)
	assert.Equal(t, 1, mergedTags)
	assert.Equal(t, 1, mergedDashboards)
	assert.Equal(t, 0, sourceUsers)

	// Migration backfill on a row whose profile_id is NULL (upgrade path).
	backfillStart := model.Time(time.Date(2024, 2, 2, 10, 0, 0, 0, time.UTC))
	backfillEnd := model.Time(time.Date(2024, 2, 2, 11, 0, 0, 0, time.UTC))
	backfillSpan, err := timespanResolver.CreateTimeSpan(ctx, backfillStart, &backfillEnd, nil, "backfill")
	require.NoError(t, err)
	require.NoError(t, db.Exec("UPDATE time_spans SET profile_id = NULL WHERE id = ?", backfillSpan.ID).Error)
	require.NoError(t, db.Close())

	reopened, err := database.New(dialect, dsn)
	require.NoError(t, err)
	defer reopened.Close()
	var reloaded model.TimeSpan
	require.NoError(t, reopened.First(&reloaded, backfillSpan.ID).Error)
	assert.Equal(t, defaultProfile.ID, reloaded.ProfileID)
}
