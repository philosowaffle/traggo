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

func TestCopyTagsToProfile_successKeepsColorDescriptionAndDoesNotMoveSpans(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	require.NoError(t, db.Create(&model.TagDefinition{
		Key: "project", UserID: 1, ProfileID: test.IntPtr(user.Profile.ID),
		Color: "#111", Description: "what it was for",
	}).Error)
	span := user.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	span.Tag("project", "traggo")

	r := ResolverForTag{DB: db.DB}
	result, err := r.CopyTagsToProfile(fake.UserInProfile(1, strconv.Itoa(user.Profile.ID)), work.Profile.ID, []string{"PROJECT"})
	require.NoError(t, err)
	assert.Equal(t, []string{"project"}, result.Copied)
	assert.Empty(t, result.Skipped)

	var copied model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id = ? AND key = ?", 1, work.Profile.ID, "project").First(&copied).Error)
	assert.Equal(t, "#111", copied.Color)
	assert.Equal(t, "what it was for", copied.Description)

	var spanCount int
	require.NoError(t, db.Model(new(model.TimeSpan)).Where("user_id = ?", 1).Count(&spanCount).Error)
	assert.Equal(t, 1, spanCount)
	var tagCount int
	require.NoError(t, db.Model(new(model.TimeSpanTag)).Where("time_span_id = ?", span.TimeSpan.ID).Count(&tagCount).Error)
	assert.Equal(t, 1, tagCount)
}

func TestCopyTagsToProfile_skipsCaseInsensitiveConflictAndRepeatCopy(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	require.NoError(t, db.Create(&model.TagDefinition{Key: "Project", UserID: 1, ProfileID: test.IntPtr(user.Profile.ID), Color: "#111"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "plain", UserID: 1, ProfileID: test.IntPtr(user.Profile.ID), Color: "#222"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: 1, ProfileID: test.IntPtr(work.Profile.ID), Color: "#999"}).Error)

	r := ResolverForTag{DB: db.DB}
	ctx := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	result, err := r.CopyTagsToProfile(ctx, work.Profile.ID, []string{"Project", "plain", "PLAIN"})
	require.NoError(t, err)
	assert.Equal(t, []string{"plain"}, result.Copied)
	assert.Equal(t, []string{"Project"}, result.Skipped)

	var existing model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id = ?", 1, work.Profile.ID).Where("LOWER(key) = ?", "project").First(&existing).Error)
	assert.Equal(t, "#999", existing.Color)

	again, err := r.CopyTagsToProfile(ctx, work.Profile.ID, []string{"Project", "plain"})
	require.NoError(t, err)
	assert.Empty(t, again.Copied)
	assert.Equal(t, []string{"Project", "plain"}, again.Skipped)
}

func TestCopyTagsToProfile_errors(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	other := db.User(2)
	work := user.InProfile("Work")
	user.NewTagDefinition("project")
	globalTag(t, db, 1, "shared", "#111")

	r := ResolverForTag{DB: db.DB}
	ctx := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))

	_, err := r.CopyTagsToProfile(ctx, user.Profile.ID, []string{"project"})
	require.EqualError(t, err, "cannot copy tags to the same profile")

	_, err = r.CopyTagsToProfile(ctx, other.Profile.ID, []string{"project"})
	require.EqualError(t, err, "profile with id "+strconv.Itoa(other.Profile.ID)+" does not exist")

	_, err = r.CopyTagsToProfile(ctx, 99999, []string{"project"})
	require.EqualError(t, err, "profile with id 99999 does not exist")

	_, err = r.CopyTagsToProfile(ctx, work.Profile.ID, nil)
	require.EqualError(t, err, "select at least one tag")

	_, err = r.CopyTagsToProfile(ctx, work.Profile.ID, []string{"shared"})
	require.EqualError(t, err, "tag 'shared' is global and cannot be copied")

	_, err = r.CopyTagsToProfile(ctx, work.Profile.ID, []string{"missing"})
	require.EqualError(t, err, "tag with key 'missing' does not exist")

	_, err = r.CopyTagsToProfile(fake.UserInProfile(1, "all"), work.Profile.ID, []string{"project"})
	require.EqualError(t, err, "select a profile; this action is not available in All profiles")

	// Failed validation leaves the target untouched.
	var count int
	require.NoError(t, db.Model(new(model.TagDefinition)).Where("profile_id = ?", work.Profile.ID).Count(&count).Error)
	assert.Equal(t, 0, count)
}

func TestCopyTagsToProfile_anotherUsersTagsAreUnaffected(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(1)
	right := db.User(2)
	leftWork := left.InProfile("Work")
	left.NewTagDefinition("project")
	db.Create(&model.TagDefinition{Key: "project", UserID: 2, ProfileID: test.IntPtr(right.Profile.ID), Color: "#222"})

	r := ResolverForTag{DB: db.DB}
	_, err := r.CopyTagsToProfile(fake.UserInProfile(1, strconv.Itoa(left.Profile.ID)), leftWork.Profile.ID, []string{"project"})
	require.NoError(t, err)

	var rightTag model.TagDefinition
	require.NoError(t, db.Where("user_id = ? AND profile_id = ? AND key = ?", 2, right.Profile.ID, "project").First(&rightTag).Error)
	assert.Equal(t, "#222", rightTag.Color)
}
