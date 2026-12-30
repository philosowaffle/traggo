package tag

import (
	"strconv"
	"strings"
	"testing"

	"github.com/magiconair/properties/assert"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func TestUpdate_withKey(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(5)
	right := db.User(2)
	left.NewTagDefinition("coolio")
	right.NewTagDefinition("coolio")
	leftTs := left.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z")
	leftTs.Tag("coolio", "mama")
	rightTs := right.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z")
	rightTs.Tag("coolio", "mama")

	resolver := ResolverForTag{DB: db.DB}
	newTagName := "mega"
	tag, err := resolver.UpdateTag(fake.User(left.User.ID), "coolio", &newTagName, "#abc", nil)
	require.NoError(t, err)
	require.Equal(t, &gqlmodel.TagDefinition{
		Color:     "#abc",
		Key:       "mega",
		ProfileID: test.IntPtr(left.Profile.ID),
		Overrides: []*gqlmodel.TagProfileOverride{},
	}, tag)
	left.AssertHasTagDefinition("coolio", false).AssertHasTagDefinition("mega", true)
	right.AssertHasTagDefinition("coolio", true).AssertHasTagDefinition("mega", false)
	leftTs.AssertHasTag("mega", "mama", true).AssertHasTag("coolio", "mama", false)
	rightTs.AssertHasTag("coolio", "mama", true).AssertHasTag("mega", "mama", false)
}

func TestUpdateTag_rename_updatesQuickAddTagSets(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(5)
	right := db.User(2)
	left.NewTagDefinition("coolio")
	right.NewTagDefinition("coolio")
	leftSet := left.QuickAddTagSet("left item", model.QuickAddTagSetTag{Key: "coolio", StringValue: "mama"})
	rightSet := right.QuickAddTagSet("right item", model.QuickAddTagSetTag{Key: "coolio", StringValue: "mama"})

	newTagName := "mega"
	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.UpdateTag(fake.User(left.User.ID), "coolio", &newTagName, "#abc", nil)
	require.NoError(t, err)

	leftSet.AssertHasTag("mega", "mama", true).AssertHasTag("coolio", "mama", false)
	rightSet.AssertHasTag("coolio", "mama", true).AssertHasTag("mega", "mama", false)
}

func TestUpdateTag_renameUpdatesQuickStartPins(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	work := user.InProfile("Work")
	user.NewTagDefinition("coolio")
	work.NewTagDefinition("coolio")
	profilePin := user.QuickStartPin(model.QuickStartPinTag{Key: "coolio", StringValue: "a"})
	globalPin := user.GlobalQuickStartPin(model.QuickStartPinTag{Key: "coolio", StringValue: "b"})
	workPin := work.QuickStartPin(model.QuickStartPinTag{Key: "coolio", StringValue: "c"})

	newTagName := "mega"
	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.UpdateTag(fake.UserInProfile(5, strconv.Itoa(user.Profile.ID)), "coolio", &newTagName, "#abc", nil)
	require.NoError(t, err)

	assertPinTag := func(pinID int, want string) {
		var found model.QuickStartPinTag
		require.NoError(t, db.Where("quick_start_pin_id = ?", pinID).First(&found).Error)
		assert.Equal(t, want, found.Key)
	}
	assertPinTag(profilePin.ID, "mega")
	// Profile rename does not rewrite global pins or other profiles' pins.
	assertPinTag(globalPin.ID, "coolio")
	assertPinTag(workPin.ID, "coolio")
}

func TestUpdateTag_globalRenameUpdatesAllQuickStartPins(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	work := user.InProfile("Work")
	globalTag(t, db, 5, "shared", "#111")
	profilePin := user.QuickStartPin(model.QuickStartPinTag{Key: "shared", StringValue: "a"})
	globalPin := user.GlobalQuickStartPin(model.QuickStartPinTag{Key: "shared", StringValue: "b"})
	workPin := work.QuickStartPin(model.QuickStartPinTag{Key: "shared", StringValue: "c"})

	newTagName := "renamed"
	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.UpdateTag(fake.UserInProfile(5, strconv.Itoa(user.Profile.ID)), "shared", &newTagName, "#abc", nil)
	require.NoError(t, err)

	for _, pinID := range []int{profilePin.ID, globalPin.ID, workPin.ID} {
		var found model.QuickStartPinTag
		require.NoError(t, db.Where("quick_start_pin_id = ?", pinID).First(&found).Error)
		assert.Equal(t, "renamed", found.Key)
	}
}

func TestUpdate_lowercases(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	user.NewTagDefinition("coolio")
	ts := user.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z")
	ts.Tag("coolio", "mama")

	resolver := ResolverForTag{DB: db.DB}
	newTagName := "Mega"
	tag, err := resolver.UpdateTag(fake.User(user.User.ID), "coolio", &newTagName, "#abc", nil)
	require.NoError(t, err)
	require.Equal(t, &gqlmodel.TagDefinition{
		Color:     "#abc",
		Key:       "mega",
		ProfileID: test.IntPtr(user.Profile.ID),
		Overrides: []*gqlmodel.TagProfileOverride{},
	}, tag)
	user.AssertHasTagDefinition("coolio", false).AssertHasTagDefinition("mega", true)
	ts.AssertHasTag("mega", "mama", true).AssertHasTag("coolio", "mama", false)
}

func TestUpdate_disallow_space(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	user.NewTagDefinition("coolio")

	resolver := ResolverForTag{DB: db.DB}
	newTagName := "the coolio"
	_, err := resolver.UpdateTag(fake.User(user.User.ID), "coolio", &newTagName, "#abc", nil)
	require.EqualError(t, err, "tag must not contain spaces")
}

func TestUpdate_withoutKey(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(5)
	right := db.User(2)
	left.NewTagDefinition("coolio")
	right.NewTagDefinition("coolio")
	leftTs := left.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z")
	leftTs.Tag("coolio", "mama")
	rightTs := right.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z")
	rightTs.Tag("coolio", "mama")

	resolver := ResolverForTag{DB: db.DB}
	tag, err := resolver.UpdateTag(fake.User(left.User.ID), "coolio", nil, "#abc", nil)
	require.NoError(t, err)
	assert.Equal(t, &gqlmodel.TagDefinition{
		Color:     "#abc",
		Key:       "coolio",
		ProfileID: test.IntPtr(left.Profile.ID),
		Overrides: []*gqlmodel.TagProfileOverride{},
	}, tag)
}

func TestUpdate_dashboardEntryKey(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(5)
	left.NewTagDefinition("coolio")
	dashboard := left.Dashboard("yeah")
	dashboard.Entry("entry")
	entry := dashboard.Dashboard.Entries[0]
	entry.Keys = "abc,coolio,chicken"
	db.Save(&entry)

	newTag := "yes"
	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.UpdateTag(fake.User(left.User.ID), "coolio", &newTag, "#abc", nil)
	require.NoError(t, err)

	db.Find(&entry)
	require.Equal(t, "abc,yes,chicken", entry.Keys)
}

func TestUpdate_noPermissions(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(5)
	right := db.User(2)
	right.NewTagDefinition("coolio")
	rightTs := right.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z")
	rightTs.Tag("coolio", "mama")

	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.UpdateTag(fake.User(left.User.ID), "coolio", nil, "#abc", nil)
	require.EqualError(t, err, "tag with key 'coolio' does not exist")
	right.AssertHasTagDefinition("coolio", true)
}

func TestUpdate_dashboardEntryKey_crossUserIsolation(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	userA := db.User(5)
	userB := db.User(2)

	userA.NewTagDefinition("project")
	userB.NewTagDefinition("project")

	dashboardA := userA.Dashboard("dashboardA")
	dashboardA.Entry("entryA")
	entryA := dashboardA.Dashboard.Entries[0]
	entryA.Keys = "project,task1"
	db.Save(&entryA)

	dashboardB := userB.Dashboard("dashboardB")
	dashboardB.Entry("entryB")
	entryB := dashboardB.Dashboard.Entries[0]
	entryB.Keys = "project,task2"
	db.Save(&entryB)

	newTag := "newproject"
	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.UpdateTag(fake.User(userA.User.ID), "project", &newTag, "#abc", nil)
	require.NoError(t, err)

	db.Find(&entryA)
	require.Equal(t, "newproject,task1", entryA.Keys, "user A's entry should be updated")

	db.Find(&entryB)
	require.Equal(t, "project,task2", entryB.Keys, "user B's entry should NOT be modified")
}

func TestUpdate_description_keepsWhenOmittedAcrossRename(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	db.Create(&model.TagDefinition{Key: "coolio", Color: "#fff", Description: "keep me", UserID: user.User.ID, ProfileID: test.IntPtr(user.Profile.ID)})

	resolver := ResolverForTag{DB: db.DB}
	newKey := "mega"
	tag, err := resolver.UpdateTag(fake.User(user.User.ID), "coolio", &newKey, "#abc", nil)
	require.NoError(t, err)
	require.Equal(t, &gqlmodel.TagDefinition{
		Color:       "#abc",
		Key:         "mega",
		Description: "keep me",
		ProfileID:   test.IntPtr(user.Profile.ID),
		Overrides:   []*gqlmodel.TagProfileOverride{},
	}, tag)

	found := model.TagDefinition{}
	require.NoError(t, db.Where("user_id = ? AND key = ?", user.User.ID, "mega").Find(&found).Error)
	require.Equal(t, "keep me", found.Description)
}

func TestUpdate_description_setsAndClears(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	db.Create(&model.TagDefinition{Key: "coolio", Color: "#fff", Description: "old", UserID: user.User.ID, ProfileID: test.IntPtr(user.Profile.ID)})

	resolver := ResolverForTag{DB: db.DB}
	description := "  new description  "
	tag, err := resolver.UpdateTag(fake.User(user.User.ID), "coolio", nil, "#abc", &description)
	require.NoError(t, err)
	require.Equal(t, "new description", tag.Description)

	found := model.TagDefinition{}
	require.NoError(t, db.Where("user_id = ? AND key = ?", user.User.ID, "coolio").Find(&found).Error)
	require.Equal(t, "new description", found.Description)

	clear := ""
	tag, err = resolver.UpdateTag(fake.User(user.User.ID), "coolio", nil, "#abc", &clear)
	require.NoError(t, err)
	require.Equal(t, "", tag.Description)

	require.NoError(t, db.Where("user_id = ? AND key = ?", user.User.ID, "coolio").Find(&found).Error)
	require.Equal(t, "", found.Description)
}

func TestUpdate_description_tooLongLeavesRowUnchanged(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	db.Create(&model.TagDefinition{Key: "coolio", Color: "#fff", Description: "keep", UserID: user.User.ID, ProfileID: test.IntPtr(user.Profile.ID)})

	resolver := ResolverForTag{DB: db.DB}
	description := strings.Repeat("é", 256)
	_, err := resolver.UpdateTag(fake.User(user.User.ID), "coolio", nil, "#abc", &description)
	require.EqualError(t, err, "tag description must not be longer than 255 characters")

	found := model.TagDefinition{}
	require.NoError(t, db.Where("user_id = ? AND key = ?", user.User.ID, "coolio").Find(&found).Error)
	require.Equal(t, "keep", found.Description)
	require.Equal(t, "#fff", found.Color)
}

func TestUpdate_description_crossUserIsolation(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	userA := db.User(5)
	userB := db.User(2)
	db.Create(&model.TagDefinition{Key: "project", Color: "#fff", Description: "A desc", UserID: userA.User.ID, ProfileID: test.IntPtr(userA.Profile.ID)})
	db.Create(&model.TagDefinition{Key: "project", Color: "#fff", Description: "B desc", UserID: userB.User.ID, ProfileID: test.IntPtr(userB.Profile.ID)})

	resolver := ResolverForTag{DB: db.DB}
	description := "changed by A"
	_, err := resolver.UpdateTag(fake.User(userA.User.ID), "project", nil, "#abc", &description)
	require.NoError(t, err)

	foundB := model.TagDefinition{}
	require.NoError(t, db.Where("user_id = ? AND key = ?", userB.User.ID, "project").Find(&foundB).Error)
	require.Equal(t, "B desc", foundB.Description)
}

func TestUpdate_invalidColorLeavesRowUnchanged(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	db.Create(&model.TagDefinition{Key: "coolio", Color: "#fff", Description: "keep", UserID: user.User.ID, ProfileID: test.IntPtr(user.Profile.ID)})

	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.UpdateTag(fake.User(user.User.ID), "coolio", nil, "#xxx", nil)
	require.EqualError(t, err, "tag color must be a hex color like #1a2b3c")

	found := model.TagDefinition{}
	require.NoError(t, db.Where("user_id = ? AND key = ?", user.User.ID, "coolio").Find(&found).Error)
	require.Equal(t, "#fff", found.Color)
	require.Equal(t, "keep", found.Description)
}

func TestUpdate_normalizesColor(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	db.Create(&model.TagDefinition{Key: "coolio", Color: "#fff", Description: "", UserID: user.User.ID, ProfileID: test.IntPtr(user.Profile.ID)})

	resolver := ResolverForTag{DB: db.DB}
	tag, err := resolver.UpdateTag(fake.User(user.User.ID), "coolio", nil, " #A1B2C3 ", nil)
	require.NoError(t, err)
	require.Equal(t, "#a1b2c3", tag.Color)

	found := model.TagDefinition{}
	require.NoError(t, db.Where("user_id = ? AND key = ?", user.User.ID, "coolio").Find(&found).Error)
	require.Equal(t, "#a1b2c3", found.Color)
}

func TestUpdate_unchangedLegacyColorAllowed(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	db.Create(&model.TagDefinition{Key: "coolio", Color: "#xxx", Description: "old", UserID: user.User.ID, ProfileID: test.IntPtr(user.Profile.ID)})

	resolver := ResolverForTag{DB: db.DB}
	description := "new"
	tag, err := resolver.UpdateTag(fake.User(user.User.ID), "coolio", nil, "#xxx", &description)
	require.NoError(t, err)
	require.Equal(t, "#xxx", tag.Color)
	require.Equal(t, "new", tag.Description)

	found := model.TagDefinition{}
	require.NoError(t, db.Where("user_id = ? AND key = ?", user.User.ID, "coolio").Find(&found).Error)
	require.Equal(t, "#xxx", found.Color)
	require.Equal(t, "new", found.Description)
}
