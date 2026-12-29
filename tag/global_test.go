package tag

import (
	"strconv"
	"testing"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/philosowaffle/traggo/timespan"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func globalTag(t *testing.T, db *test.Database, userID int, key, color string) model.TagDefinition {
	t.Helper()
	def := model.TagDefinition{Key: key, UserID: userID, Color: color, CreateGlobal: true}
	require.NoError(t, db.Create(&def).Error)
	return def
}

func TestGlobalTag_VisibleInEveryProfileAndAll(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	globalTag(t, db, 1, "shared", "#111")
	user.NewTagDefinition("local")

	tsDefault := user.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsDefault.Tag("shared", "a")
	tsWork := work.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsWork.Tag("shared", "b")

	r := ResolverForTag{DB: db.DB}
	tags, err := r.Tags(fake.UserInProfile(1, strconv.Itoa(user.Profile.ID)))
	require.NoError(t, err)
	require.Len(t, tags, 2)
	byKey := map[string]int{}
	for _, tag := range tags {
		byKey[tag.Key] = tag.Usages
		assert.False(t, tag.Global && tag.ProfileID != nil)
	}
	assert.Equal(t, 1, byKey["shared"])
	assert.Equal(t, 0, byKey["local"])

	tags, err = r.Tags(fake.UserInProfile(1, strconv.Itoa(work.Profile.ID)))
	require.NoError(t, err)
	require.Len(t, tags, 1)
	assert.Equal(t, "shared", tags[0].Key)
	assert.Equal(t, 1, tags[0].Usages)
	assert.True(t, tags[0].Global)
	assert.Nil(t, tags[0].ProfileID)

	tags, err = r.Tags(fake.UserInProfile(1, "all"))
	require.NoError(t, err)
	require.Len(t, tags, 2)
	for _, tag := range tags {
		if tag.Key == "shared" {
			assert.Equal(t, 2, tag.Usages)
			assert.True(t, tag.Global)
		}
	}
}

func TestGlobalTag_UniquenessAndCaseInsensitive(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	work.NewTagDefinition("work")

	r := ResolverForTag{DB: db.DB}
	ctx := fake.User(1)
	global := true
	_, err := r.CreateTag(ctx, "Work", "#111", nil, &global)
	require.EqualError(t, err, "tag 'work' already exists in profiles: Work; use Make global instead")

	_, err = r.CreateTag(ctx, "work", "#111", nil, &global)
	require.EqualError(t, err, "tag 'work' already exists in profiles: Work; use Make global instead")

	_, err = r.CreateTag(ctx, "shared", "#111", nil, &global)
	require.NoError(t, err)
	_, err = r.CreateTag(ctx, "SHARED", "#222", nil, &global)
	require.EqualError(t, err, "tag with key 'shared' does already exist")

	_, err = r.CreateTag(ctx, "Shared", "#222", nil, nil)
	require.EqualError(t, err, "tag 'shared' already exists as a global tag")

	// Global creation is allowed from All profiles.
	allCtx := fake.UserInProfile(1, "all")
	_, err = r.CreateTag(allCtx, "everywhere", "#333", nil, &global)
	require.NoError(t, err)
}

