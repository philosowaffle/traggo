package merge

import (
	"testing"
	"time"

	"github.com/philosowaffle/traggo/device"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/philosowaffle/traggo/user/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMergeAccount_WrongCredentials_LookTheSame(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	db.NewUserPass(2, "source", password.CreatePassword("secret", 4), false)

	r := ResolverForMerge{DB: db.DB, LoginLimiter: device.NewLoginLimiter(10, time.Minute)}
	ctx := fake.User(target.User.ID)

	_, errWrong := r.MergeAccount(ctx, "source", "nope", nil, false)
	_, errUnknown := r.MergeAccount(ctx, "nobody", "secret", nil, false)
	require.Error(t, errWrong)
	require.Error(t, errUnknown)
	assert.Equal(t, errUnknown.Error(), errWrong.Error())
	assert.Equal(t, "username/password combination does not exist", errWrong.Error())
}

func TestMergeAccount_Limiter_BlocksAndResets(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.NewUserPass(2, "source", password.CreatePassword("secret", 4), false)
	profile, err := ensureProfile(db, source.ID)
	require.NoError(t, err)

	limiter := device.NewLoginLimiter(2, time.Hour)
	r := ResolverForMerge{DB: db.DB, LoginLimiter: limiter}
	ctx := fake.User(target.User.ID)

	_, err = r.MergeAccount(ctx, "source", "wrong", nil, false)
	require.EqualError(t, err, "username/password combination does not exist")
	// A successful attempt resets the counter.
	_, err = r.MergeAccount(ctx, "source", "secret", []*gqlmodel.InputProfileMergeMapping{{
		SourceProfileID: profile.ID,
	}}, true)
	require.NoError(t, err)

	_, err = r.MergeAccount(ctx, "source", "wrong", nil, false)
	require.EqualError(t, err, "username/password combination does not exist")
	_, err = r.MergeAccount(ctx, "source", "secret", nil, true)
	require.NoError(t, err, "the success above reset the limiter")

	_, err = r.MergeAccount(ctx, "source", "wrong", nil, false)
	require.EqualError(t, err, "username/password combination does not exist")
	_, err = r.MergeAccount(ctx, "source", "wrong", nil, false)
	require.EqualError(t, err, "username/password combination does not exist")
	_, err = r.MergeAccount(ctx, "source", "secret", nil, false)
	require.EqualError(t, err, "too many failed login attempts, try again later")
}

func TestMergeAccount_PasswordLoginDisabled(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.NewUserPass(2, "source", password.CreatePassword("secret", 4), false)

	r := ResolverForMerge{DB: db.DB, PasswordLoginDisabled: true}
	_, err := r.MergeAccount(fake.User(target.User.ID), "source", "secret", nil, false)
	require.EqualError(t, err, "password login is disabled, ask an administrator")

	// The admin path still works when password login is disabled.
	admin := db.NewUserPass(3, "admin", password.CreatePassword("admin", 4), true)
	_, err = r.MergeUsers(fake.UserWithPerm(admin.ID, true), source.ID, target.User.ID, nil, true)
	require.NoError(t, err)
}

func TestMergeUsers_AdminCannotMergeSignedInAccount(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	admin := db.NewUserPass(1, "admin", password.CreatePassword("admin", 4), true)
	db.User(2)
	db.User(3)

	r := ResolverForMerge{DB: db.DB}
	_, err := r.MergeUsers(fake.UserWithPerm(admin.ID, true), admin.ID, 3, nil, false)
	require.EqualError(t, err, "cannot merge the account you are signed in as")

	// Merging another account is allowed.
	_, err = r.MergeUsers(fake.UserWithPerm(admin.ID, true), 2, 3, nil, true)
	require.NoError(t, err)
}

func TestMergeAccount_TargetIsSignedInUser(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	source := db.NewUserPass(2, "source", password.CreatePassword("secret", 4), false)
	other := db.User(3)
	sourceProfile, err := ensureProfile(db, source.ID)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: source.ID, ProfileID: sourceProfile.ID, Color: "#111"}).Error)
	require.NoError(t, db.Create(&model.TimeSpan{UserID: source.ID, ProfileID: sourceProfile.ID, StartUTC: test.Time("2024-01-01T10:00:00Z")}).Error)

	r := ResolverForMerge{DB: db.DB, LoginLimiter: device.NewLoginLimiter(10, time.Minute)}
	result, err := r.MergeAccount(fake.User(target.User.ID), "source", "secret", nil, false)
	require.NoError(t, err)
	assert.Equal(t, target.User.Name, result.TargetUsername)
	assert.Equal(t, "source", result.SourceUsername)
	assert.Equal(t, 1, result.TimeSpans)
	assert.Equal(t, 1, result.Tags)
	require.Len(t, result.Profiles, 1)
	assert.Equal(t, "source", result.Profiles[0].TargetProfileName)

	var movedProfile model.Profile
	require.NoError(t, db.Where("user_id = ? AND name = ?", target.User.ID, "source").First(&movedProfile).Error)
	var spans int
	db.Model(new(model.TimeSpan)).Where("user_id = ? AND profile_id = ?", target.User.ID, movedProfile.ID).Count(&spans)
	assert.Equal(t, 1, spans)

	// The unrelated account is untouched and the source account is gone.
	var otherProfiles, sourceUsers int
	db.Model(new(model.Profile)).Where("user_id = ?", other.User.ID).Count(&otherProfiles)
	assert.Equal(t, 1, otherProfiles)
	db.Model(new(model.User)).Where("id = ?", source.ID).Count(&sourceUsers)
	assert.Equal(t, 0, sourceUsers)
}

func TestMergeAccount_DryRun_NullsNewProfileID(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	target := db.User(1)
	db.NewUserPass(2, "source", password.CreatePassword("secret", 4), false)

	r := ResolverForMerge{DB: db.DB}
	preview, err := r.MergeAccount(fake.User(target.User.ID), "source", "secret", nil, true)
	require.NoError(t, err)
	assert.True(t, preview.DryRun)
	require.Len(t, preview.Profiles, 1)
	assert.True(t, preview.Profiles[0].NewProfile)
	assert.Nil(t, preview.Profiles[0].TargetProfileID, "a profile that does not exist yet has no id in a preview")
	assert.NotNil(t, preview.Profiles[0].ConflictingTagKeys)
	assert.NotNil(t, preview.Profiles[0].RenamedDashboards)
	assert.NotNil(t, preview.Profiles[0].RenamedQuickAddTagSets)

	real, err := r.MergeAccount(fake.User(target.User.ID), "source", "secret", nil, false)
	require.NoError(t, err)
	assert.False(t, real.DryRun)
	require.NotNil(t, real.Profiles[0].TargetProfileID)
}

func ensureProfile(db *test.Database, userID int) (model.Profile, error) {
	var profile model.Profile
	err := db.Where("user_id = ?", userID).Order("id asc").First(&profile).Error
	return profile, err
}
