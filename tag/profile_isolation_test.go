package tag

import (
	"strconv"
	"testing"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProfileIsolation_TagsAndCascades(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	defaultProfile := user // first user profile
	ctxDefault := fake.User(1)
	ctxWork := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))

	// Same key may exist in two profiles.
	defaultProfile.NewTagDefinition("shared")
	work.NewTagDefinition("shared")

	// Add a tag used in the default profile's dashboard to check guards stay per profile.
	require.NoError(t, db.Create(&model.TagDefinition{Key: "onlydefault", UserID: 1, ProfileID: test.IntPtr(defaultProfile.Profile.ID), Color: "#111"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "onlydefault", UserID: 1, ProfileID: test.IntPtr(work.Profile.ID), Color: "#222"}).Error)
	defaultDash := defaultProfile.Dashboard("default dash")
	defaultDash.Entry("entry")
	defaultEntry := defaultDash.Dashboard.Entries[0]
	defaultEntry.Keys = "onlydefault"
	require.NoError(t, db.Save(&defaultEntry).Error)

	tsDefault := defaultProfile.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsDefault.Tag("shared", "v1")
	tsWork := work.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	tsWork.Tag("shared", "v2")
	defaultSet := defaultProfile.QuickAddTagSet("item", model.QuickAddTagSetTag{Key: "shared", StringValue: "v1"})
	workSet := work.QuickAddTagSet("item", model.QuickAddTagSetTag{Key: "shared", StringValue: "v2"})

	r := ResolverForTag{DB: db.DB}
	tagsDefault, err := r.Tags(ctxDefault)
	require.NoError(t, err)
	require.Len(t, tagsDefault, 2)
	tagsWork, err := r.Tags(ctxWork)
	require.NoError(t, err)
	require.Len(t, tagsWork, 2)
	tagsAll, err := r.Tags(fake.UserInProfile(1, "all"))
	require.NoError(t, err)
	require.Len(t, tagsAll, 4)
	for _, tag := range tagsAll {
		if tag.Key == "shared" {
			assert.Equal(t, 1, tag.Usages, "usages for profile %d", tag.ProfileID)
		}
	}

	_, err = r.CreateTag(fake.UserInProfile(1, "all"), "new", "#fff", nil, nil)
	require.EqualError(t, err, "select a profile; this action is not available in All profiles")

	// Removing a tag in one profile is not blocked by another profile's dashboard using the same key.
	_, err = r.RemoveTag(ctxWork, "onlydefault")
	require.NoError(t, err)
	assert.True(t, tagExists(db, defaultProfile.Profile.ID, "onlydefault"))
	assert.False(t, tagExists(db, work.Profile.ID, "onlydefault"))

	// Renaming in the default profile only touches default profile data.
	newKey := "renamed"
	renamed, err := r.UpdateTag(ctxDefault, "shared", &newKey, "#abc", nil)
	require.NoError(t, err)
	assert.Equal(t, test.IntPtr(defaultProfile.Profile.ID), renamed.ProfileID)
	tsDefault.AssertHasTag("renamed", "v1", true).AssertHasTag("shared", "v1", false)
	tsWork.AssertHasTag("shared", "v2", true).AssertHasTag("renamed", "v2", false)
	defaultSet.AssertHasTag("renamed", "v1", true).AssertHasTag("shared", "v1", false)
	workSet.AssertHasTag("shared", "v2", true).AssertHasTag("renamed", "v2", false)

	// Removing in Work leaves the default profile's tag untouched.
	_, err = r.RemoveTag(ctxWork, "shared")
	require.NoError(t, err)
	assert.True(t, tagExists(db, defaultProfile.Profile.ID, "renamed"))
	assert.False(t, tagExists(db, work.Profile.ID, "shared"))
	tsWork.AssertHasTag("shared", "v2", false)
	tsDefault.AssertHasTag("renamed", "v1", true)
}

func tagExists(db *test.Database, profileID int, key string) bool {
	return !db.Where("profile_id = ? AND key = ?", profileID, key).Find(new(model.TagDefinition)).RecordNotFound()
}