func TestGlobalTag_OverridesAndHidden(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	globalTag(t, db, 1, "shared", "#111")
	user.NewTagDefinition("shared_local")

	r := ResolverForTag{DB: db.DB}
	ctxDefault := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	ctxWork := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))

	color := "#abc"
	updated, err := r.SetTagProfileOverride(ctxWork, "shared", &color, false)
	require.NoError(t, err)
	assert.Equal(t, "#abc", updated.Color)
	assert.Equal(t, "#111", *updated.GlobalColor)
	assert.False(t, updated.Hidden)
	require.Len(t, updated.Overrides, 1)
	assert.Equal(t, work.Profile.ID, updated.Overrides[0].ProfileID)

	tags, err := r.Tags(ctxWork)
	require.NoError(t, err)
	for _, tag := range tags {
		if tag.Key == "shared" {
			assert.Equal(t, "#abc", tag.Color)
		}
	}
	tags, err = r.Tags(ctxDefault)
	require.NoError(t, err)
	for _, tag := range tags {
		if tag.Key == "shared" {
			assert.Equal(t, "#111", tag.Color)
		}
	}

	// Hide in Work: still listed, flagged hidden, absent from suggestions, TagsExist passes.
	updated, err = r.SetTagProfileOverride(ctxWork, "shared", nil, true)
	require.NoError(t, err)
	assert.True(t, updated.Hidden)
	tags, err = r.Tags(ctxWork)
	require.NoError(t, err)
	hiddenSeen := false
	for _, tag := range tags {
		if tag.Key == "shared" {
			hiddenSeen = true
			assert.True(t, tag.Hidden)
		}
	}
	assert.True(t, hiddenSeen)
	suggestions, err := r.SuggestTag(ctxWork, "sh")
	require.NoError(t, err)
	for _, tag := range suggestions {
		assert.NotEqual(t, "shared", tag.Key)
	}
	suggestions, err = r.SuggestTag(ctxDefault, "sh")
	require.NoError(t, err)
	foundInDefault := false
	for _, tag := range suggestions {
		if tag.Key == "shared" {
			foundInDefault = true
		}
	}
	assert.True(t, foundInDefault)
	require.NoError(t, timespan.TagsExist(db.DB, work.Profile.ID, []model.TimeSpanTag{{Key: "shared", StringValue: "v"}}))

	// Reset removes the override row.
	_, err = r.SetTagProfileOverride(ctxWork, "shared", nil, false)
	require.NoError(t, err)
	var count int
	require.NoError(t, db.Model(new(model.TagProfileOverride)).Where("profile_id = ? AND key = ?", work.Profile.ID, "shared").Count(&count).Error)
	assert.Equal(t, 0, count)

	// Non-global tags cannot be overridden.
	_, err = r.SetTagProfileOverride(ctxDefault, "shared_local", &color, false)
	require.EqualError(t, err, "tag with key 'shared_local' does not exist as a global tag")
}

func TestGlobalTag_RenameRewritesEveryProfileAndSideTable(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	globalTag(t, db, 1, "shared", "#111")

	tsDefault := user.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsDefault.Tag("shared", "a")
	tsWork := work.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsWork.Tag("shared", "b")
	setDefault := user.QuickAddTagSet("item", model.QuickAddTagSetTag{Key: "shared", StringValue: "a"})
	setWork := work.QuickAddTagSet("item", model.QuickAddTagSetTag{Key: "shared", StringValue: "b"})
	dashDefault := user.Dashboard("default dash")
	dashDefault.Entry("entry")
	entryDefault := dashDefault.Dashboard.Entries[0]
	entryDefault.Keys = "shared"
	require.NoError(t, db.Save(&entryDefault).Error)
	globalDash := model.Dashboard{UserID: 1, Name: "global dash", GlobalScope: model.DashboardScopeAll}
	require.NoError(t, db.Create(&globalDash).Error)
	globalEntry := model.DashboardEntry{DashboardID: globalDash.ID, Title: "global entry", Keys: "shared"}
	require.NoError(t, db.Create(&globalEntry).Error)
	color := "#222"
	_, err := (&ResolverForTag{DB: db.DB}).SetTagProfileOverride(fake.UserInProfile(1, strconv.Itoa(work.Profile.ID)), "shared", &color, false)
	require.NoError(t, err)

	newKey := "renamed"
	renamed, err := (&ResolverForTag{DB: db.DB}).UpdateTag(fake.UserInProfile(1, "all"), "shared", &newKey, "#333", nil)
	require.NoError(t, err)
	assert.Equal(t, "renamed", renamed.Key)
	assert.Equal(t, "#333", renamed.Color)
	assert.True(t, renamed.Global)

	tsDefault.AssertHasTag("renamed", "a", true).AssertHasTag("shared", "a", false)
	tsWork.AssertHasTag("renamed", "b", true).AssertHasTag("shared", "b", false)
	setDefault.AssertHasTag("renamed", "a", true).AssertHasTag("shared", "a", false)
	setWork.AssertHasTag("renamed", "b", true).AssertHasTag("shared", "b", false)
	require.NoError(t, db.Where("id = ?", entryDefault.ID).Find(&entryDefault).Error)
	assert.Equal(t, "renamed", entryDefault.Keys)
	require.NoError(t, db.Where("id = ?", globalEntry.ID).Find(&globalEntry).Error)
	assert.Equal(t, "renamed", globalEntry.Keys)
	var overrides []model.TagProfileOverride
	require.NoError(t, db.Where("user_id = ? AND key = ?", 1, "renamed").Find(&overrides).Error)
	require.Len(t, overrides, 1)
	assert.Equal(t, work.Profile.ID, overrides[0].ProfileID)

	// Renaming to a key used in a profile is rejected.
	conflict := "work"
	work.NewTagDefinition("work")
	_, err = (&ResolverForTag{DB: db.DB}).UpdateTag(fake.UserInProfile(1, "all"), "renamed", &conflict, "#333", nil)
	require.EqualError(t, err, "tag 'work' already exists in profiles: Work; use Make global instead")
}

