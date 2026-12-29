package merge

import (
	"testing"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/philosowaffle/traggo/user/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func TestMergeUsers_NonAdminRejected(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.NewUserPass(1, "admin", password.CreatePassword("admin", 4), true)
	nonAdmin := db.NewUserPass(2, "non-admin", password.CreatePassword("pass", 4), false)
	source := db.User(3)
	sourceProfile, err := ensureProfile(db, source.User.ID)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: source.User.ID, ProfileID: test.IntPtr(sourceProfile.ID), Color: "#111"}).Error)
	require.NoError(t, db.Create(&model.TimeSpan{UserID: source.User.ID, ProfileID: sourceProfile.ID, StartUTC: test.Time("2024-01-01T10:00:00Z")}).Error)

	r := ResolverForMerge{DB: db.DB}
	_, err = r.MergeUsers(fake.UserWithPerm(nonAdmin.ID, false), source.User.ID, nonAdmin.ID, nil, false)
	require.EqualError(t, err, "permission denied")

	var sourceUsers, sourceProfiles, sourceSpans, sourceTags int
	db.Model(new(model.User)).Where("id = ?", source.User.ID).Count(&sourceUsers)
	db.Model(new(model.Profile)).Where("id = ? AND user_id = ?", sourceProfile.ID, source.User.ID).Count(&sourceProfiles)
	db.Model(new(model.TimeSpan)).Where("user_id = ?", source.User.ID).Count(&sourceSpans)
	db.Model(new(model.TagDefinition)).Where("user_id = ?", source.User.ID).Count(&sourceTags)
	assert.Equal(t, 1, sourceUsers)
	assert.Equal(t, 1, sourceProfiles)
	assert.Equal(t, 1, sourceSpans)
	assert.Equal(t, 1, sourceTags)
}

func TestMergeUsers_AdminCanMergeIntoOwnAccount(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	admin := db.NewUserPass(1, "admin", password.CreatePassword("admin", 4), true)
	source := db.NewUserPass(2, "source", password.CreatePassword("secret", 4), false)
	other := db.User(3)
	sourceProfile, err := ensureProfile(db, source.ID)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "project", UserID: source.ID, ProfileID: test.IntPtr(sourceProfile.ID), Color: "#111"}).Error)
	require.NoError(t, db.Create(&model.TimeSpan{UserID: source.ID, ProfileID: sourceProfile.ID, StartUTC: test.Time("2024-01-01T10:00:00Z")}).Error)

	r := ResolverForMerge{DB: db.DB}
	result, err := r.MergeUsers(fake.UserWithPerm(admin.ID, true), source.ID, admin.ID, nil, false)
	require.NoError(t, err)
	assert.Equal(t, admin.Name, result.TargetUsername)
	assert.Equal(t, source.Name, result.SourceUsername)
	assert.Equal(t, 1, result.TimeSpans)
	assert.Equal(t, 1, result.Tags)
	require.Len(t, result.Profiles, 1)
	assert.Equal(t, source.Name, result.Profiles[0].TargetProfileName)

	var movedProfile model.Profile
	require.NoError(t, db.Where("user_id = ? AND name = ?", admin.ID, source.Name).First(&movedProfile).Error)
	var spans int
	db.Model(new(model.TimeSpan)).Where("user_id = ? AND profile_id = ?", admin.ID, movedProfile.ID).Count(&spans)
	assert.Equal(t, 1, spans)

	// The unrelated account is untouched and the source account is gone.
	var otherProfiles, sourceUsers int
	db.Model(new(model.Profile)).Where("user_id = ?", other.User.ID).Count(&otherProfiles)
	assert.Equal(t, 1, otherProfiles)
	db.Model(new(model.User)).Where("id = ?", source.ID).Count(&sourceUsers)
	assert.Equal(t, 0, sourceUsers)
}

func TestMergeUsers_DryRun_NullsNewProfileID(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	admin := db.NewUserPass(1, "admin", password.CreatePassword("admin", 4), true)
	source := db.NewUserPass(2, "source", password.CreatePassword("secret", 4), false)

	r := ResolverForMerge{DB: db.DB}
	preview, err := r.MergeUsers(fake.UserWithPerm(admin.ID, true), source.ID, admin.ID, nil, true)
	require.NoError(t, err)
	assert.True(t, preview.DryRun)
	require.Len(t, preview.Profiles, 1)
	assert.True(t, preview.Profiles[0].NewProfile)
	assert.Nil(t, preview.Profiles[0].TargetProfileID, "a profile that does not exist yet has no id in a preview")
	assert.NotNil(t, preview.Profiles[0].ConflictingTagKeys)
	assert.NotNil(t, preview.Profiles[0].RenamedDashboards)
	assert.NotNil(t, preview.Profiles[0].RenamedQuickAddTagSets)

	real, err := r.MergeUsers(fake.UserWithPerm(admin.ID, true), source.ID, admin.ID, nil, false)
	require.NoError(t, err)
	assert.False(t, real.DryRun)
	require.NotNil(t, real.Profiles[0].TargetProfileID)
}

func ensureProfile(db *test.Database, userID int) (model.Profile, error) {
	var profile model.Profile
	err := db.Where("user_id = ?", userID).Order("id asc").First(&profile).Error
	return profile, err
}
