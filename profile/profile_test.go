package profile

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolve(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u1 := db.User(1)
	u2 := db.User(2)
	work := u1.InProfile("Work")

	t.Run("missing header selects oldest profile", func(t *testing.T) {
		scope, err := Resolve(fake.User(1), db.DB)
		require.NoError(t, err)
		assert.Equal(t, []int{u1.Profile.ID}, scope.IDs)
		require.NotNil(t, scope.Single)
		assert.Equal(t, u1.Profile.ID, scope.Single.ID)
	})
	t.Run("all returns every profile", func(t *testing.T) {
		scope, err := Resolve(fake.UserInProfile(1, "all"), db.DB)
		require.NoError(t, err)
		assert.Equal(t, []int{u1.Profile.ID, work.Profile.ID}, scope.IDs)
		assert.Nil(t, scope.Single)
		_, err = scope.RequireSingle()
		require.EqualError(t, err, "select a profile; this action is not available in All profiles")
	})
	t.Run("valid id", func(t *testing.T) {
		scope, err := Resolve(fake.UserInProfile(1, strconv.Itoa(work.Profile.ID)), db.DB)
		require.NoError(t, err)
		assert.Equal(t, []int{work.Profile.ID}, scope.IDs)
		require.NotNil(t, scope.Single)
		assert.Equal(t, "Work", scope.Single.Name)
	})
	t.Run("another user's id errors", func(t *testing.T) {
		_, err := Resolve(fake.UserInProfile(1, strconv.Itoa(u2.Profile.ID)), db.DB)
		assert.Equal(t, ErrProfileNotFound, err)
	})
	t.Run("garbage errors", func(t *testing.T) {
		_, err := Resolve(fake.UserInProfile(1, "nope"), db.DB)
		assert.Equal(t, ErrProfileNotFound, err)
		_, err = Resolve(fake.UserInProfile(1, "-1"), db.DB)
		assert.Equal(t, ErrProfileNotFound, err)
	})
	t.Run("lazy creation when user has no profile", func(t *testing.T) {
		require.NoError(t, db.Create(&model.User{ID: 9, Name: "lazy"}).Error)
		scope, err := Resolve(fake.User(9), db.DB)
		require.NoError(t, err)
		require.Len(t, scope.IDs, 1)
		var p model.Profile
		require.NoError(t, db.First(&p, scope.IDs[0]).Error)
		assert.Equal(t, 9, p.UserID)
		assert.Equal(t, "Default", p.Name)
	})
	t.Run("impersonated user's header resolves against that user", func(t *testing.T) {
		ctx := auth.WithProfileHeader(auth.WithUser(context.Background(), &model.User{ID: 2, Name: "b"}), strconv.Itoa(work.Profile.ID))
		_, err := Resolve(ctx, db.DB)
		assert.Equal(t, ErrProfileNotFound, err)
	})
}

func TestProfiles_CreateRenameAndCounts(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u := db.User(1)
	db.User(2)
	work := u.InProfile("Work")
	r := ResolverForProfile{DB: db.DB}
	ctx := fake.User(1)

	created, err := r.CreateProfile(ctx, "  Job  ")
	require.NoError(t, err)
	assert.Equal(t, "Job", created.Name)
	assert.Equal(t, 0, created.TimeSpanCount)

	_, err = r.CreateProfile(ctx, "job")
	require.EqualError(t, err, "profile 'job' already exists")
	_, err = r.CreateProfile(ctx, "   ")
	require.EqualError(t, err, "name must not be empty")
	_, err = r.CreateProfile(ctx, strings.Repeat("a", 51))
	require.EqualError(t, err, "name must be at most 50 characters")

	renamed, err := r.UpdateProfile(ctx, created.ID, "Job 2")
	require.NoError(t, err)
	assert.Equal(t, "Job 2", renamed.Name)

	_, err = r.UpdateProfile(fake.User(2), created.ID, "Stolen")
	require.EqualError(t, err, "profile with id "+strconv.Itoa(created.ID)+" does not exist")

	u.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	work.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	work.RunningTimeSpan("2024-01-01T12:00:00Z")

	profiles, err := r.Profiles(ctx)
	require.NoError(t, err)
	require.Len(t, profiles, 3)
	byID := map[int]int{}
	for _, p := range profiles {
		byID[p.ID] = p.TimeSpanCount
	}
	assert.Equal(t, 1, byID[u.Profile.ID])
	assert.Equal(t, 2, byID[work.Profile.ID])
}