func TestGlobalTag_DeleteGuardsAndClearsAllProfiles(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	globalTag(t, db, 1, "shared", "#111")
	tsDefault := user.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsDefault.Tag("shared", "a")
	tsWork := work.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsWork.Tag("shared", "b")
	_, err := (&ResolverForTag{DB: db.DB}).SetTagProfileOverride(fake.UserInProfile(1, strconv.Itoa(work.Profile.ID)), "shared", nil, true)
	require.NoError(t, err)

	// Global dashboard entry in another profile blocks deletion.
	globalDash := model.Dashboard{UserID: 1, Name: "global dash", GlobalScope: model.DashboardScopeAll}
	require.NoError(t, db.Create(&globalDash).Error)
	entry := model.DashboardEntry{DashboardID: globalDash.ID, Title: "entry", Keys: "shared"}
	require.NoError(t, db.Create(&entry).Error)
	_, err = (&ResolverForTag{DB: db.DB}).RemoveTag(fake.UserInProfile(1, strconv.Itoa(user.Profile.ID)), "shared")
	require.EqualError(t, err, "tag 'shared' is used in dashboard 'global dash' entry 'entry', remove this reference before deleting the tag")
	require.NoError(t, db.Delete(&entry).Error)

	// Global delete is allowed from All and clears every profile.
	_, err = (&ResolverForTag{DB: db.DB}).RemoveTag(fake.UserInProfile(1, "all"), "shared")
	require.NoError(t, err)
	assert.False(t, tagExists(db, user.Profile.ID, "shared"))
	var globalCount int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("user_id = ? AND profile_id IS NULL", 1).Count(&globalCount).Error)
	assert.Equal(t, 0, globalCount)
	tsDefault.AssertHasTag("shared", "a", false)
	tsWork.AssertHasTag("shared", "b", false)
	var overrideCount int
	require.NoError(t, db.Model(new(model.TagProfileOverride)).Where("user_id = ?", 1).Count(&overrideCount).Error)
	assert.Equal(t, 0, overrideCount)
}

func TestGlobalTag_ProfileTagDeleteGuardedByGlobalDashboard(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewTagDefinition("local")
	globalDash := model.Dashboard{UserID: 1, Name: "global dash", GlobalScope: model.DashboardScopeAll}
	require.NoError(t, db.Create(&globalDash).Error)
	entry := model.DashboardEntry{DashboardID: globalDash.ID, Title: "entry", Keys: "local"}
	require.NoError(t, db.Create(&entry).Error)

	_, err := (&ResolverForTag{DB: db.DB}).RemoveTag(fake.User(1), "local")
	require.EqualError(t, err, "tag 'local' is used in dashboard 'global dash' entry 'entry', remove this reference before deleting the tag")
}

func TestGlobalTag_CrossUserIsolation(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	userA := db.User(1)
	userB := db.User(2)
	globalTag(t, db, 1, "shared", "#111")
	globalTag(t, db, 2, "shared", "#222")

	// User B's global tag cannot satisfy TagsExist for user A's profile.
	require.NoError(t, timespan.TagsExist(db.DB, userA.Profile.ID, []model.TimeSpanTag{{Key: "shared", StringValue: "a"}}))
	require.NoError(t, timespan.TagsExist(db.DB, userB.Profile.ID, []model.TimeSpanTag{{Key: "shared", StringValue: "a"}}))

	// Removing user A's global tag leaves user B's alone.
	_, err := (&ResolverForTag{DB: db.DB}).RemoveTag(fake.User(1), "shared")
	require.NoError(t, err)
	var count int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("user_id = ? AND profile_id IS NULL", 2).Count(&count).Error)
	assert.Equal(t, 1, count)

	// TagsExist must not match another user's global tag when the profile's user differs.
	var otherProfile model.Profile
	require.NoError(t, db.Where("user_id = ?", 2).First(&otherProfile).Error)
	var bTag model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id IS NULL", 2).Find(&bTag).Error)
	// A profile belonging to user 1 does not see user 2's tag (user A's was deleted).
	require.Error(t, timespan.TagsExist(db.DB, userA.Profile.ID, []model.TimeSpanTag{{Key: "shared", StringValue: "a"}}))
}