func TestRemoveProfile(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u := db.User(1)
	db.User(2)
	work := u.InProfile("Work")
	r := ResolverForProfile{DB: db.DB}
	ctx := fake.User(1)

	_, err := r.RemoveProfile(ctx, u.Profile.ID, false)
	require.NoError(t, err) // default has no spans and is not the last profile

	// work is now the last profile
	_, err = r.RemoveProfile(ctx, work.Profile.ID, false)
	require.EqualError(t, err, "cannot delete the last profile")

	second := u.InProfile("Second")
	work.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	second.NewTagDefinition("tag")
	second.Dashboard("dash")
	second.QuickAddTagSet("set", model.QuickAddTagSetTag{Key: "tag", StringValue: "v"})
	second.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")

	_, err = r.RemoveProfile(ctx, second.Profile.ID, false)
	require.EqualError(t, err, "profile has 1 time entries; move or delete them first")

	_, err = r.RemoveProfile(fake.User(2), second.Profile.ID, true)
	require.EqualError(t, err, "profile with id "+strconv.Itoa(second.Profile.ID)+" does not exist")

	_, err = r.RemoveProfile(ctx, second.Profile.ID, true)
	require.NoError(t, err)
	var count int
	db.Model(new(model.TimeSpan)).Where("profile_id = ?", second.Profile.ID).Count(&count)
	assert.Equal(t, 0, count)
	db.Model(new(model.TagDefinition)).Where("profile_id = ?", second.Profile.ID).Count(&count)
	assert.Equal(t, 0, count)
	db.Model(new(model.Dashboard)).Where("profile_id = ?", second.Profile.ID).Count(&count)
	assert.Equal(t, 0, count)
	db.Model(new(model.QuickAddTagSet)).Where("profile_id = ?", second.Profile.ID).Count(&count)
	assert.Equal(t, 0, count)
}

func TestRemoveProfile_RemovesProfilePinsAndKeepsGlobalPins(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u := db.User(1)
	other := u.InProfile("Other")
	work := u.InProfile("Work")
	work.QuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "work"})
	globalPin := u.GlobalQuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "global"})
	work.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")

	r := ResolverForProfile{DB: db.DB}
	_, err := r.RemoveProfile(fake.User(1), work.Profile.ID, true)
	require.NoError(t, err)

	var pins []model.QuickStartPin
	require.NoError(t, db.Where("user_id = ?", 1).Find(&pins).Error)
	require.Len(t, pins, 1)
	assert.Equal(t, globalPin.ID, pins[0].ID)
	assert.Nil(t, pins[0].ProfileID)

	var pinTags []model.QuickStartPinTag
	require.NoError(t, db.Find(&pinTags).Error)
	require.Len(t, pinTags, 1)
	assert.Equal(t, "global", pinTags[0].StringValue)
	_ = other
}

func TestMoveProfileTimeSpans(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u := db.User(1)
	otherUser := db.User(2)
	source := u.InProfile("Source")
	target := u.InProfile("Target")
	r := ResolverForProfile{DB: db.DB}
	ctx := fake.User(1)

	require.NoError(t, db.Create(&model.TagDefinition{Key: "onlysrc", UserID: 1, ProfileID: test.IntPtr(source.Profile.ID), Color: "#111", Description: "src"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "shared", UserID: 1, ProfileID: test.IntPtr(source.Profile.ID), Color: "#111", Description: "src"}).Error)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "shared", UserID: 1, ProfileID: test.IntPtr(target.Profile.ID), Color: "#222", Description: "tgt"}).Error)
	source.TimeSpan("2024-01-01T10:00:00Z", "2024-01-01T11:00:00Z")
	source.RunningTimeSpan("2024-01-01T12:00:00Z")

	moved, err := r.MoveProfileTimeSpans(ctx, source.Profile.ID, target.Profile.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, moved)

	var spans []model.TimeSpan
	require.NoError(t, db.Where("user_id = ? AND profile_id = ?", 1, target.Profile.ID).Find(&spans).Error)
	assert.Len(t, spans, 2)
	var remaining int
	db.Model(new(model.TimeSpan)).Where("profile_id = ?", source.Profile.ID).Count(&remaining)
	assert.Equal(t, 0, remaining)

	var copied model.TagDefinition
	require.NoError(t, db.Where("profile_id = ? AND key = ?", target.Profile.ID, "onlysrc").First(&copied).Error)
	assert.Equal(t, "#111", copied.Color)
	assert.Equal(t, "src", copied.Description)
	var shared model.TagDefinition
	require.NoError(t, db.Where("profile_id = ? AND key = ?", target.Profile.ID, "shared").First(&shared).Error)
	assert.Equal(t, "#222", shared.Color)
	assert.Equal(t, "tgt", shared.Description)

	_, err = r.MoveProfileTimeSpans(ctx, source.Profile.ID, source.Profile.ID)
	require.EqualError(t, err, "cannot move time entries to the same profile")
	_, err = r.MoveProfileTimeSpans(ctx, source.Profile.ID, otherUser.Profile.ID)
	require.EqualError(t, err, "profile with id "+strconv.Itoa(otherUser.Profile.ID)+" does not exist")
}

func TestSetLastProfile(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u := db.User(1)
	db.User(2)
	work := u.InProfile("Work")
	r := ResolverForProfile{DB: db.DB}

	set, err := r.SetLastProfile(fake.User(1), work.Profile.ID)
	require.NoError(t, err)
	assert.Equal(t, work.Profile.ID, set.ID)
	var stored model.User
	require.NoError(t, db.First(&stored, 1).Error)
	assert.Equal(t, work.Profile.ID, stored.LastProfileID)

	_, err = r.SetLastProfile(fake.User(2), work.Profile.ID)
	require.EqualError(t, err, "profile with id "+strconv.Itoa(work.Profile.ID)+" does not exist")
}

func TestProfiles_LazyDefaultForUserWithZeroProfiles(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	require.NoError(t, db.Create(&model.User{ID: 9, Name: "lazy"}).Error)
	r := ResolverForProfile{DB: db.DB}
	profiles, err := r.Profiles(fake.User(9))
	require.NoError(t, err)
	require.Len(t, profiles, 1)
	assert.Equal(t, "Default", profiles[0].Name)
}