func TestMakeTagGlobal_AbsorbsAndDryRun(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	home := user.InProfile("Home")
	require.NoError(t, db.Create(&model.TagDefinition{Key: "work", UserID: 1, ProfileID: test.IntPtr(user.Profile.ID), Color: "#111", Description: "main"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "work", UserID: 1, ProfileID: test.IntPtr(home.Profile.ID), Color: "#222", Description: "other"}).Error)

	r := ResolverForTag{DB: db.DB}
	ctxDefault := fake.User(1)

	preview, err := r.MakeTagGlobal(ctxDefault, "work", true)
	require.NoError(t, err)
	assert.True(t, preview.Tag.Global)
	assert.Nil(t, preview.Tag.ProfileID)
	require.Len(t, preview.Absorbed, 1)
	assert.Equal(t, home.Profile.ID, preview.Absorbed[0].ProfileID)
	assert.Equal(t, "Home", preview.Absorbed[0].ProfileName)
	require.NotNil(t, preview.Absorbed[0].ColorOverride)
	assert.Equal(t, "#222", *preview.Absorbed[0].ColorOverride)
	assert.True(t, preview.Absorbed[0].DescriptionDiffered)
	// Dry run changed nothing.
	var count int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("profile_id IS NULL AND key = ?", "work").Count(&count).Error)
	assert.Equal(t, 0, count)

	applied, err := r.MakeTagGlobal(ctxDefault, "work", false)
	require.NoError(t, err)
	assert.True(t, applied.Tag.Global)
	require.Len(t, applied.Absorbed, 1)
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("profile_id IS NULL AND key = ?", "work").Count(&count).Error)
	assert.Equal(t, 1, count)
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("profile_id = ? AND key = ?", home.Profile.ID, "work").Count(&count).Error)
	assert.Equal(t, 0, count)
	var overrides []model.TagProfileOverride
	require.NoError(t, db.Where("profile_id = ? AND key = ?", home.Profile.ID, "work").Find(&overrides).Error)
	require.Len(t, overrides, 1)
	assert.Equal(t, "#222", overrides[0].Color)

	// Same color in another profile does not create an override.
	second := user.InProfile("Second")
	require.NoError(t, db.Create(&model.TagDefinition{Key: "solo", UserID: 1, ProfileID: test.IntPtr(user.Profile.ID), Color: "#111"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "solo", UserID: 1, ProfileID: test.IntPtr(second.Profile.ID), Color: "#111"}).Error)
	result, err := r.MakeTagGlobal(ctxDefault, "solo", false)
	require.NoError(t, err)
	require.Len(t, result.Absorbed, 1)
	assert.Nil(t, result.Absorbed[0].ColorOverride)
	require.NoError(t, db.Model(new(model.TagProfileOverride)).Where("profile_id = ? AND key = ?", second.Profile.ID, "solo").Count(&count).Error)
	assert.Equal(t, 0, count)
}

func TestGlobalTag_ColorValidationAndNormalization(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	r := ResolverForTag{DB: db.DB}
	ctx := fake.User(1)
	global := true

	_, err := r.CreateTag(ctx, "bad", "#xxx", nil, &global)
	require.EqualError(t, err, "tag color must be a hex color like #1a2b3c")

	created, err := r.CreateTag(ctx, "shared", " #A1B2C3 ", nil, &global)
	require.NoError(t, err)
	assert.Equal(t, "#a1b2c3", created.Color)

	_, err = r.UpdateTag(ctx, "shared", nil, "#zzz", nil)
	require.EqualError(t, err, "tag color must be a hex color like #1a2b3c")

	normalized, err := r.UpdateTag(ctx, "shared", nil, " #00FF00 ", nil)
	require.NoError(t, err)
	assert.Equal(t, "#00ff00", normalized.Color)

	ctxWork := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))
	_, err = r.SetTagProfileOverride(ctxWork, "shared", strPtr("#xyz"), false)
	if err == nil {
		t.Fatal("expected invalid override color error")
	}
	assert.Equal(t, "tag color must be a hex color like #1a2b3c", err.Error())

	override, err := r.SetTagProfileOverride(ctxWork, "shared", strPtr(" #112233 "), false)
	require.NoError(t, err)
	assert.Equal(t, "#112233", override.Color)
	var stored model.TagProfileOverride
	require.NoError(t, db.Where("profile_id = ? AND key = ?", work.Profile.ID, "shared").First(&stored).Error)
	assert.Equal(t, "#112233", stored.Color)
}

func strPtr(v string) *string { return &v }
